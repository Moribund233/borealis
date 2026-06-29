package model

import (
	"time"
)

// PostStatus 表示文章发布状态。
type PostStatus string

const (
	PostStatusDraft     PostStatus = "draft"
	PostStatusPublished PostStatus = "published"
)

// Post 文章模型。
type Post struct {
	Base
	Slug        string     `gorm:"type:text;uniqueIndex:idx_posts_slug" json:"slug"`
	Num         string     `gorm:"type:text" json:"num"`
	Title       string     `gorm:"type:text;not null" json:"title"`
	Excerpt     string     `gorm:"type:text" json:"excerpt"`
	Content     string     `gorm:"type:text" json:"content"`
	Date        *time.Time `json:"date"`
	ReadTime    string     `gorm:"type:text" json:"read_time"`
	Status      PostStatus `gorm:"type:text;index:idx_posts_status_published_at" json:"status"`
	PublishedAt *time.Time `gorm:"index:idx_posts_status_published_at" json:"published_at"`
	Featured    bool       `gorm:"index:idx_posts_featured" json:"featured"`
	Topped      bool       `json:"topped"`
	Views       int64      `json:"views"`
	CoverURL    string     `gorm:"type:text" json:"cover_url"`

	CategoryID string    `gorm:"type:text;index:idx_posts_category" json:"category_id"`
	Category   *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tags       []Tag     `gorm:"many2many:post_tags;" json:"tags,omitempty"`
}

// TableName 指定表名。
func (Post) TableName() string {
	return "posts"
}
