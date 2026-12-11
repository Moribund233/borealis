package dto

// CreateCommentRequest 创建评论请求。
//
// 评论是匿名入口，提交后立即公开，事后由后台按文章退审/删除。
// 所有字符串字段都限制长度：正文上限 10000 字符，
// 避免单条请求接近 MAX_BODY_SIZE 后被整段写库并在每次读取时原样返回。
type CreateCommentRequest struct {
	PostID  string `json:"postId" binding:"required"`
	Author  string `json:"author" binding:"required,max=100"`
	Email   string `json:"email" binding:"omitempty,max=254"`
	Content string `json:"content" binding:"required,max=10000"`
}

// CommentItem 公开评论响应。
type CommentItem struct {
	ID        string `json:"id"`
	PostID    string `json:"postId"`
	Author    string `json:"author"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
}

// AdminCommentItem 管理员评论列表项。
type AdminCommentItem struct {
	ID         string `json:"id"`
	PostID     string `json:"postId"`
	PostTitle  string `json:"postTitle,omitempty"`
	Author     string `json:"author"`
	Email      string `json:"email"`
	Content    string `json:"content"`
	IsApproved bool   `json:"isApproved"`
	CreatedAt  string `json:"createdAt"`
}

// AdminCommentListRequest 管理员评论列表请求。
type AdminCommentListRequest struct {
	PostID   string `form:"postId"`
	Approved string `form:"approved"` // "true", "false", "" (all)
	Search   string `form:"search"`
	Sort     string `form:"sort"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
}

// AdminCommentPagination 管理员评论分页响应。
type AdminCommentPagination struct {
	List  []AdminCommentItem `json:"list"`
	Total int64              `json:"total"`
	Page  int                `json:"page"`
	Size  int                `json:"size"`
}

// CommentListResult 公开评论列表响应。
type CommentListResult struct {
	List  []CommentItem `json:"list"`
	Total int64         `json:"total"`
}
