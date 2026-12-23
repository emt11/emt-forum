package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/emt11/emt-forum/backend/internal/bundle"
	"github.com/emt11/emt-forum/backend/internal/model"
	"github.com/emt11/emt-forum/backend/internal/task"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/image/webp"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var formats = map[string]string{"image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp", "image/png": ".png", "video/webm": ".webm", "video/mp4": ".mp4"}

func fileType(r io.ReadSeeker, size int64, background bool) (string, error) {
	defer r.Seek(0, io.SeekStart)
	buf := make([]byte, 512)
	n, _ := io.ReadFull(r, buf)
	t := http.DetectContentType(buf[:n])
	if t == "application/octet-stream" && len(buf) >= 4 && bytes.Equal(buf[:4], []byte{0x1a, 0x45, 0xdf, 0xa3}) {
		t = "video/webm"
	}
	if formats[t] == "" {
		return "", invalid("请选择 JPG、PNG、WebP、GIF 图片或 MP4、WebM 背景")
	}
	if strings.HasPrefix(t, "video/") {
		if !background || size > 64<<20 {
			return "", invalid("视频只用于背景，最大 64 MB")
		}
		return t, nil
	}
	if size > bundle.MaxImage {
		return "", invalid("图片最大 12 MB")
	}
	if _, e := r.Seek(0, io.SeekStart); e != nil {
		return "", e
	}
	cfg, _, err := image.DecodeConfig(r)
	if err != nil && t == "image/webp" {
		r.Seek(0, io.SeekStart)
		cfg, err = webp.DecodeConfig(r)
	}
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 16384 || cfg.Height > 16384 || int64(cfg.Width)*int64(cfg.Height) > 40000000 {
		return "", invalid("图片已损坏或分辨率过高")
	}
	return t, nil
}
func (a *App) putMedia(c *gin.Context, r io.ReadSeeker, sz int64, name, kind string) (model.Media, error) {
	var m model.Media
	t, e := fileType(r, sz, kind == "background")
	if e != nil {
		return m, e
	}
	if long(name, 200) || name == "" || !bundle.Safe(name) {
		return m, invalid("请输入有效的文件名")
	}
	m = model.Media{ID: uuid.NewString(), OwnerID: uid(c), Mime: t, Name: name, Size: sz, Kind: kind, State: "ready"}
	if task.Transcode(m) {
		m.State = "processing"
	}
	ctx := c.Request.Context()
	if e = a.Files.Put(ctx, m.ID, r, sz, t); e != nil {
		return m, e
	}
	if e = a.DB.Create(&m).Error; e != nil {
		a.Files.Remove(ctx, m.ID)
		return m, e
	}
	if e = task.Submit(a.Queue, m.ID); e != nil {
		a.Log.Warn("cannot enqueue preview", zap.Error(e))
		if m.State == "processing" {
			a.deleteStored(c, m.ID)
			return m, fail(503, "背景处理服务暂时不可用")
		}
	}
	return m, nil
}
func form(c *gin.Context, max int64) (*multipart.Form, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max+(1<<20))
	if e := c.Request.ParseMultipartForm(4 << 20); e != nil {
		return nil, invalid("文件过大或表单格式错误")
	}
	return c.Request.MultipartForm, nil
}
func (a *App) upload(c *gin.Context) (any, error) {
	if e := a.limit(c, fmt.Sprintf("uploads:%d", uid(c)), 80, time.Minute); e != nil {
		return nil, e
	}
	kind := "image"
	max := int64(bundle.MaxImage)
	if c.Query("kind") == "background" {
		kind = "background"
		max = 64 << 20
	}
	data, e := form(c, max)
	if e != nil {
		return nil, e
	}
	defer data.RemoveAll()
	files := data.File["file"]
	if len(files) != 1 {
		return nil, invalid("请选择一个文件")
	}
	file := files[0]
	r, e := file.Open()
	if e != nil {
		return nil, e
	}
	defer r.Close()
	return a.putMedia(c, r, file.Size, file.Filename, kind)
}
func (a *App) mediaList(c *gin.Context) (any, error) {
	kind := "image"
	if c.Query("kind") == "background" {
		kind = "background"
	}
	rows := []model.Media{}
	e := a.DB.Where("owner_id=? AND kind=?", uid(c), kind).Order("created_at DESC").Limit(100).Offset((number(c.Query("page"), 1, 10000) - 1) * 100).Find(&rows).Error
	return rows, e
}
func refFilter(id string) string {
	b, _ := json.Marshal([]map[string]string{{"id": id}})
	return string(b)
}
func (a *App) media(c *gin.Context) (any, error) {
	id := c.Param("id")
	if _, e := uuid.Parse(id); e != nil {
		return nil, missing()
	}
	var m model.Media
	if e := a.DB.First(&m, "id=?", id).Error; e != nil {
		return nil, e
	}
	if m.OwnerID != uid(c) {
		if m.Kind == "background" {
			return nil, missing()
		}
		var n int64
		e := readable(a.DB.Model(&model.Post{}), current(c)).
			Where("posts.attachments @> ?::jsonb OR EXISTS(SELECT FROM comments cm WHERE cm.image=? AND cm.post_id=posts.id AND NOT cm.deleted)", refFilter(m.ID), m.ID).Count(&n).Error
		if e != nil {
			return nil, e
		}
		if n == 0 {
			return nil, missing()
		}
	}
	if c.Query("meta") == "1" {
		return m, nil
	}
	key, t := m.ID, m.Mime
	if c.Query("preview") == "1" && m.Preview {
		key += ".webp"
		t = "image/webp"
	} else if task.Transcode(m) {
		if m.State != "ready" {
			return nil, fail(409, "背景仍在处理")
		}
		key += ".mp4"
		t = "video/mp4"
	}
	f, e := a.Files.Open(c.Request.Context(), key)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	c.Header("Content-Type", t)
	c.Header("Cross-Origin-Resource-Policy", "same-origin")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
	http.ServeContent(c.Writer, c.Request, m.Name, m.CreatedAt, f)
	return nil, nil
}
func (a *App) deleteStored(c *gin.Context, id string) error {
	result := a.DB.Delete(&model.Media{}, "id=? AND owner_id=?", id, uid(c))
	if result.Error != nil || result.RowsAffected == 0 {
		return result.Error
	}
	return a.removeObjects(c, id)
}
func (a *App) removeObjects(c *gin.Context, id string) error {
	for _, s := range []string{"", ".webp", ".mp4"} {
		if e := a.Files.Remove(c.Request.Context(), id+s); e != nil {
			return e
		}
	}
	return nil
}
func (a *App) deleteMedia(c *gin.Context) (any, error) {
	id := c.Param("id")
	if _, e := uuid.Parse(id); e != nil {
		return nil, missing()
	}
	// Writers hold a share lock on each referenced file. Do not remove a file
	// between validating an article and committing its reference list.
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		var m model.Media
		if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&m, "id=? AND owner_id=?", id, uid(c)).Error; e != nil {
			return e
		}
		var used bool
		e := tx.Raw(`SELECT EXISTS(SELECT FROM posts WHERE deleted_at IS NULL AND attachments @> ?::jsonb)
 OR EXISTS(SELECT FROM revisions r JOIN posts p ON p.id=r.post_id WHERE p.deleted_at IS NULL AND r.snapshot->'attachments' @> ?::jsonb)
 OR EXISTS(SELECT FROM comments WHERE image=?)`, refFilter(id), refFilter(id), id).Scan(&used).Error
		if e != nil {
			return e
		}
		if used {
			return fail(409, "图片仍被文章、历史版本或评论引用")
		}
		return tx.Delete(&m).Error
	})
	if err != nil {
		return nil, err
	}
	return nil, a.removeObjects(c, id)
}
func verifyRefs(db *gorm.DB, user int64, d *model.Document) error {
	if len(d.Attachments) > bundle.MaxFiles {
		return invalid("每篇文档最多 100 张图片")
	}
	refs := map[string]bool{}
	ids := []string{}
	for _, f := range d.Attachments {
		if !bundle.Safe(f.Path) || refs[strings.ToLower(f.Path)] {
			return invalid("图片路径不安全或重名")
		}
		if _, e := uuid.Parse(f.ID); e != nil {
			return invalid("无效的图片编号")
		}
		refs[strings.ToLower(f.Path)] = true
		ids = append(ids, f.ID)
	}
	if len(ids) == 0 {
		d.Attachments = []model.Ref{}
		return nil
	}
	var rows []model.Media
	if err := db.Where("id IN ? AND owner_id=? AND kind='image'", ids, user).Order("id").Find(&rows).Error; err != nil {
		return err
	}
	index := map[string]model.Media{}
	for _, m := range rows {
		index[m.ID] = m
	}
	var total int64
	for i, ref := range d.Attachments {
		m, ok := index[ref.ID]
		if !ok {
			return invalid("图片不属于当前账号或已移除")
		}
		ext := strings.ToLower(path.Ext(ref.Path))
		if ext == ".jpeg" {
			ext = ".jpg"
		}
		if formats[m.Mime] != ext {
			return invalid("图片扩展名与实际格式不符，请重命名后再试")
		}
		d.Attachments[i].Size = m.Size
		d.Attachments[i].Mime = m.Mime
		total += m.Size
	}
	if total+int64(len(d.Content)) > bundle.MaxBytes {
		return invalid("图文合计超过 80 MB")
	}
	return nil
}
func (a *App) importDocument(c *gin.Context) (any, error) {
	if e := a.limit(c, fmt.Sprintf("import:%d", uid(c)), 20, 5*time.Minute); e != nil {
		return nil, e
	}
	data, e := form(c, bundle.MaxBytes+1<<20)
	if e != nil {
		return nil, e
	}
	defer data.RemoveAll()
	files := append(data.File["files"], data.File["file"]...)
	if len(files) == 0 {
		return nil, invalid("请选择 Markdown 或含图片的 ZIP")
	}
	var in bundle.Input
	if len(files) == 1 && strings.EqualFold(path.Ext(files[0].Filename), ".zip") {
		r, e := files[0].Open()
		if e != nil {
			return nil, e
		}
		defer r.Close()
		var parseErr error
		in, parseErr = bundle.FromZip(r, files[0].Size)
		if parseErr != nil {
			return nil, invalid(parseErr.Error())
		}
	} else {
		input := []bundle.File{}
		for _, f := range files {
			input = append(input, bundle.File{Name: f.Filename, Open: func() (io.ReadCloser, error) { return f.Open() }})
		}
		in, e = bundle.Parse(input)
		if e != nil {
			return nil, invalid(e.Error())
		}
	}
	names := []string{}
	for name, data := range in.Images {
		t, err := fileType(bytes.NewReader(data), int64(len(data)), false)
		if err != nil {
			return nil, err
		}
		ext := strings.ToLower(path.Ext(name))
		if ext == ".jpeg" {
			ext = ".jpg"
		}
		if formats[t] != ext {
			return nil, invalid("请检查图片格式：" + name)
		}
		names = append(names, name)
	}
	sort.Strings(names)
	refs := []model.Ref{}
	for _, name := range names {
		data := in.Images[name]
		m, err := a.putMedia(c, bytes.NewReader(data), int64(len(data)), path.Base(name), "image")
		if err != nil {
			for _, v := range refs {
				a.deleteStored(c, v.ID)
			}
			return nil, err
		}
		refs = append(refs, model.Ref{ID: m.ID, Path: name, Size: m.Size, Mime: m.Mime})
	}
	return gin.H{"content": in.Content, "title": in.Title, "attachments": refs, "missing": in.Missing}, nil
}
func (a *App) download(c *gin.Context) (any, error) {
	p, e := a.findPost(c, idParam(c))
	if e != nil {
		return nil, e
	}
	return nil, a.stream(c, p.Document)
}
func (a *App) export(c *gin.Context) (any, error) {
	var d model.Document
	if e := bind(c, &d); e != nil {
		return nil, e
	}
	if e := verifyRefs(a.DB, uid(c), &d); e != nil {
		return nil, e
	}
	return nil, a.stream(c, d)
}
func (a *App) stream(c *gin.Context, d model.Document) error {
	name := bundle.FileName(d.Title)
	if c.Query("format") == "md" {
		c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name + ".md"}))
		c.Data(200, "text/markdown; charset=utf-8", []byte(d.Content))
		return nil
	}
	list := make([]bundle.File, 0, len(d.Attachments))
	for _, ref := range d.Attachments {
		list = append(list, bundle.File{Name: ref.Path, Open: func() (io.ReadCloser, error) { return a.Files.Open(c.Request.Context(), ref.ID) }})
	}
	// Finish the archive before sending headers so an unavailable object never
	// becomes a successful-looking partial download.
	if len(list) == 0 && trim(d.Content) == "" {
		return invalid("没有可导出的内容")
	}
	tmp, e := os.CreateTemp("", "emt-download-*.zip")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if e = bundle.Write(tmp, d.Title, d.Content, list); e != nil {
		return e
	}
	if _, e = tmp.Seek(0, io.SeekStart); e != nil {
		return e
	}
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name + ".zip"}))
	c.Header("Content-Type", "application/zip")
	http.ServeContent(c.Writer, c.Request, name+".zip", time.Time{}, tmp)
	return nil
}
