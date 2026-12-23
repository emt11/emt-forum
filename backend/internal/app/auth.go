package app

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/emt11/emt-forum/backend/internal/model"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const cookieName = "emt_session"

var usernamePattern = regexp.MustCompile("^[a-z0-9_一-龥-]{2,24}$")
var avatarPattern = regexp.MustCompile("^/art/avatar-[0123][.]webp$")

func random(n int) string     { buf := make([]byte, n); rand.Read(buf); return hex.EncodeToString(buf) }
func digest(s string) string  { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func validPass(s string) bool { return len(s) >= 8 && len(s) <= 72 }
func hashSecret(s string) (string, error) {
	h, e := bcrypt.GenerateFromPassword([]byte(s), bcrypt.DefaultCost)
	return string(h), e
}
func (a *App) limit(c *gin.Context, scope string, count int64, d time.Duration) error {
	ctx := c.Request.Context()
	key := "rate:" + scope + ":" + strconv.FormatInt(time.Now().UnixNano()/int64(d), 10)
	n, err := a.Cache.Incr(ctx, key).Result()
	if err != nil {
		return err
	}
	if n == 1 {
		a.Cache.Expire(ctx, key, d)
	}
	if n > count {
		return fail(429, "操作太频繁，请稍后再试")
	}
	return nil
}
func (a *App) session(c *gin.Context) {
	cookie, e := c.Cookie(cookieName)
	if e != nil || len(cookie) != 64 {
		return
	}
	var user model.User
	e = a.DB.Joins("JOIN sessions ON sessions.user_id = users.id").Where("sessions.digest = ? AND sessions.expires_at>NOW() AND NOT users.banned", digest(cookie)).First(&user).Error
	if e == nil {
		c.Set("account", &user)
	}
}
func (a *App) setCookie(c *gin.Context, raw string, age int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: cookieName, Value: raw, Path: "/", MaxAge: age, HttpOnly: true, Secure: a.Config.Secure, SameSite: http.SameSiteLaxMode})
}
func (a *App) issue(c *gin.Context, u *model.User) (gin.H, error) {
	token := random(32)
	const life = 30 * 24 * time.Hour
	e := a.DB.Transaction(func(tx *gorm.DB) error {
		if old, _ := c.Cookie(cookieName); old != "" {
			if e := tx.Delete(&model.Session{}, "digest = ?", digest(old)).Error; e != nil {
				return e
			}
		}
		if e := tx.Delete(&model.Session{}, "expires_at < now()").Error; e != nil {
			return e
		}
		return tx.Create(&model.Session{UserID: u.ID, Digest: digest(token), ExpiresAt: time.Now().Add(life)}).Error
	})
	if e != nil {
		return nil, e
	}
	a.setCookie(c, token, int(life.Seconds()))
	return gin.H{"user": u, "settings": u.Settings}, nil
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Code     string `json:"code"`
}

