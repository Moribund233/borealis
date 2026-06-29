package model

import (
	"time"
)

// ProjectLink 表示项目的外部链接（如 GitHub、Demo）。
type ProjectLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Project 项目模型。
type Project struct {
	Base
	Slug         string     `gorm:"type:text;uniqueIndex:idx_projects_slug" json:"slug"`
	Name         string     `gorm:"type:text;not null" json:"name"`
	Description  string     `gorm:"type:text" json:"description"`
	Stars        int64      `json:"stars"`
	Language     string     `gorm:"type:text;index:idx_projects_language" json:"language"`
	LangColor    string     `gorm:"type:text" json:"lang_color"`
	Icon         string     `gorm:"type:text" json:"icon"`
	IconGradient string     `gorm:"type:text" json:"icon_gradient"`
	Featured     bool       `gorm:"index:idx_projects_featured" json:"featured"`
	UpdatedAt    *time.Time `json:"updated_at"`
	Links        string     `gorm:"type:text" json:"links"` // JSON 序列化后的 ProjectLink 数组

	CategoryID string    `gorm:"type:text;index:idx_projects_category" json:"category_id"`
	Category   *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tags       []Tag     `gorm:"many2many:project_tags;" json:"tags,omitempty"`
}

// TableName 指定表名。
func (Project) TableName() string {
	return "projects"
}
