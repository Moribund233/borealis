package model

// Comment 评论模型。
type Comment struct {
	Base
	PostID     string `gorm:"type:text;index:idx_comments_post_id;not null" json:"post_id"`
	Author     string `gorm:"type:text;not null" json:"author"`
	Email      string `gorm:"type:text" json:"email"`
	Content    string `gorm:"type:text;not null" json:"content"`
	IsApproved bool   `gorm:"index:idx_comments_is_approved;default:false" json:"is_approved"`
	// parent_id 为空表示顶层评论；非空时恒指向同文章的顶层评论。
	ParentID    string `gorm:"index:idx_comments_parent_id" json:"parent_id"`
	ReplyTo     string `gorm:"type:text" json:"reply_to"`
	IsWebmaster bool   `gorm:"default:false" json:"is_webmaster"`
}

// TableName 指定表名。
func (Comment) TableName() string {
	return "comments"
}
