package bundle

import (
	"archive/zip"
	"bytes"
	"io"
	"reflect"
	"strings"
	"testing"
)

func sample(name, data string) File {
	return File{Name: name, Open: func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader(data)), nil }}
}
func TestRoundtrip(t *testing.T) {
	const md = "# 夏天\n\n![火车](images/海风%20站.png)\n\n![空](缺图.jpg)\n![remote](https://example.com/a.jpg)\n"
	var out bytes.Buffer
	if e := Write(&out, "手记", md, []File{sample("images/海风 站.png", "data")}); e != nil {
		t.Fatal(e)
	}
	in, e := FromZip(bytes.NewReader(out.Bytes()), int64(out.Len()))
	if e != nil {
		t.Fatal(e)
	}
	if in.Content != md || in.Title != "手记" || string(in.Images["images/海风 站.png"]) != "data" || !reflect.DeepEqual(in.Missing, []string{"缺图.jpg"}) {
		t.Fatalf("unexpected import: %#v", in)
	}
}
func TestSingleAndNested(t *testing.T) {
	for _, files := range [][]File{
		{sample("x.md", "![x](img/x.png)"), sample("x.png", "pic")},
		{sample("docs/x.md", "![x](./img/x.png)"), sample("docs/img/x.png", "pic")},
	} {
		got, err := Parse(files)
		if err != nil || len(got.Missing) != 0 || string(got.Images["img/x.png"]) != "pic" {
			t.Fatalf("%#v %v", got, err)
		}
	}
}
func TestArchiveRejected(t *testing.T) {
	for _, bad := range []string{"../a.png", "nested/../../a.png", "/unsafe.png", "C:/test.png", "dir\\test.png", "two.md", "file.html"} {
		var data bytes.Buffer
		w := zip.NewWriter(&data)
		w.Create("post.md")
		w.Create(bad)
		w.Close()
		if _, err := FromZip(bytes.NewReader(data.Bytes()), int64(data.Len())); err == nil {
			t.Fatalf("unexpectedly accepted %s", bad)
		}
	}
	if _, err := Parse([]File{sample("post.md", strings.Repeat("x", MaxDoc+1))}); err == nil {
		t.Fatal("oversized markdown accepted")
	}
}
