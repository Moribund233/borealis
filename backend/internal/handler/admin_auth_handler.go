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
		response.BadRequest(c, "invalid request: "+err.Error())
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
		response.BadRequest(c, "invalid request: "+err.Error())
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
func (h *AdminAuthHandler) Logout(c *gin.Context) {
	// 当前为无状态 JWT，服务端无需额外清理；返回成功即可。
	// 后续若引入黑名单，可在此读取 token 并加入黑名单。
	response.OKWithMessage(c, "logout success", nil)
}

// Profile 返回当前登录管理员的基本信息。
func (h *AdminAuthHandler) Profile(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	response.OK(c, dto.AdminProfileResponse{
		AdminID:  info.AdminID,
		Username: info.Username,
		Role:     info.Role,
	})
}
