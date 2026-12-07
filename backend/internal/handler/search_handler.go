package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// SearchHandler 处理公开搜索 HTTP 请求。
type SearchHandler struct {
	searchService *service.SearchService
}

// NewSearchHandler 绑定依赖并返回 SearchHandler 实例，自身不发起 IO。
func NewSearchHandler(searchService *service.SearchService) *SearchHandler {
	return &SearchHandler{searchService: searchService}
}

// SearchPosts 执行全文搜索（GET /api/search?q=&page=&size=）。
//
// q 为空时返回空结果而非报错。搜索词被当作整体短语匹配，不支持 AND/OR/通配语法；
// page 与 size 是字符串转数字后传入的，非法值会退化为 0 再由 service 层归一化。
func (h *SearchHandler) SearchPosts(c *gin.Context) {
	query := c.Query("q")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	result, err := h.searchService.SearchPostsPublic(query, page, pageSize)
	if err != nil {
		handleInternalError(c, err, "failed to search posts")
		return
	}
	response.OK(c, result)
}
