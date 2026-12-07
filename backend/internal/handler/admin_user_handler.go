package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminUserHandler 处理 owner 对管理员账号的管理请求。
type AdminUserHandler struct {
	userService *service.AdminUserService
}

// NewAdminUserHandler 绑定依赖并返回 AdminUserHandler 实例，自身不发起 IO。
func NewAdminUserHandler(userService *service.AdminUserService) *AdminUserHandler {
	return &AdminUserHandler{userService: userService}
}

// List 返回全部管理员账号；数量通常很少，因此不分页。
func (h *AdminUserHandler) List(c *gin.Context) {
	items, err := h.userService.List()
	if err != nil {
		handleInternalError(c, err, "failed to list admins")
		return
	}
	response.OK(c, items)
}

// Create 新建管理员账号；用户名重复或角色非法时按 400 返回。
func (h *AdminUserHandler) Create(c *gin.Context) {
	var req dto.CreateAdminUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	item, err := h.userService.Create(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, item)
}

// Update 更新指定账号的用户名、邮箱与角色；owner 不能改自己的角色。
func (h *AdminUserHandler) Update(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.UpdateAdminUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	item, err := h.userService.Update(info.AdminID, c.Param("id"), req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if item == nil {
		response.NotFound(c, "admin not found")
		return
	}
	response.OK(c, item)
}

// ResetPassword 由 owner 重置指定账号的密码；成功后目标账号的历史令牌全部失效。
func (h *AdminUserHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetAdminUserPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	ok, err := h.userService.ResetPassword(c.Param("id"), req.NewPassword)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if !ok {
		response.NotFound(c, "admin not found")
		return
	}
	response.OKWithMessage(c, "password reset", nil)
}

// Delete 软删除指定账号；owner 不能删除自己。
func (h *AdminUserHandler) Delete(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := h.userService.Delete(info.AdminID, c.Param("id")); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OKWithMessage(c, "admin deleted", nil)
}
