package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminBackupHandler 处理数据备份与导出 HTTP 请求。
type AdminBackupHandler struct {
	backupService *service.AdminBackupService
}

// NewAdminBackupHandler 创建 AdminBackupHandler 实例。
func NewAdminBackupHandler(backupService *service.AdminBackupService) *AdminBackupHandler {
	return &AdminBackupHandler{backupService: backupService}
}

// Create 创建数据库备份。
func (h *AdminBackupHandler) Create(c *gin.Context) {
	item, err := h.backupService.CreateBackup()
	if err != nil {
		handleInternalError(c, err, "failed to create backup")
		return
	}
	response.OK(c, item)
}

// List 列出所有备份文件。
func (h *AdminBackupHandler) List(c *gin.Context) {
	backups, err := h.backupService.ListBackups()
	if err != nil {
		handleInternalError(c, err, "failed to list backups")
		return
	}
	response.OK(c, backups)
}

// Download 下载备份文件。
func (h *AdminBackupHandler) Download(c *gin.Context) {
	fileName := c.Param("fileName")
	path, err := h.backupService.GetBackupPath(fileName)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	c.FileAttachment(path, fileName)
}

// Delete 删除备份文件。
func (h *AdminBackupHandler) Delete(c *gin.Context) {
	fileName := c.Param("fileName")
	if err := h.backupService.DeleteBackup(fileName); err != nil {
		handleInternalError(c, err, "failed to delete backup")
		return
	}
	response.OKWithMessage(c, "backup deleted", nil)
}

// ExportJSON 导出所有数据为 JSON 格式。
func (h *AdminBackupHandler) ExportJSON(c *gin.Context) {
	jsonData, err := h.backupService.ExportJSON()
	if err != nil {
		handleInternalError(c, err, "failed to export data")
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", jsonData)
}
