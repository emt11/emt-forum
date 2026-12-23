package model

import "time"

type User struct {
	ID           int64          `json:"id"`
	Username     string         `json:"username"`
	DisplayName  string         `json:"displayName"`
	Avatar       string         `json:"avatar"`
	Bio          string         `json:"bio"`
	Role         string         `json:"role"`
	Banned       bool           `json:"banned"`
	PasswordHash string         `json:"-"`
	RecoveryHash string         `json:"-"`
	Settings     map[string]any `json:"-" gorm:"serializer:json;type:jsonb"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"-"`
}
type Session struct {
	Digest    string `gorm:"primaryKey"`
	UserID    int64
	ExpiresAt time.Time
}
type Category struct {
	Slug        string `json:"slug" gorm:"primaryKey"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`
	Position    int    `json:"position"`
	AdminOnly   bool   `json:"adminOnly"`
	Count       int64  `json:"count" gorm:"->"`
}
type Media struct {
	ID        string    `json:"id" gorm:"type:uuid;primaryKey"`
	OwnerID   int64     `json:"-"`
	Name      string    `json:"name"`
	Mime      string    `json:"mime"`
	Size      int64     `json:"size"`
	Kind      string    `json:"kind"`
	State     string    `json:"state"`
	Preview   bool      `json:"preview"`
	CreatedAt time.Time `json:"createdAt"`
}

func (Media) TableName() string { return "media" }

type Ref struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Mime string `json:"mime"`
	Size int64  `json:"size"`
}

type Game struct {
	Name   string  `json:"name"`
	Status string  `json:"status"`
	Hours  float64 `json:"hours"`
	Score  float64 `json:"score"`
	Story  float64 `json:"story,omitempty"`
	Art    float64 `json:"art,omitempty"`
	Music  float64 `json:"music,omitempty"`
	Play   float64 `json:"play,omitempty"`
}

type Document struct {
	TopicPath   string   `json:"topicPath"`
	Title       string   `json:"title"`
	Category    string   `json:"category"`
	Content     string   `json:"content"`
	Summary     string   `json:"summary"`
	Folder      string   `json:"folder"`
	Tags        []string `json:"tags" gorm:"serializer:json;type:jsonb"`
	Status      string   `json:"status"`
	Readers     []string `json:"readers,omitempty" gorm:"serializer:json;type:jsonb"`
	Attachments []Ref    `json:"attachments" gorm:"serializer:json;type:jsonb"`
	Game        *Game    `json:"game,omitempty" gorm:"serializer:json;type:jsonb"`
}

type Post struct {
	ID          int64 `json:"id"`
	AuthorID    int64 `json:"authorId"`
	Author      User  `json:"author"`
	Document    `gorm:"embedded"`
	Views       int64      `json:"views"`
	Pinned      bool       `json:"pinned"`
	Featured    bool       `json:"featured"`
	Revision    int        `json:"revision"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	DeletedAt   *time.Time `json:"-"`
	Likes       int64      `json:"likes" gorm:"->"`
	Replies     int64      `json:"replies" gorm:"->"`
	Bookmarks   int64      `json:"bookmarks" gorm:"->"`
	Liked       bool       `json:"liked" gorm:"->"`
	Bookmarked  bool       `json:"bookmarked" gorm:"->"`
	Following   bool       `json:"following" gorm:"->"`
}
type Revision struct {
	PostID    int64     `json:"postId" gorm:"primaryKey;autoIncrement:false"`
	Revision  int       `json:"revision" gorm:"primaryKey"`
	Snapshot  Document  `json:"snapshot" gorm:"serializer:json;type:jsonb"`
	CreatedAt time.Time `json:"createdAt"`
}
type Comment struct {
	ID        int64     `json:"id"`
	PostID    int64     `json:"postId"`
	AuthorID  int64     `json:"authorId"`
	Author    User      `json:"author"`
	ParentID  *int64    `json:"parentId,omitempty"`
	Body      string    `json:"body"`
	Image     *string   `json:"image,omitempty" gorm:"type:uuid"`
	CreatedAt time.Time `json:"createdAt"`
	Deleted   bool      `json:"deleted"`
	Likes     int64     `json:"likes" gorm:"->"`
	Liked     bool      `json:"liked" gorm:"->"`
}
type Interaction struct {
	UserID    int64     `json:"userId" gorm:"primaryKey;autoIncrement:false"`
	Target    int64     `json:"target" gorm:"primaryKey;autoIncrement:false"`
	Kind      string    `json:"kind" gorm:"primaryKey"`
	Folder    string    `json:"folder"`
	CreatedAt time.Time `json:"createdAt"`
}
type Notification struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	ActorID   int64     `json:"actorId"`
	Actor     User      `json:"actor"`
	PostID    *int64    `json:"postId,omitempty"`
	Message   string    `json:"message"`
	Seen      bool      `json:"seen"`
	CreatedAt time.Time `json:"createdAt"`
}
type Report struct {
	ID         int64     `json:"id"`
	ReporterID int64     `json:"reporterId"`
	PostID     int64     `json:"postId"`
	CommentID  *int64    `json:"commentId"`
	Reason     string    `json:"reason"`
	Resolved   bool      `json:"resolved"`
	CreatedAt  time.Time `json:"createdAt"`
}
