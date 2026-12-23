package app

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/emt11/emt-forum/backend/internal/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const postMetrics = `(SELECT count(*) FROM interactions i WHERE i.kind='like' AND i.target=posts.id) AS likes,
 (SELECT count(*) FROM interactions i WHERE i.kind='bookmark' AND i.target=posts.id) AS bookmarks,
 (SELECT count(*) FROM comments c WHERE c.post_id=posts.id AND NOT c.deleted) AS replies,
 EXISTS(SELECT FROM interactions i WHERE i.user_id=? AND i.kind='like' AND i.target=posts.id) AS liked,
 EXISTS(SELECT FROM interactions i WHERE i.user_id=? AND i.kind='bookmark' AND i.target=posts.id) AS bookmarked,
 EXISTS(SELECT FROM interactions i WHERE i.user_id=? AND i.kind='follow' AND i.target=posts.author_id) AS following`

func readable(db *gorm.DB, u *model.User) *gorm.DB {
	db = db.Where("posts.deleted_at IS NULL")
	if u == nil {
		return db.Where("posts.status='public'")
	}
	asJSON, _ := json.Marshal([]string{u.Username})
	return db.Where("(posts.status='public' OR posts.author_id=? OR (posts.status='shared' AND posts.readers @> ?::jsonb))", u.ID, string(asJSON))
}
func hidePrivate(p *model.Post, id int64) {
	if p.AuthorID != id {
		p.Readers = nil
		p.Folder = ""
	}
}
func (a *App) findPost(c *gin.Context, id int64) (model.Post, error) {
	var p model.Post
	user := uid(c)
	err := readable(a.DB.Model(&p), current(c)).Where("posts.id=?", id).Preload("Author").Select("posts.*, "+postMetrics, user, user, user).First(&p).Error
	hidePrivate(&p, user)
	return p, err
}
func (a *App) post(c *gin.Context) (any, error) { return a.findPost(c, idParam(c)) }
func (a *App) categories(_ *gin.Context) (any, error) {
	out := []model.Category{}
	e := a.DB.Select("categories.*, (SELECT COUNT(*) FROM posts WHERE category=slug AND status='public' AND deleted_at IS NULL) AS count").Order("position ASC,slug ASC").Find(&out).Error
	return out, e
}
func (a *App) home(c *gin.Context) (any, error) {
	type entry struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
		Count int64  `json:"count"`
	}
	id := uid(c)
	var trending []entry
	query := `SELECT p.id, p.title, count(c.id) AS count FROM posts p LEFT JOIN comments c ON c.post_id=p.id AND NOT c.deleted AND c.created_at>NOW()-interval '7 days'
 WHERE p.status='public' AND p.deleted_at IS NULL AND NOT EXISTS(SELECT FROM interactions i WHERE i.kind='block' AND i.user_id=? AND i.target=p.author_id)
 GROUP BY p.id ORDER BY count DESC, p.views DESC,p.id DESC LIMIT 5`
	if e := a.DB.Raw(query, id).Scan(&trending).Error; e != nil {
		return nil, e
	}
	var drafts int64
	var last []entry
	if id > 0 {
		q := a.DB.Model(&model.Post{}).Where("author_id=? AND status='draft' AND deleted_at IS NULL", id)
		if e := q.Count(&drafts).Error; e != nil {
			return nil, e
		}
		if drafts > 0 {
			if e := q.Select("id, title").Order("updated_at DESC").Limit(1).Scan(&last).Error; e != nil {
				return nil, e
			}
		}
	}
	res := gin.H{"trending": trending, "drafts": drafts}
	if len(last) > 0 {
		res["last"] = last[0]
	}
	return res, nil
}

