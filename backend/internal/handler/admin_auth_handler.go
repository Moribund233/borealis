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

// NewAdminAuthHandler 创建 AdminAuthHandler 实例。
func NewAdminAuthHandler(authService *service.AdminAuthService) *AdminAuthHandler {
	return &AdminAuthHandler{authService: authService}
}

// Login 处理管理员登录请求。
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

// Refresh 处理令牌刷新请求。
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

// Logout 处理登出请求。
//
// 将当前访问令牌加入黑名单，使其在过期前失效。
func (h *AdminAuthHandler) Logout(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	_ = h.authService.Logout(service.LogoutRequest{
		TokenID:   info.TokenID,
		ExpiresAt: info.ExpiresAt,
	})
	response.OKWithMessage(c, "logout success", nil)
}

// Profile 返回当前登录管理员的完整信息。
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

// UpdateProfile 处理当前登录管理员修改个人信息（用户名、邮箱）。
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

// ChangePassword 处理当前登录管理员修改密码请求。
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
