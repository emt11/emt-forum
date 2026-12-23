package app

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/emt11/emt-forum/backend/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func blocked(db *gorm.DB, one, two int64) bool {
	var n int64
	db.Model(&model.Interaction{}).Where("kind='block' AND ((user_id=? AND target=?) OR (user_id=? AND target=?))", one, two, two, one).Count(&n)
	return n > 0
}
func notify(tx *gorm.DB, to, actor int64, post *int64, msg string) error {
	if actor == to || blocked(tx, to, actor) {
		return nil
	}
	return tx.Create(&model.Notification{UserID: to, ActorID: actor, PostID: post, Message: msg}).Error
}
func (a *App) notifications(c *gin.Context) (any, error) {
	rows := []model.Notification{}
	e := a.DB.Where("user_id=?", uid(c)).Preload("Actor").Order("created_at DESC").Limit(100).Find(&rows).Error
	return rows, e
}
func (a *App) readNotifications(c *gin.Context) (any, error) {
	return nil, a.DB.Model(&model.Notification{}).Where("user_id=? AND NOT seen", uid(c)).Update("seen", true).Error
}

func (a *App) action(c *gin.Context) (any, error) {
	id, user, kind := idParam(c), uid(c), c.Param("kind")
	var in struct {
		Active bool
		Folder string
	}
	if e := bind(c, &in); e != nil {
		return nil, e
	}
	if !slices.Contains([]string{"like", "cheer", "bookmark", "follow", "block", "history"}, kind) || id < 1 || long(in.Folder, 50) {
		return nil, invalid("操作参数无效")
	}
	if e := a.limit(c, fmt.Sprintf("action:%d", user), 100, time.Minute); e != nil {
		return nil, e
	}
	if !in.Active {
		return nil, a.DB.Delete(&model.Interaction{}, "user_id=? AND target=? AND kind=?", user, id, kind).Error
	}
	it := model.Interaction{UserID: user, Kind: kind, Target: id}
	var to int64
	var post *int64
	var message string
	switch kind {
	case "like", "bookmark":
		p, e := a.findPost(c, id)
		if e != nil {
			return nil, e
		}
		if kind == "like" {
			to = p.AuthorID
			post = &id
			message = "赞了你的帖子"
		} else {
			it.Folder = trim(in.Folder)
		}
	case "cheer":
		var cm model.Comment
		if e := a.DB.First(&cm, "id=? AND NOT deleted", id).Error; e != nil {
			return nil, e
		}
		if _, e := a.findPost(c, cm.PostID); e != nil {
			return nil, e
		}
		to = cm.AuthorID
		post = &cm.PostID
		message = "赞了你的评论"
	case "follow", "block":
		if id == user {
			return nil, invalid("不能对自己操作")
		}
		if e := a.DB.Select("id").First(&model.User{}, "id=? AND NOT banned", id).Error; e != nil {
			return nil, e
		}
		if kind == "follow" {
			to = id
			message = "关注了你"
		}
	default:
		return nil, invalid("无效的操作")
	}
	if to > 0 && blocked(a.DB, to, user) {
		return nil, forbidden()
	}
	e := a.DB.Transaction(func(tx *gorm.DB) error {
		if kind == "block" {
			if e := tx.Delete(&model.Interaction{}, "kind='follow' AND ((target=? AND user_id=?) OR (target=? AND user_id=?))", id, user, user, id).Error; e != nil {
				return e
			}
		}
		conflict := clause.OnConflict{DoNothing: true}
		if kind == "bookmark" {
			conflict = clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}, {Name: "kind"}, {Name: "target"}}, DoUpdates: clause.AssignmentColumns([]string{"folder"})}
		}
		r := tx.Clauses(conflict).Create(&it)
		if r.Error != nil {
			return r.Error
		}
		if r.RowsAffected > 0 && to > 0 {
			return notify(tx, to, user, post, message)
		}
		return nil
	})
	return nil, e
}
func (a *App) comments(c *gin.Context) (any, error) {
	id := idParam(c)
	if _, e := a.findPost(c, id); e != nil {
		return nil, e
	}
	rows := []model.Comment{}
	e := a.DB.Where("post_id=?", id).Preload("Author").Select(`comments.*,
 (SELECT count(*) FROM interactions i WHERE i.kind='cheer' AND i.target=comments.id) AS likes,
 EXISTS(SELECT FROM interactions i WHERE i.kind='cheer' AND i.target=comments.id AND i.user_id=?) AS liked`, uid(c)).
		Where("NOT EXISTS (SELECT FROM interactions i WHERE i.kind='block' AND i.user_id=? AND i.target=comments.author_id)", uid(c)).Order("comments.created_at,comments.id").Find(&rows).Error
	return rows, e
}