// Keep the catalog and the feed on the same visibility and search rules.
func (a *App) postQuery(c *gin.Context) (*gorm.DB, error) {
	user := uid(c)
	mode := c.Query("scope")
	query := readable(a.DB.Model(&model.Post{}), current(c))
	switch mode {
	case "mine", "drafts", "private", "shared", "mygames", "bookmarks", "history", "following", "inbox":
		if user == 0 {
			return nil, fail(401, "请先登录")
		}
		switch mode {
		case "bookmarks", "history":
			kind := "bookmark"
			if mode == "history" {
				kind = "history"
			}
			query = query.Joins("JOIN interactions shelf ON shelf.user_id=? AND shelf.target=posts.id AND shelf.kind=?", user, kind)
			if c.Query("folder") != "" {
				query = query.Where("shelf.folder=?", c.Query("folder"))
			}
			query = query.Order("shelf.created_at DESC")
		case "following":
			query = query.Where("posts.status='public' AND EXISTS(SELECT FROM interactions f WHERE f.kind='follow' AND f.user_id=? AND f.target=posts.author_id)", user)
		case "inbox":
			query = query.Where("posts.status='shared' AND posts.author_id<>?", user)
		default:
			query = query.Where("posts.author_id=?", user).Order("posts.updated_at DESC")
			if mode == "drafts" {
				query = query.Where("posts.status='draft'")
			}
			if mode == "private" || mode == "shared" {
				query = query.Where("posts.status=?", mode)
			}
			if mode == "mygames" {
				query = query.Where("posts.game IS NOT NULL")
			}
			if folder := trim(c.Query("folder")); folder != "" {
				query = query.Where("posts.folder=?", folder)
			}
		}
	default:
		query = query.Where("posts.status='public'")
	}
	if mode == "" || mode == "public" || mode == "following" || mode == "notes" {
		query = query.Where("NOT EXISTS (SELECT FROM interactions i WHERE i.user_id=? AND i.kind='block' AND i.target=posts.author_id)", user)
	}
	if mode == "notes" {
		query = query.Where("posts.category IN ('notes','tech','guides')")
	}
	if q := trim(c.Query("q")); q != "" {
		if long(q, 120) {
			return nil, invalid("搜索内容太长")
		}
		query = query.Where("strpos(lower(posts.title || ' ' || posts.topic_path || ' ' || posts.summary || ' ' || posts.content || ' ' || posts.tags::text || ' ' || coalesce(posts.game::text,'')),lower(?))>0 OR posts.author_id IN (SELECT id FROM users WHERE strpos(lower(username || ' ' || display_name),lower(?))>0)", q, q)
	}
	if cat := trim(c.Query("category")); cat != "" {
		query = query.Where("posts.category=?", cat)
	}
	if au := c.Query("author"); au != "" {
		query = query.Where("posts.author_id=?", number(au, 0, 2147483647))
	}
	if c.Query("sort") == "featured" {
		query = query.Where("posts.featured")
	}
	if c.Query("sort") == "unanswered" {
		query = query.Where("NOT EXISTS(SELECT FROM comments c WHERE c.post_id=posts.id AND NOT c.deleted)")
	}
	if c.Query("hasImages") == "true" {
		query = query.Where("jsonb_array_length(posts.attachments)>0")
	}
	if days := number(c.Query("days"), 0, 365); days > 0 {
		query = query.Where("coalesce(posts.published_at,posts.created_at)>?", time.Now().AddDate(0, 0, -days))
	}
	return query, nil
}

func (a *App) posts(c *gin.Context) (any, error) {
	user := uid(c)
	query, err := a.postQuery(c)
	if err != nil {
		return nil, err
	}
	path, err := normalizeTopicPath(c.Query("topicPath"))
	if err != nil {
		return nil, err
	}
	query = filterTopic(query, path)
	query = filterTag(query, trim(c.Query("tag")))
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, err
	}
	page := number(c.Query("page"), 1, 100000)
	limit := number(c.Query("limit"), 15, 50)
	switch c.Query("sort") {
	case "hot":
		query = query.Order("replies DESC,likes DESC,posts.views DESC")
	case "latest":
		query = query.Order("posts.published_at DESC NULLS LAST")
	default:
		query = query.Order("posts.pinned DESC, posts.published_at DESC NULLS LAST")
	}
	posts := []model.Post{}
	const fields = "posts.id,posts.author_id,posts.category,posts.topic_path,posts.title,posts.summary,posts.tags,posts.status,posts.folder,posts.attachments,posts.game,posts.revision,posts.featured,posts.pinned,posts.published_at,posts.created_at,posts.updated_at,posts.views, "
	err = query.Select(fields+postMetrics, user, user, user).Preload("Author").Order("posts.id DESC").Offset((page - 1) * limit).Limit(limit).Find(&posts).Error
	if err != nil {
		return nil, err
	}
	for i := range posts {
		hidePrivate(&posts[i], user)
	}
	return gin.H{"items": posts, "total": count, "page": page, "limit": limit}, nil
}

