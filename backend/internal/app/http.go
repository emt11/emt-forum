package app

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/emt11/emt-forum/backend/internal/config"
	"github.com/emt11/emt-forum/backend/internal/model"
	"github.com/emt11/emt-forum/backend/internal/storage"
	"github.com/emt11/emt-forum/backend/internal/task"
	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type App struct {
	DB     *gorm.DB
	Files  *storage.Store
	Queue  *asynq.Client
	Cache  *redis.Client
	Config config.Config
	Log    *zap.Logger
}

func New(cfg config.Config, db *gorm.DB, log *zap.Logger) (*App, error) {
	files, e := storage.New(cfg)
	if e != nil {
		return nil, e
	}
	cache := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DialTimeout: 2 * time.Second})
	if e = cache.Ping(context.Background()).Err(); e != nil {
		return nil, e
	}
	return &App{DB: db, Files: files, Queue: asynq.NewClient(task.Connection(cfg)), Cache: cache, Config: cfg, Log: log}, nil
}
func (a *App) Close() {
	a.Cache.Close()
	a.Queue.Close()
	if pool, err := a.DB.DB(); err == nil {
		pool.Close()
	}
}

type apiError struct {
	status int
	msg    string
}

func (e *apiError) Error() string     { return e.msg }
func fail(code int, msg string) error { return &apiError{code, msg} }
func invalid(msg string) error        { return fail(400, msg) }
func forbidden() error                { return fail(403, "无权进行此操作") }
func missing() error                  { return fail(404, "内容不存在或无法访问") }
func long(s string, n int) bool       { return utf8.RuneCountInString(s) > n }
func trim(s string) string            { return strings.TrimSpace(s) }
func idParam(c *gin.Context) int64 {
	n, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if n < 0 {
		return 0
	}
	return n
}
func number(s string, def, max int) int {
	v, e := strconv.Atoi(s)
	if e != nil || v < 1 {
		return def
	}
	if v > max {
		return max
	}
	return v
}
func bind(c *gin.Context, dst any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 5<<20)
	if e := c.ShouldBindJSON(dst); e != nil {
		return invalid("请检查填写内容或文件大小")
	}
	return nil
}
func current(c *gin.Context) *model.User { v, _ := c.Get("account"); u, _ := v.(*model.User); return u }
func uid(c *gin.Context) int64 {
	if u := current(c); u != nil {
		return u.ID
	}
	return 0
}
func admin(c *gin.Context) bool { return current(c) != nil && current(c).Role == "admin" }

type endpoint func(*gin.Context) (any, error)

