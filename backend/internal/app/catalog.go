package app

import (
	"encoding/json"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func normalizeTopicPath(raw string) (string, error) {
	if trim(raw) == "" {
		return "", nil
	}
	parts := strings.Split(raw, "/")
	if len(parts) > 3 {
		return "", invalid("最多设置三级分类")
	}
	for i, p := range parts {
		p = trim(p)
		if p == "" || p == "." || p == ".." || long(p, 40) || strings.IndexFunc(p, unicode.IsControl) >= 0 {
			return "", invalid("分类请逐级填写，每级限 1 至 40 字")
		}
		parts[i] = p
	}
	return strings.Join(parts, "/"), nil
}

func filterTopic(q *gorm.DB, path string) *gorm.DB {
	if path == "" {
		return q
	}
	// Match a whole segment. In particular A/B does not include A/B2 or treat % as a wildcard.
	return q.Where("(posts.topic_path = ? OR starts_with(posts.topic_path, ?))", path, path+"/")
}
func filterTag(q *gorm.DB, tag string) *gorm.DB {
	if tag == "" {
		return q
	}
	v, _ := json.Marshal([]string{tag})
	return q.Where("posts.tags @> ?::jsonb", string(v))
}

type bucket struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// Each facet counts all visible results before pagination. Selecting a path
// narrows the available tags and selecting a tag narrows the paths.
func (a *App) catalog(c *gin.Context) (any, error) {
	base, e := a.postQuery(c)
	if e != nil {
		return nil, e
	}
	path, e := normalizeTopicPath(c.Query("topicPath"))
	if e != nil {
		return nil, e
	}
	paths, tags := []bucket{}, []bucket{}
	// A new note should not reorder a course's chapters. Use the first visible
	// article in each path, while popular tags remain sorted by frequency.
	byPath := filterTag(base.Session(&gorm.Session{}), trim(c.Query("tag"))).Select("posts.id, posts.topic_path")
	if e = a.DB.Table("(?) AS visible", byPath).Select("topic_path AS name, count(*) AS count").Group("topic_path").Order("min(id)").Scan(&paths).Error; e != nil {
		return nil, e
	}
	byTag := filterTopic(base.Session(&gorm.Session{}), path).Select("posts.tags")
	if e = a.DB.Table("(?) AS visible", byTag).Joins("CROSS JOIN LATERAL jsonb_array_elements_text(visible.tags) AS tag(name)").Select("tag.name, count(*) AS count").Group("tag.name").Order("count DESC, tag.name").Scan(&tags).Error; e != nil {
		return nil, e
	}
	return gin.H{"paths": paths, "tags": tags}, nil
}
