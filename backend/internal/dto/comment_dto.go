package dto

// CreateCommentRequest 创建评论请求。
type CreateCommentRequest struct {
	PostID  string `json:"postId" binding:"required"`
	Author  string `json:"author" binding:"required"`
	Email   string `json:"email"`
	Content string `json:"content" binding:"required"`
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
	PostID     string `form:"postId"`
	Approved   string `form:"approved"` // "true", "false", "" (all)
	Search     string `form:"search"`
	Sort       string `form:"sort"`
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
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