func (a *App) wrap(access int, fn endpoint) gin.HandlerFunc {
	return func(c *gin.Context) {
		var result any
		var err error
		if access > 0 && current(c) == nil {
			err = fail(401, "请先登录")
		}
		// This optional precondition guards against a session change in a second tab.
		// Authorization always comes from the server-side session.
		if expected := c.GetHeader("X-EMT-Account"); err == nil && expected != "" && expected != strconv.FormatInt(uid(c), 10) {
			err = fail(412, "账号已切换，请刷新后再试")
		}
		if err == nil && access == 2 && !admin(c) {
			err = forbidden()
		}
		if err == nil {
			result, err = fn(c)
		}
		if c.Writer.Written() {
			if err != nil {
				a.Log.Warn("stream interrupted", zap.Error(err))
			}
			return
		}
		if err != nil {
			var f *apiError
			switch {
			case errors.As(err, &f):
			case errors.Is(err, gorm.ErrRecordNotFound), errors.Is(err, os.ErrNotExist):
				f = &apiError{404, "内容不存在或无法访问"}
			case errors.Is(err, gorm.ErrDuplicatedKey):
				f = &apiError{409, "已有同名记录"}
			case errors.Is(err, gorm.ErrForeignKeyViolated):
				f = &apiError{409, "这条记录仍在使用中"}
			default:
				a.Log.Error("request failed", zap.String("route", c.FullPath()), zap.Error(err))
				f = &apiError{500, "服务暂时不可用，请稍后重试"}
			}
			c.AbortWithStatusJSON(f.status, gin.H{"error": f.msg})
			return
		}
		if result == nil {
			result = gin.H{"ok": true}
		}
		c.JSON(200, result)
	}
}
func (a *App) Handler() http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	if a.Config.Gateway {
		// The internal Caddy route overwrites this header with the direct peer.
		// In standalone mode forwarded headers are never used for rate limits.
		r.TrustedPlatform = "X-Real-IP"
	}
	r.Use(gin.CustomRecovery(func(c *gin.Context, _ any) { c.AbortWithStatusJSON(500, gin.H{"error": "服务暂时不可用"}) }))
	g := r.Group("/api")
	g.Use(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "private, no-store")
		c.Header("Vary", "Cookie")
	})
	g.GET("/health", a.wrap(0, a.health))
	g.GET("/openapi.yaml", func(c *gin.Context) {
		path := "openapi.yaml"
		if _, e := os.Stat(path); e != nil {
			path = "../docs/openapi.yaml"
		}
		c.File(path)
	})
	g.Use(a.session)
	// 0 = visitor, 1 = signed-in member, 2 = administrator.
	g.GET("/me", a.wrap(0, a.me))
	g.POST("/register", a.wrap(0, a.register))
	g.POST("/login", a.wrap(0, a.login))
	g.POST("/logout", a.wrap(0, a.logout))
	g.POST("/recover", a.wrap(0, a.recover))
	g.PATCH("/me", a.wrap(1, a.profile))
	g.PUT("/me/settings", a.wrap(1, a.settings))
	g.POST("/me/password", a.wrap(1, a.password))
	g.GET("/users/:id", a.wrap(0, a.user))
	g.GET("/people", a.wrap(0, a.people))
	g.GET("/categories", a.wrap(0, a.categories))
	g.GET("/home", a.wrap(0, a.home))
	g.GET("/catalog", a.wrap(0, a.catalog))
	g.GET("/posts", a.wrap(0, a.posts))
	g.GET("/posts/:id", a.wrap(0, a.post))
	g.POST("/posts", a.wrap(1, a.save))
	g.PUT("/posts/:id", a.wrap(1, a.save))
	g.DELETE("/posts/:id", a.wrap(1, a.removePost))
	g.GET("/posts/:id/versions", a.wrap(1, a.versions))
	g.POST("/posts/:id/view", a.wrap(0, a.view))
	g.GET("/posts/:id/comments", a.wrap(0, a.comments))
	g.POST("/posts/:id/comments", a.wrap(1, a.comment))
	g.DELETE("/comments/:id", a.wrap(1, a.deleteComment))
	g.PUT("/actions/:kind/:id", a.wrap(1, a.action))
	g.GET("/notifications", a.wrap(1, a.notifications))
	g.POST("/notifications/read", a.wrap(1, a.readNotifications))
	g.GET("/media", a.wrap(1, a.mediaList))
	g.POST("/media", a.wrap(1, a.upload))
	g.GET("/media/:id", a.wrap(0, a.media))
	g.HEAD("/media/:id", a.wrap(0, a.media))
	g.DELETE("/media/:id", a.wrap(1, a.deleteMedia))
	g.POST("/import", a.wrap(1, a.importDocument))
	g.GET("/posts/:id/download", a.wrap(0, a.download))
	g.POST("/export", a.wrap(1, a.export))
	g.POST("/reports", a.wrap(1, a.report))
	g.GET("/admin", a.wrap(2, a.dashboard))
	g.PUT("/admin/posts/:id", a.wrap(2, a.moderate))
	g.PUT("/admin/users/:id", a.wrap(2, a.ban))
	g.PUT("/admin/reports/:id", a.wrap(2, a.resolve))
	g.PUT("/admin/categories/:slug", a.wrap(2, a.upsertCategory))
	g.DELETE("/admin/categories/:slug", a.wrap(2, a.deleteCategory))
	r.NoRoute(func(c *gin.Context) { c.JSON(404, gin.H{"error": "接口不存在"}) })
	return http.NewCrossOriginProtection().Handler(r)
}
func (a *App) health(c *gin.Context) (any, error) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	db, e := a.DB.DB()
	if e != nil || db.PingContext(ctx) != nil || a.Cache.Ping(ctx).Err() != nil {
		return nil, fail(503, "服务正在启动")
	}
	return gin.H{"ok": true}, nil
}
