package dto

// AdminLoginRequest 管理员登录请求参数。
type AdminLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AdminRefreshRequest 刷新令牌请求参数。
type AdminRefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// AdminLoginResponse 管理员登录成功响应。
type AdminLoginResponse struct {
	AdminID      string `json:"admin_id"`
	Username     string `json:"username"`
	Role         string `json:"role"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// AdminProfileResponse 当前管理员信息响应。
type AdminProfileResponse struct {
	AdminID  string `json:"admin_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}
