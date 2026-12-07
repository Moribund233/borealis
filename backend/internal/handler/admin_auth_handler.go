package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminAuthHandler 处理管理员认证相关 HTTP 请求。
type AdminAuthHandler struct {
	authService *service.AdminAuthService
}

// NewAdminAuthHandler 绑定依赖并返回 AdminAuthHandler 实例，自身不发起 IO。
func NewAdminAuthHandler(authService *service.AdminAuthService) *AdminAuthHandler {
	return &AdminAuthHandler{authService: authService}
}

// Login 校验账号密码并签发一对令牌（POST /api/admin/login）。
//
// 用户名不存在与密码错误返回同一条 "invalid username or password"，不区分原因，
// 避免账号枚举。所有失败都是 401，不区分校验失败与认证失败。
func (h *AdminAuthHandler) Login(c *gin.Context) {
	var req dto.AdminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	result, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	response.OK(c, dto.AdminLoginResponse{
		AdminID:      result.AdminID,
		Username:     result.Username,
		Role:         result.Role,
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
	})
}

// Refresh 用刷新令牌换一对新的访问令牌与刷新令牌（公开端点，不需要认证头）。
//
// 刷新是一次性的：换发成功后旧的那一对立即作废，同一个刷新令牌不能再用第二次；
// 已登出会话的刷新令牌同样会被拒绝。失败统一 401。
func (h *AdminAuthHandler) Refresh(c *gin.Context) {
	var req dto.AdminRefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	result, err := h.authService.Refresh(req.RefreshToken)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	response.OK(c, dto.AdminLoginResponse{
		AdminID:      result.AdminID,
		Username:     result.Username,
		Role:         result.Role,
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
	})
}

// Logout 使当前这次登录的令牌对立即失效（POST /api/admin/logout，需要认证）。
//
// 按会话吊销：同一对令牌里的访问令牌与刷新令牌会一起作废，因此登出后不能用刷新
// 令牌把会话续回来；其他设备上的会话不受影响。请求缺少认证信息时返回 401。
func (h *AdminAuthHandler) Logout(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	_ = h.authService.Logout(service.LogoutRequest{
		TokenID:   info.TokenID,
		SessionID: info.SessionID,
		ExpiresAt: info.ExpiresAt,
	})
	response.OKWithMessage(c, "logout success", nil)
}

// Profile 返回当前登录管理员自己的信息。
//
// 管理员身份取自鉴权中间件写入 ctx 的 AuthInfo，**不接受路径或查询参数指定他人**。
// 中间件没注入时返回 401；查库失败走 handleInternalError 返回 500。
func (h *AdminAuthHandler) Profile(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	profile, err := h.authService.GetProfile(info.AdminID)
	if err != nil {
		handleInternalError(c, err, "failed to get profile")
		return
	}

	response.OK(c, profile)
}

// UpdateProfile 修改当前登录管理员的用户名与邮箱。
//
// 用户名冲突等业务错误按 400 返回并透传原因；不会因为改了用户名而使已签发的
// 令牌失效——令牌里存的仍是旧的 AdminID。
func (h *AdminAuthHandler) UpdateProfile(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.AdminUpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	if err := h.authService.UpdateProfile(info.AdminID, req.Username, req.Email); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.OKWithMessage(c, "profile updated", nil)
}

// ChangePassword 校验旧密码后设置新密码。
//
// 旧密码错误返回 401 + "invalid old password"。改密成功后该管理员此前签发的
// 所有令牌（含其他设备上的会话）立即失效，需要用新密码重新登录。
func (h *AdminAuthHandler) ChangePassword(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.AdminChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	if err := h.authService.ChangePassword(info.AdminID, req.OldPassword, req.NewPassword); err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	response.OKWithMessage(c, "password updated", nil)
}
