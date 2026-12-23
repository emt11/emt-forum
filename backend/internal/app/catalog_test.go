package app

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestTopicPaths(t *testing.T) {
	for raw, want := range map[string]string{
		"  ": "", "AI": "AI", " 图形学 / GAMES101 / 光栅化 ": "图形学/GAMES101/光栅化",
	} {
		if got, err := normalizeTopicPath(raw); err != nil || got != want {
			t.Errorf("normalize %q = %q, %v", raw, got, err)
		}
	}
	for _, raw := range []string{"a//b", "/a", "a/", "a/..", "a/./b", "a/b/c/d", strings.Repeat("中", 41), "x\ny"} {
		if _, err := normalizeTopicPath(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}
func TestCatalogVisibilityAndHierarchy(t *testing.T) {
	app := testApp(t)
	h := app.Handler()
	member, other, guest := &client{t: t, h: h}, &client{t: t, h: h}, &client{t: t, h: h}
	name := "writer" + random(4)
	writer := member.send("POST", "/register", dict{"username": name, "password": random(12)}, 200)["user"].(dict)
	other.send("POST", "/register", dict{"username": "other" + random(4), "password": random(12)}, 200)
	author := fmt.Sprintf("author=%.0f", writer["id"])
	root := "图形学/GAMES101"
	tag := "游戏 AI"
	doc := dict{"title": "笔记", "content": "正文", "status": "public", "category": "notes", "folder": "私人目录", "topicPath": " 图形学 / GAMES101 / 光栅化 ", "tags": []string{tag, tag, "GPU"}}
	p := member.send("POST", "/posts", doc, 200)
	path := fmt.Sprintf("/posts/%.0f", p["id"])
	if p["topicPath"] != root+"/光栅化" {
		t.Fatal(p)
	}
	for _, d := range []struct{ path, tag, status string }{
		{root, "课表", "public"}, {root + "0/其他", "GPU", "public"}, {"图形学/GAMES%", "通配", "public"}, {root + "/隐私", "私人标签", "private"}, {root + "/未完成", "草稿标签", "draft"},
	} {
		member.send("POST", "/posts", dict{"title": "second", "category": "notes", "content": "text", "status": d.status, "tags": []string{d.tag}, "topicPath": d.path}, 200)
	}
	cat := "/catalog?" + author
	pub := guest.send("GET", cat, nil, 200)
	if len(pub["paths"].([]any)) != 4 || len(pub["tags"].([]any)) != 4 || strings.Contains(fmt.Sprint(pub), "私") {
		t.Fatal(pub)
	}
	if first := pub["paths"].([]any)[0].(dict)["name"]; first != root+"/光栅化" {
		t.Fatalf("path order changed, first = %v", first)
	}
	if len(other.send("GET", cat, nil, 200)["paths"].([]any)) != 4 {
		t.Fatal("leaked private paths")
	}
	if len(member.send("GET", cat+"&scope=mine", nil, 200)["paths"].([]any)) != 6 {
		t.Fatal("missing owner's paths")
	}
	guest.send("GET", cat+"&scope=mine", nil, 401)
	qp := "&topicPath=" + url.QueryEscape(root)
	filter := guest.send("GET", cat+qp+"&tag="+url.QueryEscape(tag), nil, 200)
	if len(filter["paths"].([]any)) != 1 || len(filter["tags"].([]any)) != 3 {
		t.Fatal(filter)
	}
	for q, n := range map[string]int{qp: 2, qp + "&tag=" + url.QueryEscape(tag): 1, "&topicPath=" + url.QueryEscape("图形学/GAMES%"): 1, "&q=" + url.QueryEscape("光栅化"): 1, "&topicPath=" + url.QueryEscape("图形学"): 4} {
		result := guest.send("GET", "/posts?"+author+q, nil, 200)
		if int(result["total"].(float64)) != n {
			t.Fatalf("%s: %v", q, result)
		}
		for _, x := range result["items"].([]any) {
			v := x.(dict)
			if v["folder"] != "" || v["topicPath"] == "" {
				t.Fatal(v)
			}
		}
	}
	guest.send("GET", cat+"&topicPath=a//b", nil, 400)
	doc["revision"] = 1
	delete(doc, "topicPath")
	if r := member.send("PUT", path, doc, 200); r["topicPath"] != root+"/光栅化" {
		t.Fatal("old client erased topic path")
	}
	doc["revision"] = 2
	doc["topicPath"] = "图形学/其他"
	member.send("PUT", path, doc, 200)
	hist := member.send("GET", path+"/versions?revision=3", nil, 200)
	if hist["snapshot"].(dict)["topicPath"] != "图形学/其他" {
		t.Fatal(hist)
	}
	doc["revision"] = 3
	doc["topicPath"] = ""
	if r := member.send("PUT", path, doc, 200); r["topicPath"] != "" {
		t.Fatal("clear failed")
	}
	doc["topicPath"] = "A/B/C/D"
	member.send("POST", "/posts", doc, 400)
	other.send("PUT", "/actions/block/"+strings.TrimPrefix(author, "author="), dict{"active": true}, 200)
	if r := other.send("GET", cat, nil, 200); len(r["paths"].([]any)) > 0 || len(r["tags"].([]any)) > 0 {
		t.Fatal("blocked", r)
	}
}