var mention = regexp.MustCompile("@([a-zA-Z0-9_一-龥-]{2,24})")

func (a *App) comment(c *gin.Context) (any, error) {
	post, e := a.findPost(c, idParam(c))
	if e != nil {
		return nil, e
	}
	actor := uid(c)
	if e = a.limit(c, fmt.Sprintf("comment:%d", actor), 30, time.Minute); e != nil {
		return nil, e
	}
	if blocked(a.DB, actor, post.AuthorID) {
		return nil, forbidden()
	}
	var req struct {
		Body     string
		ParentID *int64
		Image    *string
	}
	if e = bind(c, &req); e != nil {
		return nil, e
	}
	req.Body = trim(req.Body)
	if (req.Body == "" && req.Image == nil) || long(req.Body, 4000) {
		return nil, invalid("评论需有内容，最多 4000 字")
	}
	if req.Image != nil {
		if _, err := uuid.Parse(*req.Image); err != nil {
			return nil, invalid("图片编号无效")
		}
		if e = a.DB.First(&model.Media{}, "id=? AND owner_id=? AND kind='image'", *req.Image, actor).Error; e != nil {
			return nil, invalid("请重新上传评论图片")
		}
	}
	cm := model.Comment{PostID: post.ID, ParentID: req.ParentID, Body: req.Body, Image: req.Image, AuthorID: actor}
	targets := map[int64]string{post.AuthorID: "评论了你的帖子"}
	if req.ParentID != nil {
		var parent model.Comment
		if e = a.DB.First(&parent, "post_id=? AND id=? AND NOT deleted", post.ID, *req.ParentID).Error; e != nil {
			return nil, invalid("回复的评论不存在")
		}
		if blocked(a.DB, actor, parent.AuthorID) {
			return nil, forbidden()
		}
		targets[parent.AuthorID] = "回复了你的评论"
	}
	for _, match := range mention.FindAllStringSubmatch(req.Body, 8) {
		var who model.User
		if a.DB.First(&who, "username=? AND NOT banned", strings.ToLower(match[1])).Error != nil {
			continue
		}
		if post.Status == "public" || post.AuthorID == who.ID || slices.Contains(post.Readers, who.Username) {
			targets[who.ID] = "在评论中提到了你"
		}
	}
	e = a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&cm).Error; err != nil {
			return err
		}
		for to, msg := range targets {
			if e := notify(tx, to, actor, &post.ID, msg); e != nil {
				return e
			}
		}
		return nil
	})
	cm.Author = *current(c)
	return cm, e
}
func (a *App) deleteComment(c *gin.Context) (any, error) {
	q := a.DB.Model(&model.Comment{}).Where("id=?", idParam(c))
	if !admin(c) {
		q = q.Where("(author_id=? OR post_id IN(SELECT id FROM posts WHERE author_id=?))", uid(c), uid(c))
	}
	r := q.Updates(map[string]any{"deleted": true, "body": "", "image": nil})
	if r.Error != nil {
		return nil, r.Error
	}
	if r.RowsAffected == 0 {
		return nil, missing()
	}
	return nil, nil
}