func (a *App) view(c *gin.Context) (any, error) {
	p, e := a.findPost(c, idParam(c))
	if e != nil {
		return nil, e
	}
	viewer := digest(c.ClientIP() + "|" + c.Request.UserAgent())
	if u := current(c); u != nil {
		viewer = fmt.Sprint(u.ID)
		e = a.DB.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "kind"}, {Name: "target"}}, DoUpdates: clause.Assignments(map[string]any{"created_at": time.Now()})}).Create(&model.Interaction{UserID: u.ID, Kind: "history", Target: p.ID}).Error
		if e != nil {
			return nil, e
		}
	}
	first, err := a.Cache.SetNX(c.Request.Context(), fmt.Sprintf("read:%d:%s", p.ID, viewer), 1, 30*time.Minute).Result()
	if err != nil {
		return nil, err
	}
	if first && p.AuthorID != uid(c) {
		return nil, a.DB.Model(&model.Post{}).Where("id=?", p.ID).UpdateColumn("views", gorm.Expr("views+1")).Error
	}
	return nil, nil
}
func unique(list []string) []string {
	out := []string{}
	for _, v := range list {
		v = trim(v)
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

var stripMarkup = regexp.MustCompile("!\\[[^\\]]*\\]\\([^)]*\\)|[>#*`_~\\[\\]]")

func excerpt(md string) string {
	for _, s := range strings.Split(md, "\n") {
		s = trim(s)
		if s == "" || strings.HasPrefix(s, "#") || strings.HasPrefix(s, ":::") || strings.HasPrefix(s, "![") {
			continue
		}
		s = trim(stripMarkup.ReplaceAllString(s, ""))
		if s != "" {
			r := []rune(s)
			if len(r) > 96 {
				return string(r[:96]) + "…"
			}
			return s
		}
	}
	return ""
}
func (a *App) validateDoc(c *gin.Context, d *model.Document) error {
	d.Title = trim(d.Title)
	d.Summary = trim(d.Summary)
	d.Folder = trim(d.Folder)
	path, err := normalizeTopicPath(d.TopicPath)
	if err != nil {
		return err
	}
	d.TopicPath = path
	if d.Title == "" && d.Status == "draft" {
		d.Title = "未命名草稿"
	}
	if d.Title == "" || long(d.Title, 120) || long(d.Summary, 240) || long(d.Folder, 60) {
		return invalid("请填写标题（最多 120 字）、简短摘要和有效文件夹名")
	}
	if !slices.Contains([]string{"public", "private", "draft", "shared"}, d.Status) {
		return invalid("无效的可见范围")
	}
	if d.Status != "draft" && trim(d.Content) == "" {
		return invalid("正文不能为空")
	}
	if len(d.Content) > 2<<20 {
		return invalid("Markdown 文档最大 2 MB")
	}
	if d.Summary == "" {
		d.Summary = excerpt(d.Content)
	}
	if d.Category == "" {
		d.Category = "notes"
	}
	var category model.Category
	if a.DB.First(&category, "slug=?", d.Category).Error != nil {
		return invalid("请选择有效分区")
	}
	if category.AdminOnly && !admin(c) {
		return forbidden()
	}
	d.Tags = unique(d.Tags)
	d.Readers = unique(d.Readers)
	if len(d.Tags) > 10 || len(d.Readers) > 50 {
		return invalid("最多添加 10 个标签或 50 位读者")
	}
	for _, tag := range d.Tags {
		if long(tag, 30) {
			return invalid("每个标签最多 30 字")
		}
	}
	if d.Status == "shared" {
		if len(d.Readers) == 0 {
			return invalid("请填写读者的用户名")
		}
		var n int64
		if err := a.DB.Model(&model.User{}).Where("username IN ? AND NOT banned AND id<>? AND role<>'demo'", d.Readers, uid(c)).Count(&n).Error; err != nil {
			return err
		}
		if int(n) != len(d.Readers) {
			return invalid("请检查读者用户名，不能指定自己或示例用户")
		}
	} else {
		d.Readers = []string{}
	}
	if g := d.Game; g != nil {
		if trim(g.Name) == "" || long(g.Name, 100) || g.Hours < 0 || g.Hours > 999999 || !slices.Contains([]string{"想玩", "游玩中", "已通关", "搁置"}, g.Status) {
			return invalid("请检查游戏名称、状态和时长")
		}
		for _, score := range []float64{g.Score, g.Story, g.Music, g.Art, g.Play} {
			if score < 0 || score > 10 {
				return invalid("评分范围为 0 到 10 分")
			}
		}
	}
	return nil
}
func (a *App) save(c *gin.Context) (any, error) {
	var in struct {
		model.Document
		// Older editors omit topicPath. Only an explicit empty string clears it.
		TopicPath *string `json:"topicPath"`
		Revision  int     `json:"revision"`
	}
	if err := bind(c, &in); err != nil {
		return nil, err
	}
	user := uid(c)
	if e := a.limit(c, fmt.Sprintf("save:%d", user), 90, time.Minute); e != nil {
		return nil, e
	}
	d := in.Document
	if in.TopicPath != nil {
		d.TopicPath = *in.TopicPath
	}
	if e := a.validateDoc(c, &d); e != nil {
		return nil, e
	}
	var p model.Post
	now := time.Now()
	e := a.DB.Transaction(func(tx *gorm.DB) error {
		if err := verifyRefs(tx.Clauses(clause.Locking{Strength: "SHARE"}), user, &d); err != nil {
			return err
		}
		if c.Request.Method == "PUT" {
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND author_id=? AND deleted_at IS NULL", idParam(c), user).First(&p).Error; err != nil {
				return err
			}
			if p.Revision != in.Revision {
				return fail(409, "已有更新的版本。请先下载当前内容，再刷新核对。")
			}
			if in.TopicPath == nil {
				d.TopicPath = p.TopicPath
			}
			p.Revision++
		} else {
			p.AuthorID = user
			p.Revision = 1
		}
		oldReaders := p.Readers
		p.Document = d
		if d.Status == "public" && p.PublishedAt == nil {
			p.PublishedAt = &now
		}
		if d.Status != "public" {
			p.Pinned = false
			p.Featured = false
		}
		if p.ID == 0 {
			if err := tx.Omit("Author").Create(&p).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Select("Title", "Summary", "Category", "TopicPath", "Content", "Tags", "Status", "Folder", "Readers", "Game", "Attachments", "Revision", "PublishedAt", "Featured", "Pinned", "UpdatedAt").Updates(&p).Error; err != nil {
				return err
			}
		}
		rev := model.Revision{PostID: p.ID, Revision: p.Revision, Snapshot: d}
		if err := tx.Create(&rev).Error; err != nil {
			return err
		}
		if p.Revision > 50 {
			if err := tx.Delete(&model.Revision{}, "post_id=? AND revision<=?", p.ID, p.Revision-50).Error; err != nil {
				return err
			}
		}
		for _, s := range d.Readers {
			if slices.Contains(oldReaders, s) {
				continue
			}
			var reader model.User
			if e := tx.First(&reader, "username=?", s).Error; e != nil {
				return e
			}
			if e := notify(tx, reader.ID, user, &p.ID, "与你分享了一篇笔记"); e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	p.Author = *current(c)
	return p, nil
}
func (a *App) versions(c *gin.Context) (any, error) {
	id := idParam(c)
	if e := a.DB.Select("id").First(&model.Post{}, "author_id=? AND id=? AND deleted_at IS NULL", uid(c), id).Error; e != nil {
		return nil, e
	}
	var out []model.Revision
	q := a.DB.Where("post_id=?", id).Order("revision DESC")
	if v := number(c.Query("revision"), 0, 1<<30); v > 0 {
		var rev model.Revision
		e := q.Where("revision=?", v).First(&rev).Error
		return rev, e
	}
	e := q.Select("post_id,revision,created_at").Find(&out).Error
	return out, e
}
func (a *App) removePost(c *gin.Context) (any, error) {
	q := a.DB.Model(&model.Post{}).Where("id=? AND deleted_at IS NULL", idParam(c))
	if admin(c) {
		q = q.Where("author_id=? OR status='public'", uid(c))
	} else {
		q = q.Where("author_id=?", uid(c))
	}
	r := q.Update("deleted_at", time.Now())
	if r.Error != nil {
		return nil, r.Error
	}
	if r.RowsAffected == 0 {
		return nil, missing()
	}
	return nil, nil
}