func (a *App) authInput(c *gin.Context) (credentials, error) {
	var v credentials
	if e := bind(c, &v); e != nil {
		return v, e
	}
	v.Username = strings.ToLower(trim(v.Username))
	if !usernamePattern.MatchString(v.Username) {
		return v, invalid("用户名请用 2 至 24 个汉字、字母、数字、下划线或短横线")
	}
	if !validPass(v.Password) {
		return v, invalid("密码长度应为 8 至 72 字节")
	}
	return v, a.limit(c, "auth:"+digest(v.Username), 16, 10*time.Minute)
}
func (a *App) register(c *gin.Context) (any, error) {
	v, e := a.authInput(c)
	if e != nil {
		return nil, e
	}
	if e = a.limit(c, "register:"+c.ClientIP(), 30, time.Minute); e != nil {
		return nil, e
	}
	hash, e := hashSecret(v.Password)
	if e != nil {
		return nil, e
	}
	code := random(16)
	rec, e := hashSecret(code)
	if e != nil {
		return nil, e
	}
	u := model.User{Username: v.Username, PasswordHash: hash, RecoveryHash: rec, Role: "member", Avatar: "/art/avatar-0.webp", DisplayName: v.Username, Settings: map[string]any{}}
	if e = a.DB.Create(&u).Error; e != nil {
		if errors.Is(e, gorm.ErrDuplicatedKey) {
			return nil, fail(409, "用户名已被使用")
		}
		return nil, e
	}
	res, e := a.issue(c, &u)
	if e != nil {
		return nil, e
	}
	res["recoveryCode"] = code
	return res, nil
}
func (a *App) login(c *gin.Context) (any, error) {
	v, e := a.authInput(c)
	if e != nil {
		return nil, e
	}
	if e = a.limit(c, "login:"+c.ClientIP(), 100, time.Minute); e != nil {
		return nil, e
	}
	var u model.User
	e = a.DB.Where("username = ?", v.Username).First(&u).Error
	if e != nil || u.Role == "demo" || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(v.Password)) != nil {
		return nil, fail(401, "用户名或密码错误")
	}
	if u.Banned {
		return nil, fail(403, "该账号已停用")
	}
	return a.issue(c, &u)
}
func (a *App) logout(c *gin.Context) (any, error) {
	if old, _ := c.Cookie(cookieName); old != "" {
		if e := a.DB.Delete(&model.Session{}, "digest = ?", digest(old)).Error; e != nil {
			return nil, e
		}
	}
	a.setCookie(c, "", -1)
	return nil, nil
}
func (a *App) reset(c *gin.Context, u *model.User, newPass string) (any, error) {
	if !validPass(newPass) {
		return nil, invalid("密码长度应为 8 至 72 字节")
	}
	code := random(16)
	rec, e := hashSecret(code)
	if e != nil {
		return nil, e
	}
	pass, e := hashSecret(newPass)
	if e != nil {
		return nil, e
	}
	e = a.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.User{}).Where("id=? AND recovery_hash=?", u.ID, u.RecoveryHash).Updates(map[string]any{"password_hash": pass, "recovery_hash": rec})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return fail(409, "恢复码已更新")
		}
		return tx.Delete(&model.Session{}, "user_id = ?", u.ID).Error
	})
	if e != nil {
		return nil, e
	}
	auth, e := a.issue(c, u)
	if e != nil {
		return nil, e
	}
	auth["recoveryCode"] = code
	return auth, nil
}
func (a *App) recover(c *gin.Context) (any, error) {
	v, e := a.authInput(c)
	if e != nil {
		return nil, e
	}
	var u model.User
	if a.DB.Where("username=? AND role <> 'demo' AND NOT banned", v.Username).First(&u).Error != nil || bcrypt.CompareHashAndPassword([]byte(u.RecoveryHash), []byte(trim(v.Code))) != nil {
		return nil, fail(403, "用户名或恢复码错误")
	}
	return a.reset(c, &u, v.Password)
}
func (a *App) password(c *gin.Context) (any, error) {
	var v struct {
		Old      string
		Password string
	}
	if e := bind(c, &v); e != nil {
		return nil, e
	}
	u := current(c)
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(v.Old)) != nil {
		return nil, invalid("当前密码不正确")
	}
	return a.reset(c, u, v.Password)
}
func (a *App) me(c *gin.Context) (any, error) {
	u := current(c)
	if u == nil {
		return gin.H{"user": nil, "unread": 0}, nil
	}
	var n int64
	if e := a.DB.Model(&model.Notification{}).Where("user_id=? AND NOT seen", u.ID).Count(&n).Error; e != nil {
		return nil, e
	}
	return gin.H{"user": u, "unread": n, "settings": u.Settings}, nil
}
func (a *App) profile(c *gin.Context) (any, error) {
	var v struct {
		DisplayName string
		Avatar      string
		Bio         string
	}
	if e := bind(c, &v); e != nil {
		return nil, e
	}
	if trim(v.DisplayName) == "" || long(v.DisplayName, 24) || long(v.Bio, 280) || !avatarPattern.MatchString(v.Avatar) {
		return nil, invalid("请检查昵称、头像和个人简介")
	}
	u := current(c)
	u.DisplayName = trim(v.DisplayName)
	u.Bio = trim(v.Bio)
	u.Avatar = v.Avatar
	if e := a.DB.Model(u).Select("display_name", "avatar", "bio").Updates(u).Error; e != nil {
		return nil, e
	}
	return u, nil
}
func (a *App) settings(c *gin.Context) (any, error) {
	var v map[string]any
	if e := bind(c, &v); e != nil {
		return nil, e
	}
	data, _ := json.Marshal(v)
	if v == nil || len(data) > 8192 {
		return nil, invalid("设置内容过长")
	}
	u := current(c)
	u.Settings = v
	return nil, a.DB.Model(u).Select("settings").Updates(u).Error
}
func (a *App) user(c *gin.Context) (any, error) {
	var u model.User
	if e := a.DB.Where("NOT banned AND id = ?", idParam(c)).First(&u).Error; e != nil {
		return nil, e
	}
	var f, b, followers, posts int64
	a.DB.Model(&model.Interaction{}).Where("user_id=? AND kind='follow' AND target=?", uid(c), u.ID).Count(&f)
	a.DB.Model(&model.Interaction{}).Where("user_id=? AND kind='block' AND target=?", uid(c), u.ID).Count(&b)
	a.DB.Model(&model.Interaction{}).Where("kind='follow' AND target=?", u.ID).Count(&followers)
	a.DB.Model(&model.Post{}).Where("author_id=? AND status='public' AND deleted_at IS NULL", u.ID).Count(&posts)
	return gin.H{"user": u, "following": f > 0, "blocked": b > 0, "followers": followers, "posts": posts}, nil
}
func (a *App) people(c *gin.Context) (any, error) {
	users := []model.User{}
	q := trim(c.Query("q"))
	query := a.DB.Model(&model.User{}).Where("NOT banned")
	switch c.Query("scope") {
	case "following", "blocked":
		if current(c) == nil {
			return nil, fail(401, "请先登录")
		}
		kind := "follow"
		if c.Query("scope") == "blocked" {
			kind = "block"
		}
		query = query.Where("id IN (SELECT target FROM interactions WHERE kind=? AND user_id=?)", kind, uid(c))
	default:
		if q == "" {
			return users, nil
		}
	}
	if q != "" {
		query = query.Where("strpos(lower(username),lower(?))>0 OR strpos(lower(display_name),lower(?))>0", q, q)
	}
	e := query.Order("id DESC").Limit(80).Find(&users).Error
	return users, e
}
