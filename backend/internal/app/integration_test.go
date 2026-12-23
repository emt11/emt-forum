package app

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/emt11/emt-forum/backend/internal/config"
	"github.com/emt11/emt-forum/backend/internal/db"
	"github.com/emt11/emt-forum/backend/internal/model"
	"go.uber.org/zap"
)

func testApp(t *testing.T) *App {
	t.Helper()
	dsn := os.Getenv("EMT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set EMT_TEST_DATABASE_URL for PostgreSQL / Redis integration tests")
	}
	ctx := context.Background()
	root, e := db.Open(ctx, dsn, false)
	if e != nil {
		t.Fatal(e)
	}
	schema := "test_" + random(6)
	if e = root.Exec("CREATE SCHEMA " + schema).Error; e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { root.Exec("DROP SCHEMA " + schema + " CASCADE"); pool, _ := root.DB(); pool.Close() })
	u, e := url.Parse(dsn)
	if e != nil {
		t.Fatal(e)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	data, e := db.Open(ctx, u.String(), true)
	if e != nil {
		t.Fatal(e)
	}
	cfg := config.Config{RedisAddr: os.Getenv("REDIS_ADDR"), RedisPassword: os.Getenv("REDIS_PASSWORD"), UploadDir: t.TempDir(), AssetDir: "../../../frontend/public/art"}
	a, e := New(cfg, data, zap.NewNop())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(a.Close)
	if e = a.Seed(ctx); e != nil {
		t.Fatal(e)
	}
	if e = a.Seed(ctx); e != nil {
		t.Fatal(e)
	}
	return a
}

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

func (b *client) do(method, path, ct string, reader io.Reader, expect int) []byte {
	b.t.Helper()
	req := httptest.NewRequest(method, "http://forum.test/api"+path, reader)
	if b.cookie != nil {
		req.AddCookie(b.cookie)
	}
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	resp := httptest.NewRecorder()
	b.h.ServeHTTP(resp, req)
	if resp.Code != expect {
		data := resp.Body.String()
		if len(data) > 210 {
			data = data[:210]
		}
		b.t.Fatalf("%s %s: got %d want %d. %s", method, path, resp.Code, expect, data)
	}
	for _, c := range resp.Result().Cookies() {
		if c.Name == cookieName {
			if !c.HttpOnly {
				b.t.Fatal("session should be HttpOnly")
			}
			b.cookie = c
		}
	}
	return resp.Body.Bytes()
}

type dict = map[string]any

