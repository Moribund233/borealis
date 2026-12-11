package model

// LabComment 实验室应用的气泡评论模型。
//
// 没有审核字段：提交即公开，样式和生命周期由宿主页面的气泡层负责。
type LabComment struct {
	Base
	Slug    string `gorm:"type:text;index:idx_lab_comments_slug_created;not null" json:"slug"`
	Author  string `gorm:"type:text;not null" json:"author"`
	Content string `gorm:"type:text;not null" json:"content"`
}

// TableName 指定表名。
func (LabComment) TableName() string {
	return "lab_comments"
}
