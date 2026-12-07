package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminBackupHandler 暴露数据库备份、下载与 JSON 导出的后台接口。
//
// 所有接口都要求管理员认证；备份文件按秒命名，导出内容是给人看的快照而非
// 可回灌的归档，详见 AdminBackupService 的注释。
type AdminBackupHandler struct {
	backupService *service.AdminBackupService
	settings      *service.SystemSettingsService
}

// NewAdminBackupHandler 绑定依赖并返回 AdminBackupHandler 实例，自身不发起 IO。
//
// settings 用于读取系统设置里的备份开关（默认关闭）；传 nil 时视为放行，
// 便于只测备份/导出本身的场景。
func NewAdminBackupHandler(backupService *service.AdminBackupService, settings *service.SystemSettingsService) *AdminBackupHandler {
	return &AdminBackupHandler{backupService: backupService, settings: settings}
}

// Create 立即生成一份数据库备份文件（POST /api/admin/backup）。
//
// 备份是同步复制的，数据库越大阻塞越久；调用期间有写入时副本可能不一致。
// 返回的 FileName 可直接用于后续 Download/Delete。
func (h *AdminBackupHandler) Create(c *gin.Context) {
	if h.settings != nil {
		enabled, err := h.settings.BackupEnabled()
		if err != nil {
			handleInternalError(c, err, "failed to read backup setting")
			return
		}
		if !enabled {
			response.Error(c, http.StatusForbidden, "backup is disabled")
			return
		}
	}

	item, err := h.backupService.CreateBackup()
	if err != nil {
		handleInternalError(c, err, "failed to create backup")
		return
	}
	response.OK(c, item)
}

// List 列出备份目录下的全部文件，按修改时间倒序。
//
// 只要备份目录不可读就返回 500；空目录返回空列表而非 404。
func (h *AdminBackupHandler) List(c *gin.Context) {
	backups, err := h.backupService.ListBackups()
	if err != nil {
		handleInternalError(c, err, "failed to list backups")
		return
	}
	response.OK(c, backups)
}

// Download 下载指定的备份文件（GET /api/admin/backup/:fileName）。
//
// fileName 来自路径参数，service 层会做路径穿越校验；校验失败按 400 返回错误原因，
// 因此这里的错误信息是可以直接展示给管理员看的。
func (h *AdminBackupHandler) Download(c *gin.Context) {
	fileName := c.Param("fileName")
	path, err := h.backupService.GetBackupPath(fileName)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	c.FileAttachment(path, fileName)
}

// Delete 删除指定的备份文件（DELETE /api/admin/backup/:fileName）。
//
// 文件名同样经过路径穿越校验；文件不存在时按 400 返回底层错误原因。
func (h *AdminBackupHandler) Delete(c *gin.Context) {
	fileName := c.Param("fileName")
	if err := h.backupService.DeleteBackup(fileName); err != nil {
		handleInternalError(c, err, "failed to delete backup")
		return
	}
	response.OKWithMessage(c, "backup deleted", nil)
}

// ExportJSON 把全部数据导出为 JSON 文件直接回给浏览器。
//
// 响应是附件下载而非 JSON 接口，Content-Type 固定为 application/json; charset=utf-8。
// 导出包含评论作者等数据，属于敏感信息，只应挂在后台鉴权路由下。任一张表查询
// 失败都会整体 500，不会返回半份数据。
func (h *AdminBackupHandler) ExportJSON(c *gin.Context) {
	jsonData, err := h.backupService.ExportJSON()
	if err != nil {
		handleInternalError(c, err, "failed to export data")
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", jsonData)
}

// Restore 用指定备份整体覆盖当前数据库（POST /api/admin/backups/:fileName/restore）。
//
// 这是破坏性操作：恢复完成后当前库的数据全部被备份内容替换。因此：
//   - 只挂在 owner 路由下，editor 拿到它等于拿到了改写全站数据的能力；
//   - 备份开关关闭时同样返回 403，与创建备份的开关语义保持一致；
//   - 恢复前服务层会自动生成一份安全副本，文件名随响应返回，便于回退。
//
// 文件名非法或备份不存在时按 400 返回（错误信息可展示）；备份结构不合法
// （缺表、integrity 失败、没有管理员账号）同样是 400——那是客户端选错了文件，
// 不是服务端故障。
func (h *AdminBackupHandler) Restore(c *gin.Context) {
	if h.settings != nil {
		enabled, err := h.settings.BackupEnabled()
		if err != nil {
			handleInternalError(c, err, "failed to read backup setting")
			return
		}
		if !enabled {
			response.Error(c, http.StatusForbidden, "backup is disabled")
			return
		}
	}

	fileName := c.Param("fileName")
	result, err := h.backupService.RestoreBackup(fileName)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRestoreSource) {
			handleBadRequest(c, err)
			return
		}
		handleInternalError(c, err, "failed to restore backup")
		return
	}
	response.OKWithMessage(c, "database restored", result)
}
