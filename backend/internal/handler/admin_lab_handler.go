package handler

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/middleware"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
	"github.com/molder/borealis/pkg/slug"
	"gorm.io/gorm"
)

// AdminLabHandler 处理实验室应用的管理 HTTP 请求。
type AdminLabHandler struct {
	labService *service.AdminLabService
	// maxUploadSize 与全局 MAX_UPLOAD_SIZE 对齐，用于在解析 multipart 前先拦掉
	// 明显超限的请求体，避免把整包读进内存后才拒绝。
	maxUploadSize int64
}

// NewAdminLabHandler 绑定依赖并返回实例，自身不发起 IO。
func NewAdminLabHandler(labService *service.AdminLabService, maxUploadSize int64) *AdminLabHandler {
	return &AdminLabHandler{labService: labService, maxUploadSize: maxUploadSize}
}

// Upload 接收 zip 包并安装一个实验室应用（POST /api/admin/lab/apps）。
//
// 表单字段：slug、name、description（可选）、file（zip 包，也接受 bundle）。
//
// 与资源上传的差异：那边允许多文件、部分失败会留下残留；这里一次只装一个应用，
// service 层用临时目录 + rename 保证失败不留半装状态，因此返回体是单个条目
// 而不是数组。
func (h *AdminLabHandler) Upload(c *gin.Context) {
	info, ok := middleware.GetAuthInfo(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	// 先按声明的大小挡一次：multipart 解析会把内容写进内存或临时文件，
	// 等到 service 里再判断已经晚了。
	if h.maxUploadSize > 0 && c.Request.ContentLength > h.maxUploadSize {
		response.BadRequest(c, "上传内容超过大小上限")
		return
	}

	// 兼容 file 与 bundle 两个字段名，避免前端改字段就要动后端。
	fileHeader, err := c.FormFile("file")
	if err != nil {
		fileHeader, err = c.FormFile("bundle")
		if err != nil {
			response.BadRequest(c, "缺少上传文件（字段名 file）")
			return
		}
	}

	opened, err := fileHeader.Open()
	if err != nil {
		response.BadRequest(c, "无法读取上传文件")
		return
	}
	defer opened.Close()

	// 限制实际读取量：ContentLength 可以被客户端谎报。
	limit := h.maxUploadSize
	if limit <= 0 {
		limit = 50 << 20
	}
	bundle, err := io.ReadAll(io.LimitReader(opened, limit+1))
	if err != nil {
		response.BadRequest(c, "无法读取上传文件")
		return
	}
	if int64(len(bundle)) > limit {
		response.BadRequest(c, "上传内容超过大小上限")
		return
	}

	name := c.PostForm("name")
	// slug 缺省时用名称生成，省得前端多填一次；具体合法性仍由 service 校验。
	rawSlug := c.PostForm("slug")
	if rawSlug == "" {
		rawSlug = asciiSlug(name)
	}

	item, err := h.labService.Install(service.LabAppUpload{
		Slug:        rawSlug,
		Name:        name,
		Description: c.PostForm("description"),
		Bundle:      bundle,
		AdminID:     info.AdminID,
	})
	if err != nil {
		h.writeServiceError(c, err)
		return
	}

	response.OK(c, item)
}

// List 返回后台应用分页列表（GET /api/admin/lab/apps）。
func (h *AdminLabHandler) List(c *gin.Context) {
	var req dto.AdminLabAppListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "invalid query: "+err.Error())
		return
	}

	result, err := h.labService.List(req)
	if err != nil {
		handleInternalError(c, err, "failed to list lab apps")
		return
	}
	response.OK(c, result)
}

// Update 修改应用元信息或启用状态（PUT /api/admin/lab/apps/:id）。
func (h *AdminLabHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.AdminLabAppUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	item, err := h.labService.Update(id, req)
	if err != nil {
		h.writeServiceError(c, err)
		return
	}
	response.OK(c, item)
}

// Delete 删除应用记录与磁盘目录（DELETE /api/admin/lab/apps/:id）。
func (h *AdminLabHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.labService.Delete(id); err != nil {
		h.writeServiceError(c, err)
		return
	}
	response.OKWithMessage(c, "lab app deleted", nil)
}

// asciiSlug 从名称派生一个只含 [a-z0-9-] 的 slug。
//
// 不能直接用 pkg/slug.Generate：它会保留汉字，而应用 slug 同时是磁盘目录名与
// URL 段，service 层只接受 ASCII。中文名称派生不出 slug 时返回空串，
// service 会给出「需要显式提供 slug」的提示，比悄悄生成一个乱码目录好。
func asciiSlug(name string) string {
	generated := slug.Generate(name)
	var b strings.Builder
	for _, r := range generated {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	return strings.Trim(b.String(), "-")
}

// writeServiceError 把 service 层的错误分类成合适的 HTTP 状态码。
//
// 三种语义必须分开，不能统一 500：
//   - 上传内容不合法 / slug 冲突 → 400，调用方可以改；
//   - 记录不存在 → 404；
//   - 其它（磁盘、数据库）→ 500。
func (h *AdminLabHandler) writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrLabUploadInvalid), errors.Is(err, service.ErrLabSlugTaken):
		response.BadRequest(c, err.Error())
	case errors.Is(err, gorm.ErrRecordNotFound):
		response.NotFound(c, "lab app not found")
	default:
		handleInternalError(c, err, "lab app operation failed")
	}
}
