package model

// Comment 评论模型。
type Comment struct {
	Base
	PostID     string `gorm:"type:text;index:idx_comments_post_id;not null" json:"post_id"`
	Author     string `gorm:"type:text;not null" json:"author"`
	Email      string `gorm:"type:text" json:"email"`
	Content    string `gorm:"type:text;not null" json:"content"`
	IsApproved bool   `gorm:"index:idx_comments_is_approved;default:false" json:"is_approved"`
}

// TableName 指定表名。
func (Comment) TableName() string {
	return "comments"
}