func asMap(t *testing.T, v []byte) dict {
	var result dict
	if e := json.Unmarshal(v, &result); e != nil {
		t.Fatal(e)
	}
	return result
}
func (b *client) send(method, path string, data any, code int) dict {
	b.t.Helper()
	buf, e := json.Marshal(data)
	if e != nil {
		b.t.Fatal(e)
	}
	return asMap(b.t, b.do(method, path, "application/json", bytes.NewReader(buf), code))
}
func (b *client) upload(path, formKey, name string, data []byte) dict {
	b.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(formKey, name)
	if err != nil {
		b.t.Fatal(err)
	}
	part.Write(data)
	writer.Close()
	return asMap(b.t, b.do("POST", path, writer.FormDataContentType(), &body, 200))
}
func TestForumLifecycle(t *testing.T) {
	a := testApp(t)
	h := a.Handler()
	one, two, anon := &client{t: t, h: h}, &client{t: t, h: h}, &client{t: t, h: h}
	user1, user2 := "alice"+random(4), "bob"+random(4)
	pass := random(12)
	registration := one.send("POST", "/register", dict{"username": user1, "password": pass}, 200)
	two.send("POST", "/register", dict{"username": user2, "password": pass}, 200)
	anon.send("POST", "/posts", nil, 401)
	anon.send("GET", "/home", nil, 200)
	if v := anon.send("GET", "/posts?sort=hot", nil, 200); v["total"] != float64(8) {
		t.Fatal(v["total"])
	}
	one.send("PATCH", "/me", dict{"displayName": "海风", "bio": "夏日", "avatar": "/art/avatar-2.webp"}, 200)
	one.send("PUT", "/me/settings", dict{"theme": "night"}, 200)
	if one.send("GET", "/me", nil, 200)["settings"].(dict)["theme"] != "night" {
		t.Fatal("theme not persisted")
	}
	pic, e := os.ReadFile(filepath.Join(a.Config.AssetDir, "alley.webp"))
	if e != nil {
		t.Fatal(e)
	}
	file := one.upload("/media", "file", "小巷.webp", pic)
	media := "/media/" + file["id"].(string)
	anon.do("GET", media, "", nil, 404)
	one.do("GET", media, "", nil, 200)
	d := dict{"title": "笔记测试", "category": "notes", "status": "draft", "content": "## 新的一天\n\n![小巷](images/小巷.webp)", "attachments": []dict{{"id": file["id"], "path": "images/小巷.webp"}}, "tags": []string{"雨"}}
	two.send("POST", "/posts", d, 400)
	p := one.send("POST", "/posts", d, 200)
	path := fmt.Sprintf("/posts/%v", p["id"])
	two.send("GET", path, nil, 404)
	anon.send("GET", path, nil, 404)
	two.send("PUT", path, d, 400)
	d["status"] = "private"
	d["revision"] = 1
	one.send("PUT", path, d, 200)
	one.send("PUT", path, d, 409)
	two.do("GET", media, "", nil, 404)
	d["status"] = "shared"
	d["revision"] = 2
	d["readers"] = []string{user2}
	one.send("PUT", path, d, 200)
	two.send("GET", path, nil, 200)
	two.do("GET", media, "", nil, 200)
	anon.do("GET", media, "", nil, 404)
	two.send("GET", path+"/versions", nil, 404)
	d["status"] = "public"
	d["revision"] = 3
	d["game"] = dict{"name": "潮汐来信", "score": 9.5, "hours": 3, "status": "已通关"}
	one.send("PUT", path, d, 200)
	published := anon.send("GET", path, nil, 200)
	if published["game"].(dict)["score"] != 9.5 || published["readers"] != nil {
		t.Fatal("shared list leak or game lost")
	}
	anon.do("GET", media, "", nil, 200)
	for _, k := range []string{"like", "bookmark"} {
		two.send("PUT", fmt.Sprintf("/actions/%s/%v", k, p["id"]), dict{"active": true}, 200)
	}
	if v := two.send("GET", "/posts?scope=bookmarks", nil, 200); v["total"] != float64(1) {
		t.Fatal("bookmark missing")
	}
	comment := two.send("POST", path+"/comments", dict{"body": "真好！"}, 200)
	one.send("POST", path+"/comments", dict{"parentId": comment["id"], "body": "谢谢"}, 200)
	if v := one.send("GET", "/me", nil, 200); v["unread"].(float64) < 2 {
		t.Fatal("missing notification")
	}
	archive := anon.do("GET", path+"/download", "", nil, 200)
	z, e := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if e != nil {
		t.Fatal(e)
	}
	if len(z.File) != 2 || z.File[1].Name != "images/小巷.webp" {
		t.Fatal("unexpected zip contents")
	}
	f, _ := z.File[1].Open()
	exported, _ := io.ReadAll(f)
	f.Close()
	if !bytes.Equal(pic, exported) {
		t.Fatal("image changed")
	}
	reimport := two.upload("/import", "files", "日记.zip", archive)
	if reimport["content"] != d["content"] || len(reimport["missing"].([]any)) > 0 || len(reimport["attachments"].([]any)) != 1 {
		t.Fatal("zip import mismatch")
	}
	one.send("DELETE", media, nil, 409)
	one.send("GET", path+"/versions?revision=1", nil, 200)
	d["revision"] = 4
	d["status"] = "private"
	delete(d, "game")
	one.send("PUT", path, d, 200)
	anon.do("GET", media, "", nil, 404)
	two.send("GET", path, nil, 404)
	if v := two.send("GET", "/posts?scope=bookmarks", nil, 200); v["total"] != float64(0) {
		t.Fatal("private bookmark leak")
	}
	if one.send("GET", path, nil, 200)["game"] != nil {
		t.Fatal("game not cleared")
	}
	one.send("DELETE", path, nil, 200)
	one.send("GET", path, nil, 404)
	two.send("GET", "/admin", nil, 403)
	a.DB.Model(&model.User{}).Where("username=?", user1).Update("role", "admin")
	one.send("GET", "/admin", nil, 200)
	one.send("POST", "/logout", nil, 200)
	one.send("GET", "/admin", nil, 401)
	one.send("POST", "/recover", dict{"username": user1, "password": random(15), "code": registration["recoveryCode"]}, 200)
	one.send("POST", "/recover", dict{"username": user1, "password": pass, "code": registration["recoveryCode"]}, 403)
}
