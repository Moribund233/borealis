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

// NewSearchHandler 创建 SearchHandler 实例。
func NewSearchHandler(searchService *service.SearchService) *SearchHandler {
	return &SearchHandler{searchService: searchService}
}

// SearchPosts 搜索已发布的文章。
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
