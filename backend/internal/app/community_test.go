package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/emt11/emt-forum/backend/internal/model"
)

func enroll(t *testing.T, h http.Handler) (*client, int64, string) {
	t.Helper()
	c := &client{t: t, h: h}
	name := "test_" + random(7)
	data := c.send("POST", "/register", dict{"username": name, "password": random(12)}, 200)
	return c, int64(data["user"].(dict)["id"].(float64)), name
}

func TestCommunityAndModeration(t *testing.T) {
	a := testApp(t)
	h := a.Handler()
	mod, mid, _ := enroll(t, h)
	author, id, _ := enroll(t, h)
	reader, other, username := enroll(t, h)
	adminID := fmt.Sprint(mid)
	if e := a.DB.Model(&model.User{}).Where("id=?", mid).Update("role", "admin").Error; e != nil {
		t.Fatal(e)
	}
	mod.send("PUT", "/admin/users/"+adminID, dict{"banned": true}, 403)
	author.send("GET", "/admin", nil, 403)
	category := dict{"name": "测试分区", "description": "示例", "position": 11, "color": "purple", "adminOnly": true}
	mod.send("PUT", "/admin/categories/games-extra", category, 200)
	doc := dict{"category": "games-extra", "title": "夏日", "content": "正文", "status": "public", "tags": []string{"夏日"}}
	author.send("POST", "/posts", doc, 403)
	category["adminOnly"] = false
	mod.send("PUT", "/admin/categories/games-extra", category, 200)
	p := author.send("POST", "/posts", doc, 200)
	post := fmt.Sprintf("/posts/%v", p["id"])
	mod.send("DELETE", "/admin/categories/games-extra", nil, 409)
	reader.send("DELETE", post, nil, 404)
	reader.send("PUT", "/admin"+post, dict{"featured": true}, 403)
	mod.send("PUT", "/admin"+post, dict{"featured": true, "pinned": true}, 200)
	if v := reader.send("GET", "/posts?category=games-extra&tag=夏日&sort=featured", nil, 200); v["total"] != float64(1) {
		t.Fatal("featured query")
	}
	reader.send("PUT", fmt.Sprintf("/actions/follow/%d", id), dict{"active": true}, 200)
	if v := reader.send("GET", "/posts?scope=following", nil, 200); v["total"] != float64(1) {
		t.Fatal("follow query")
	}
	reader.send("PUT", fmt.Sprintf("/actions/bookmark/%v", p["id"]), dict{"active": true, "folder": "计划"}, 200)
	if v := reader.send("GET", "/posts?scope=bookmarks&folder=计划", nil, 200); v["total"] != float64(1) {
		t.Fatal("bookmark folder")
	}
	reply := author.send("POST", post+"/comments", dict{"body": "@" + username + " 你好！"}, 200)
	if v := reader.send("GET", "/me", nil, 200); v["unread"] != float64(1) {
		t.Fatal("mention missing")
	}
	reader.send("POST", "/notifications/read", nil, 200)
	if v := reader.send("GET", "/me", nil, 200); v["unread"] != float64(0) {
		t.Fatal("read notification")
	}
	r := reader.send("POST", "/reports", dict{"reason": "重复内容", "postId": p["id"], "commentId": reply["id"]}, 200)
	if r["ok"] != true {
		t.Fatal("report")
	}
	reader.send("DELETE", fmt.Sprintf("/comments/%v", reply["id"]), nil, 404)
	board := mod.send("GET", "/admin", nil, 200)
	report := board["reports"].([]any)[0].(dict)
	mod.send("PUT", fmt.Sprintf("/admin/reports/%v", report["id"]), nil, 200)
	mod.send("DELETE", fmt.Sprintf("/comments/%v", reply["id"]), nil, 200)
	author.send("PUT", fmt.Sprintf("/actions/block/%d", other), dict{"active": true}, 200)
	reader.send("POST", post+"/comments", dict{"body": "blocked"}, 403)
	reader.send("PUT", fmt.Sprintf("/actions/follow/%d", id), dict{"active": true}, 403)
	if v := reader.send("GET", "/posts?scope=following", nil, 200); v["total"] != float64(0) {
		t.Fatal("block did not remove follow")
	}
	mod.send("PUT", fmt.Sprintf("/admin/users/%d", other), dict{"banned": true}, 200)
	reader.send("GET", "/notifications", nil, 401)
	mod.send("DELETE", post, nil, 200)
	author.send("GET", post, nil, 404)
}

func TestConcurrentEdits(t *testing.T) {
	a := testApp(t)
	h := a.Handler()
	c, _, _ := enroll(t, h)
	created := c.send("POST", "/posts", dict{"title": "草稿", "content": "原文", "status": "draft"}, 200)
	path := fmt.Sprintf("/posts/%v", created["id"])
	type result struct{ status int }
	results := make(chan result, 2)
	var wg sync.WaitGroup
	// Both tabs have the same revision. Exactly one update may commit.
	for _, content := range []string{"甲", "乙"} {
		wg.Go(func() {
			data, _ := json.Marshal(dict{"title": "草稿", "content": content, "revision": 1, "status": "draft"})
			r := httptest.NewRequest("PUT", "http://forum.test/api"+path, bytes.NewReader(data))
			r.Header.Set("Content-Type", "application/json")
			r.AddCookie(c.cookie)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			results <- result{w.Code}
		})
	}
	wg.Wait()
	close(results)
	counts := map[int]int{}
	for v := range results {
		counts[v.status]++
	}
	if counts[200] != 1 || counts[409] != 1 {
		t.Fatal(counts)
	}
	if n := c.send("GET", path, nil, 200)["revision"]; n != float64(2) {
		t.Fatal(n)
	}
	original := c.send("GET", path+"/versions?revision=1", nil, 200)
	if original["snapshot"].(dict)["content"] != "原文" {
		t.Fatal("snapshot overwritten")
	}
}

func TestSessionAndOrigin(t *testing.T) {
	a := testApp(t)
	h := a.Handler()
	member, _, _ := enroll(t, h)
	r := httptest.NewRequest("POST", "http://forum.test/api/logout", nil)
	r.Header.Set("Origin", "https://elsewhere.invalid")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	r.AddCookie(member.cookie)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("unsafe cross-origin POST accepted")
	}
	if member.send("GET", "/me", nil, 200)["user"] == nil {
		t.Fatal("session lost")
	}
	for _, path := range []string{"/me", "/posts/1", "/posts/1/comments", "/people?q=demo", "/users/1"} {
		response := member.do("GET", path, "", nil, 200)
		for _, field := range []string{"passwordHash", "password_hash", "recoveryHash", "recovery_hash", "$2a$"} {
			if bytes.Contains(response, []byte(field)) {
				t.Fatalf("unexpected field on %s", path)
			}
		}
	}
}
