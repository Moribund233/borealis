package model

// Tag 标签模型，用于文章和项目。
type Tag struct {
	Base
	Label     string `gorm:"type:text;uniqueIndex:idx_tags_label" json:"label"`
	ClassName string `gorm:"type:text" json:"class_name"`
	Color     string `gorm:"type:text" json:"color"`
}

// TableName 指定表名。
func (Tag) TableName() string {
	return "tags"
}
