package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// AdminPostHandler 处理管理员文章管理 HTTP 请求。
type AdminPostHandler struct {
	postService *service.AdminPostService
}

// NewAdminPostHandler 绑定依赖并返回 AdminPostHandler 实例，自身不发起 IO。
func NewAdminPostHandler(postService *service.AdminPostService) *AdminPostHandler {
	return &AdminPostHandler{postService: postService}
}

// List 返回管理员文章列表，含草稿与未发布内容。
//
// 查询参数见 dto.AdminPostListRequest；非法分页值不报错，由 service 归一化后
// 反映在返回体的 Page/Size 里。筛选条件为空表示不限，不是"什么都不返回"。
func (h *AdminPostHandler) List(c *gin.Context) {
	var req dto.AdminPostListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	result, err := h.postService.List(req)
	if err != nil {
		handleInternalError(c, err, "failed to list posts")
		return
	}
	response.OK(c, result)
}

// GetByID 按路径参数 id 返回文章详情（含草稿），不存在时返回 404。
//
// service 用 (nil, nil) 表示"没找到"，本方法负责翻译成 404；查询层面的错误走
// handleInternalError 统一成 500，错误细节不会透传给客户端。
func (h *AdminPostHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	post, err := h.postService.GetByID(id)
	if err != nil {
		handleInternalError(c, err, "failed to get post")
		return
	}
	if post == nil {
		response.NotFound(c, "post not found")
		return
	}
	response.OK(c, post)
}

// Create 新建文章，请求体经 dto.CreatePostRequest 校验后交给 service。
//
// 校验失败与业务错误（slug 冲突）都按 400 返回，业务错误文案直接透传给客户端。
// 创建不自动发布：Status 留空即为草稿，要上线还需再调 Publish。
func (h *AdminPostHandler) Create(c *gin.Context) {
	var req dto.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	post, err := h.postService.Create(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, post)
}

// Update 全量覆盖文章的可编辑字段。
//
// 请求体校验失败返回 400；service 返回的 (nil, nil) 表示文章不存在，翻译成 404；
// 其余业务错误（如 slug 冲突）同样按 400 返回并透传文案。请求里没带的字段会被
// 写成零值，这不是局部更新。
func (h *AdminPostHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}

	post, err := h.postService.Update(id, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if post == nil {
		response.NotFound(c, "post not found")
		return
	}
	response.OK(c, post)
}

// Delete 软删除文章并清掉其 FTS 索引条目与标签关联。
//
// 成功返回统一文案 "post deleted"；id 不存在也返回成功，因为底层影响 0 行并不
// 报错。磁盘上没有任何级联动作，文章正文只存在于数据库里。
func (h *AdminPostHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.postService.Delete(id); err != nil {
		handleInternalError(c, err, "failed to delete post")
		return
	}
	response.OKWithMessage(c, "post deleted", nil)
}

// Publish 将文章标记为已发布。
//
// id 不存在时 service 不报错（影响 0 行），这里同样返回成功——客户端不能靠
// 这个接口判断文章是否真实存在。
func (h *AdminPostHandler) Publish(c *gin.Context) {
	h.updateStatus(c, h.postService.Publish)
}

// Unpublish 把文章退回草稿状态。
//
// 只改状态，不清空 published_at，因此再次发布时会沿用原来的首发时间。
// 与 Publish 一样，id 不存在也算成功。
func (h *AdminPostHandler) Unpublish(c *gin.Context) {
	h.updateStatus(c, h.postService.Unpublish)
}

// Feature 把文章设为特色文章；设为 true 后公开侧的 GetFeaturedPost 才会返回它。
//
// 特色标记之间不互斥，可以同时有多篇文章带这个标记，此时公开侧取发布时间最新的
// 那一篇。id 不存在也算成功，失败时 handleInternalError 返回 500。
func (h *AdminPostHandler) Feature(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.postService.Feature(id, true) })
}

// Unfeature 取消文章的特色标记；公开侧的特色文章随之换成下一篇（或变成 null）。
//
// 与 Feature 同为幂等操作：本来就不是特色文章时也返回成功。
func (h *AdminPostHandler) Unfeature(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.postService.Feature(id, false) })
}

// Pin 置顶文章。
//
// 置顶只在后台列表与公开列表的排序中体现，不影响 published_at 与访问路径。
func (h *AdminPostHandler) Pin(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.postService.Pin(id, true) })
}

// Unpin 取消置顶，文章回落到按发布时间或热度排序的常规位置。
//
// 置顶标记保留在数据库里只是被置为 false，不会删除任何记录。
func (h *AdminPostHandler) Unpin(c *gin.Context) {
	h.updateBool(c, func(id string) error { return h.postService.Pin(id, false) })
}

// Batch 对多篇文章执行同一个动作（POST /api/admin/posts/batch）。
//
// 请求体为 {action, ids}，action 取 publish/unpublish/feature/unfeature/pin/unpin/delete。
// **不保证原子性**：逐条执行，单条失败不影响其余，因此响应恒为 200 并携带
// succeeded/failed 与逐条明细——用 4xx 表达"部分失败"会让前端误以为整批都没生效。
// 只有请求体本身非法（未知 action、空 ids、超过 BatchMaxIDs）才按 400 拒绝。
func (h *AdminPostHandler) Batch(c *gin.Context) {
	var req dto.AdminBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBadRequest(c, err)
		return
	}
	if len(req.IDs) > dto.BatchMaxIDs {
		response.BadRequest(c, fmt.Sprintf("too many ids: at most %d per request", dto.BatchMaxIDs))
		return
	}

	result, err := h.postService.Batch(req.Action, req.IDs)
	if err != nil {
		handleInternalError(c, err, "failed to batch update posts")
		return
	}
	response.OK(c, result)
}

type statusAction func(string) error
type boolAction func(string) error
func (h *AdminPostHandler) updateStatus(c *gin.Context, action statusAction) {
	id := c.Param("id")
	if err := action(id); err != nil {
		handleInternalError(c, err, "failed to update post status")
		return
	}
	response.OKWithMessage(c, "ok", nil)
}

func (h *AdminPostHandler) updateBool(c *gin.Context, action boolAction) {
	id := c.Param("id")
	if err := action(id); err != nil {
		handleInternalError(c, err, "failed to update post")
		return
	}
	response.OKWithMessage(c, "ok", nil)
}
