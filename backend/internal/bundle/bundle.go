// Package bundle maps a Markdown note and its relative image references to
// portable files. No path supplied by a user is extracted to the filesystem.
package bundle

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

const (
	MaxDoc   = 2 << 20
	MaxImage = 12 << 20
	MaxBytes = 80 << 20
	MaxFiles = 100
)

type File struct {
	Name string
	Open func() (io.ReadCloser, error)
}
type Input struct {
	Title, Content string
	Images         map[string][]byte
	Missing        []string
}

func Safe(name string) bool {
	return utf8.ValidString(name) && name != "." && len(name) <= 420 && fs.ValidPath(name) && !strings.ContainsAny(name, ":\\?*<>|\"") && strings.IndexFunc(name, unicode.IsControl) == -1
}
func LinkPath(raw string) string {
	if strings.HasPrefix(raw, "//") {
		return ""
	}
	u, e := url.Parse(raw)
	if e != nil || u.IsAbs() || u.Host != "" || strings.HasPrefix(u.Path, "/") {
		return ""
	}
	return path.Clean(strings.ReplaceAll(u.Path, "\\", "/"))
}
func References(md string) []string {
	source := []byte(md)
	tree := goldmark.DefaultParser().Parse(text.NewReader(source))
	refs := []string{}
	seen := make(map[string]bool)
	_ = ast.Walk(tree, func(n ast.Node, enter bool) (ast.WalkStatus, error) {
		if img, ok := n.(*ast.Image); ok && enter {
			p := LinkPath(string(img.Destination))
			if p != "" && !seen[p] {
				seen[p] = true
				refs = append(refs, p)
			}
		}
		return ast.WalkContinue, nil
	})
	return refs
}
func Missing(md string, paths map[string]bool) []string {
	missing := []string{}
	for _, r := range References(md) {
		if !paths[r] {
			missing = append(missing, r)
		}
	}
	return missing
}
func FromZip(r io.ReaderAt, size int64) (Input, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return Input{}, errors.New("ZIP 文件损坏或格式不支持")
	}
	if len(zr.File) > MaxFiles*3 {
		return Input{}, errors.New("压缩包内文件过多")
	}
	var files []File
	for _, entry := range zr.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		if !entry.Mode().IsRegular() || !Safe(entry.Name) {
			return Input{}, errors.New("压缩包内有不安全的路径或链接")
		}
		if entry.UncompressedSize64 > MaxImage {
			return Input{}, errors.New("压缩包中单个文件超过 12 MB")
		}
		if strings.HasPrefix(entry.Name, "__MACOSX/") || strings.HasPrefix(path.Base(entry.Name), ".") {
			continue
		}
		files = append(files, File{Name: entry.Name, Open: entry.Open})
	}
	return Parse(files)
}
func read(f File, limit int64) ([]byte, error) {
	stream, e := f.Open()
	if e != nil {
		return nil, e
	}
	defer stream.Close()
	data, e := io.ReadAll(io.LimitReader(stream, limit+1))
	if int64(len(data)) > limit {
		return nil, errors.New("文档或图片超过大小限制")
	}
	return data, e
}
func Parse(files []File) (Input, error) {
	note := Input{Images: map[string][]byte{}, Missing: []string{}}
	if len(files) > MaxFiles+1 {
		return note, errors.New("最多可导入 100 张图片")
	}
	var filename string
	seen := map[string]bool{}
	total := 0
	for _, f := range files {
		if !Safe(f.Name) || seen[strings.ToLower(f.Name)] {
			return note, errors.New("存在无效路径或重名文件")
		}
		seen[strings.ToLower(f.Name)] = true
		ext := strings.ToLower(path.Ext(f.Name))
		switch ext {
		case ".md", ".markdown":
			if filename != "" {
				return note, errors.New("请一次导入一篇 Markdown 文档")
			}
			data, e := read(f, MaxDoc)
			if e != nil {
				return note, errors.New("无法读取 Markdown，请使用 2 MB 以内的文档")
			}
			if !utf8.Valid(data) || bytes.ContainsRune(data, 0) {
				return note, errors.New("请使用 UTF-8 编码的 Markdown")
			}
			filename = f.Name
			note.Title = strings.TrimSuffix(path.Base(filename), path.Ext(filename))
			note.Content = strings.TrimPrefix(string(data), "\ufeff")
			total += len(data)
		case ".jpg", ".jpeg", ".png", ".webp", ".gif":
			data, e := read(f, MaxImage)
			if e != nil {
				return note, errors.New("图片读取失败或超过 12 MB")
			}
			total += len(data)
			note.Images[f.Name] = data
		default:
			return note, fmt.Errorf("不支持的附件格式 %s", ext)
		}
		if total > MaxBytes {
			return note, errors.New("展开后的图文合计超过 80 MB")
		}
	}
	if filename == "" {
		return note, errors.New("没有找到 Markdown 文档")
	}
	dir := path.Dir(filename)
	filesByPath := map[string][]byte{}
	for full, data := range note.Images {
		key := full
		if dir != "." {
			if !strings.HasPrefix(full, dir+"/") {
				return note, errors.New("请将图片放在 Markdown 文档所在目录或其子目录中")
			}
			key = strings.TrimPrefix(full, dir+"/")
		}
		filesByPath[key] = data
	}
	// Browsers send individually selected files without their parent folder.
	// Only restore a basename automatically if its destination is unambiguous.
	refs := References(note.Content)
	basenames := make(map[string]int, len(refs))
	for _, link := range refs {
		basenames[path.Base(link)]++
	}
	for _, link := range refs {
		base := path.Base(link)
		if !Safe(link) || base == link || filesByPath[link] != nil || filesByPath[base] == nil {
			continue
		}
		if basenames[base] == 1 {
			filesByPath[link] = filesByPath[base]
			delete(filesByPath, base)
		}
	}
	note.Images = filesByPath
	for _, r := range refs {
		if filesByPath[r] == nil {
			note.Missing = append(note.Missing, r)
		}
	}
	return note, nil
}

var illegal = regexp.MustCompile(`[[:cntrl:]/\\:*?"<>|]`)

func FileName(title string) string {
	s := strings.Trim(illegal.ReplaceAllString(title, "-"), " .")
	if s == "" {
		return "note"
	}
	if utf8.RuneCountInString(s) > 70 {
		s = string([]rune(s)[:70])
	}
	return s
}
func Write(w io.Writer, title, content string, files []File) error {
	zw := zip.NewWriter(w)
	m, e := zw.Create(FileName(title) + ".md")
	if e != nil {
		return e
	}
	if _, e = io.WriteString(m, content); e != nil {
		return e
	}
	for _, f := range files {
		if !Safe(f.Name) {
			return errors.New("invalid attachment path")
		}
		out, err := zw.CreateHeader(&zip.FileHeader{Name: f.Name, Method: zip.Store})
		if err != nil {
			return err
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		in.Close()
		if err != nil {
			return err
		}
	}
	return zw.Close()
}
