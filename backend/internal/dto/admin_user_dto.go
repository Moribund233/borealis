package dto

// AdminUserItem 管理员账号列表/详情项。密码哈希等敏感字段不出现在响应里。
type AdminUserItem struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	LastLoginAt string `json:"last_login_at,omitempty"`
	CreatedAt   string `json:"created_at"`
}

// CreateAdminUserRequest 创建管理员账号请求。
type CreateAdminUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"omitempty,email,max=254"`
	Password string `json:"password" binding:"required,min=6,max=72"`
	Role     string `json:"role" binding:"omitempty,oneof=owner editor"`
}

// UpdateAdminUserRequest 更新管理员账号请求（全量覆盖用户名、邮箱与角色）。
type UpdateAdminUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"omitempty,email,max=254"`
	Role     string `json:"role" binding:"required,oneof=owner editor"`
}

// ResetAdminUserPasswordRequest 由 owner 重置指定管理员密码。
type ResetAdminUserPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required,min=6,max=72"`
}
