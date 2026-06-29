package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// APIHandler 处理所有公开 API。
type APIHandler struct {
	postService    *service.PostService
	projectService *service.ProjectService
	siteService    *service.SiteService
	archiveService *service.ArchiveService
	rssService     *service.RSSService
}

// NewAPIHandler 创建 APIHandler 实例。
func NewAPIHandler(
	postService *service.PostService,
	projectService *service.ProjectService,
	siteService *service.SiteService,
	archiveService *service.ArchiveService,
	rssService *service.RSSService,
) *APIHandler {
	return &APIHandler{
		postService:    postService,
		projectService: projectService,
		siteService:    siteService,
		archiveService: archiveService,
		rssService:     rssService,
	}
}

// GetSite 返回站点基本信息。
func (h *APIHandler) GetSite(c *gin.Context) {
	info, err := h.siteService.GetSiteInfo()
	if err != nil {
		handleInternalError(c, err, "failed to get site info")
		return
	}
	response.OK(c, info)
}

// GetNavigation 返回导航数据。
func (h *APIHandler) GetNavigation(c *gin.Context) {
	response.OK(c, h.siteService.GetNavigation())
}

// GetStats 返回站点统计数据。
func (h *APIHandler) GetStats(c *gin.Context) {
	stats, err := h.siteService.GetStats()
	if err != nil {
		handleInternalError(c, err, "failed to get site stats")
		return
	}
	response.OK(c, stats)
}

// GetTags 返回所有标签。
func (h *APIHandler) GetTags(c *gin.Context) {
	tags, err := h.siteService.ListTags()
	if err != nil {
		handleInternalError(c, err, "failed to list tags")
		return
	}
	response.OK(c, tags)
}

// GetCategories 返回所有分类。
func (h *APIHandler) GetCategories(c *gin.Context) {
	categories, err := h.siteService.ListCategories()
	if err != nil {
		handleInternalError(c, err, "failed to list categories")
		return
	}
	response.OK(c, categories)
}

// ListPosts 返回文章列表。
func (h *APIHandler) ListPosts(c *gin.Context) {
	tag := c.Query("tag")
	sort := c.Query("sort")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	result, err := h.postService.ListPosts(tag, sort, page, pageSize)
	if err != nil {
		handleInternalError(c, err, "failed to list posts")
		return
	}
	response.OK(c, result)
}

// GetPost 返回文章详情。
func (h *APIHandler) GetPost(c *gin.Context) {
	slug := c.Param("slug")
	post, err := h.postService.GetPost(slug)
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

// GetFeaturedPost 返回特色文章。
func (h *APIHandler) GetFeaturedPost(c *gin.Context) {
	post, err := h.postService.GetFeaturedPost()
	if err != nil {
		handleInternalError(c, err, "failed to get featured post")
		return
	}
	if post == nil {
		response.OK(c, nil)
		return
	}
	response.OK(c, post)
}

// GetRelatedPosts 返回相关文章。
func (h *APIHandler) GetRelatedPosts(c *gin.Context) {
	slug := c.Param("slug")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "4"))
	posts, err := h.postService.GetRelatedPosts(slug, limit)
	if err != nil {
		handleInternalError(c, err, "failed to get related posts")
		return
	}
	response.OK(c, posts)
}

// GetPostPrevNext 返回文章上一篇/下一篇。
func (h *APIHandler) GetPostPrevNext(c *gin.Context) {
	slug := c.Param("slug")
	nav, err := h.postService.GetPrevNext(slug)
	if err != nil {
		handleInternalError(c, err, "failed to get post navigation")
		return
	}
	response.OK(c, nav)
}

// ListProjects 返回项目列表。
func (h *APIHandler) ListProjects(c *gin.Context) {
	language := c.Query("language")
	projects, err := h.projectService.ListProjects(language)
	if err != nil {
		handleInternalError(c, err, "failed to list projects")
		return
	}
	response.OK(c, projects)
}

// GetFeaturedProject 返回特色项目。
func (h *APIHandler) GetFeaturedProject(c *gin.Context) {
	project, err := h.projectService.GetFeaturedProject()
	if err != nil {
		handleInternalError(c, err, "failed to get featured project")
		return
	}
	if project == nil {
		response.OK(c, nil)
		return
	}
	response.OK(c, project)
}

// GetArchive 返回归档数据。
func (h *APIHandler) GetArchive(c *gin.Context) {
	archive, err := h.archiveService.GetArchive()
	if err != nil {
		handleInternalError(c, err, "failed to get archive")
		return
	}
	response.OK(c, archive)
}

// GetRSS 返回 RSS 2.0 订阅源。
func (h *APIHandler) GetRSS(c *gin.Context) {
	rss, err := h.rssService.GenerateRSS()
	if err != nil {
		handleInternalError(c, err, "failed to generate rss")
		return
	}
	c.Data(http.StatusOK, "application/rss+xml; charset=utf-8", []byte(rss))
}