func (a *App) report(c *gin.Context) (any, error) {
	var r model.Report
	if e := bind(c, &r); e != nil {
		return nil, e
	}
	if e := a.limit(c, fmt.Sprintf("report:%d", uid(c)), 10, 10*time.Minute); e != nil {
		return nil, e
	}
	if trim(r.Reason) == "" || long(r.Reason, 500) {
		return nil, invalid("请填写 500 字以内的举报原因")
	}
	p, e := a.findPost(c, r.PostID)
	if e != nil {
		return nil, e
	}
	if p.Status != "public" {
		return nil, invalid("仅可举报公开帖子")
	}
	if r.CommentID != nil {
		if e := a.DB.First(&model.Comment{}, "id=? AND post_id=?", *r.CommentID, r.PostID).Error; e != nil {
			return nil, e
		}
	}
	return nil, a.DB.Create(&model.Report{ReporterID: uid(c), PostID: r.PostID, CommentID: r.CommentID, Reason: r.Reason}).Error
}
func (a *App) dashboard(c *gin.Context) (any, error) {
	reports := []model.Report{}
	users := []model.User{}
	if e := a.DB.Order("resolved, created_at DESC").Limit(150).Find(&reports).Error; e != nil {
		return nil, e
	}
	q := a.DB.Where("role<>'demo'")
	if term := trim(c.Query("q")); term != "" {
		q = q.Where("strpos(lower(username || ' ' || display_name),lower(?))>0", term)
	}
	if e := q.Order("created_at DESC").Limit(100).Find(&users).Error; e != nil {
		return nil, e
	}
	return gin.H{"users": users, "reports": reports}, nil
}
func (a *App) moderate(c *gin.Context) (any, error) {
	var in struct {
		Pinned   bool
		Featured bool
	}
	if e := bind(c, &in); e != nil {
		return nil, e
	}
	r := a.DB.Model(&model.Post{}).Where("id=? AND status='public' AND deleted_at IS NULL", idParam(c)).UpdateColumns(map[string]any{"pinned": in.Pinned, "featured": in.Featured})
	if r.Error != nil {
		return nil, r.Error
	}
	if r.RowsAffected == 0 {
		return nil, missing()
	}
	return nil, nil
}
func (a *App) ban(c *gin.Context) (any, error) {
	var in struct{ Banned bool }
	if e := bind(c, &in); e != nil {
		return nil, e
	}
	id := idParam(c)
	return nil, a.DB.Transaction(func(tx *gorm.DB) error {
		r := tx.Model(&model.User{}).Where("id=? AND role='member'", id).Update("banned", in.Banned)
		if r.Error != nil {
			return r.Error
		}
		if r.RowsAffected == 0 {
			return forbidden()
		}
		return tx.Delete(&model.Session{}, "user_id=?", id).Error
	})
}
func (a *App) resolve(c *gin.Context) (any, error) {
	return nil, a.DB.Model(&model.Report{}).Where("id=?", idParam(c)).Update("resolved", true).Error
}

var slugPattern = regexp.MustCompile("^[a-z][a-z0-9_-]{1,29}$")

func (a *App) upsertCategory(c *gin.Context) (any, error) {
	var cat model.Category
	if e := bind(c, &cat); e != nil {
		return nil, e
	}
	cat.Slug = c.Param("slug")
	cat.Name = trim(cat.Name)
	if !slugPattern.MatchString(cat.Slug) || len(cat.Name) == 0 || long(cat.Name, 20) || long(cat.Description, 120) || !slices.Contains([]string{"orange", "green", "blue", "purple"}, cat.Color) {
		return nil, invalid("请检查分区标识、名称和颜色")
	}
	return cat, a.DB.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, UpdateAll: true}).Create(&cat).Error
}
func (a *App) deleteCategory(c *gin.Context) (any, error) {
	slug := c.Param("slug")
	if slices.Contains([]string{"notes", "games", "news", "tech", "guides"}, slug) {
		return nil, invalid("系统分区不可删除，可修改名称")
	}
	e := a.DB.Delete(&model.Category{}, "slug=?", slug).Error
	if errors.Is(e, gorm.ErrForeignKeyViolated) {
		return nil, fail(409, "分区内仍有文章，请先移动文章")
	}
	return nil, e
}
