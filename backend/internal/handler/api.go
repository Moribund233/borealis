package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// APIHandler 承载所有无需登录的公开接口：站点信息、文章、项目、归档与 RSS。
//
// 公开接口没有认证与权限校验，因此任何“不该被匿名看到”的过滤都必须落在
// service/repository 层，不能指望这里补。
type APIHandler struct {
	postService    *service.PostService
	projectService *service.ProjectService
	siteService    *service.SiteService
	archiveService *service.ArchiveService
	rssService     *service.RSSService
	settings       *service.SystemSettingsService
}

// NewAPIHandler 绑定依赖并返回 APIHandler 实例，自身不发起 IO。
//
// settings 用于读取系统设置里的功能开关（目前是 RSS）；传 nil 时按默认值处理，
// 便于只关心业务逻辑的测试少搭一套配置。
func NewAPIHandler(
	postService *service.PostService,
	projectService *service.ProjectService,
	siteService *service.SiteService,
	archiveService *service.ArchiveService,
	rssService *service.RSSService,
	settings *service.SystemSettingsService,
) *APIHandler {
	return &APIHandler{
		postService:    postService,
		projectService: projectService,
		siteService:    siteService,
		archiveService: archiveService,
		rssService:     rssService,
		settings:       settings,
	}
}

// GetSite 返回站点基本信息（标题、作者、社交链接等），结果来自 SiteCache。
func (h *APIHandler) GetSite(c *gin.Context) {
	info, err := h.siteService.GetSiteInfo()
	if err != nil {
		handleInternalError(c, err, "failed to get site info")
		return
	}
	response.OK(c, info)
}

// GetNavigation 返回导航配置；配置缺失或 JSON 解析失败时回落内置默认导航，不会报错。
func (h *APIHandler) GetNavigation(c *gin.Context) {
	response.OK(c, h.siteService.GetNavigation())
}

// GetStats 返回站点统计（文章数、项目数、总阅读量等）。
//
// 这些数字来自 site_config 里人工维护的展示文案（"42"、"128k"），不是实时统计；
// 需要用真实数据的地方请走 GetRealStats。
func (h *APIHandler) GetStats(c *gin.Context) {
	stats, err := h.siteService.GetStats()
	if err != nil {
		handleInternalError(c, err, "failed to get site stats")
		return
	}
	response.OK(c, stats)
}

// GetRealStats 返回实时统计（文章/项目/标签/分类数与总阅读量），每次请求查库。
//
// 与 GetStats 并存而不是替换它：首页上那些好看的展示数字是配置的一部分，换掉会让
// 页面变难看；但这个接口的数字可以直接用于图表或"共 N 篇"这类需要准确的文案。
func (h *APIHandler) GetRealStats(c *gin.Context) {
	stats, err := h.siteService.GetRealStats()
	if err != nil {
		handleInternalError(c, err, "failed to get real time site stats")
		return
	}
	response.OK(c, stats)
}

// GetTags 返回全部标签（含颜色与样式类），供前端渲染筛选条。
func (h *APIHandler) GetTags(c *gin.Context) {
	tags, err := h.siteService.ListTags()
	if err != nil {
		handleInternalError(c, err, "failed to list tags")
		return
	}
	response.OK(c, tags)
}

// GetCategories 返回全部分类，按名称升序。
func (h *APIHandler) GetCategories(c *gin.Context) {
	categories, err := h.siteService.ListCategories()
	if err != nil {
		handleInternalError(c, err, "failed to list categories")
		return
	}
	response.OK(c, categories)
}

// ListPosts 返回已发布文章的分页列表（GET /api/posts）。
//
// 查询参数：category 按分类名过滤，tag 按标签名过滤，sort 支持
// latest/oldest/popular/title，page 默认 1，size 默认 10。两个筛选维度按名称
// 匹配（不是 ID），可以同时给。参数非法（非数字）时按默认值处理而不报错，
// 取值范围由 service 层的 Normalize 再兜一次底，所以返回体里的 page/size 才是
// 最终生效值。
func (h *APIHandler) ListPosts(c *gin.Context) {
	category := c.Query("category")
	tag := c.Query("tag")
	sort := c.Query("sort")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	result, err := h.postService.ListPosts(category, tag, sort, page, pageSize)
	if err != nil {
		handleInternalError(c, err, "failed to list posts")
		return
	}
	response.OK(c, result)
}

// GetPost 返回文章详情（GET /api/posts/:slug）。
//
// service.GetPost 只返回已发布文章，草稿与不存在的 slug 一样得到 404，
// 因此匿名访问者无法借这个接口探测草稿是否存在。查不到时返回 404。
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

// GetFeaturedPost 返回被标记为特色的文章（GET /api/posts/featured）。
//
// 没有特色文章时返回 `{"data": null}` 而不是 404，前端需自行处理空值；
// 结果来自进程内缓存，后台改动后需等服务层失效缓存才会更新。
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

// GetRelatedPosts 返回与给定文章共享标签的其它已发布文章。
//
// limit 由查询参数给出，缺省 4，非数字按 0 处理并由 service 层回落默认值；
// 只统计已发布文章，slug 不存在时返回空数组而不是 404。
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

// GetPostPrevNext 返回按发布时间排序的上一篇与下一篇（GET /api/posts/:slug/prev-next）。
//
// 边界处的字段为 null（service 层把零值 Post 翻译成 nil）；slug 不存在时两个
// 字段都是 null，不会返回 404。
func (h *APIHandler) GetPostPrevNext(c *gin.Context) {
	slug := c.Param("slug")
	nav, err := h.postService.GetPrevNext(slug)
	if err != nil {
		handleInternalError(c, err, "failed to get post navigation")
		return
	}
	response.OK(c, nav)
}

// ListProjects 返回一页项目列表（GET /api/projects）。
//
// language 为空表示不筛选，page/size 非法时由 service 归一化（page 视为 1，
// size 回到 10）。排序固定 stars 倒序，前台可以按 Total 与 Size 算总页数。
func (h *APIHandler) ListProjects(c *gin.Context) {
	language := c.Query("language")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	result, err := h.projectService.ListProjects(language, page, size)
	if err != nil {
		handleInternalError(c, err, "failed to list projects")
		return
	}
	response.OK(c, result)
}

// GetProject 按 slug 返回项目详情；不存在时返回 404。
//
// 项目没有草稿态，创建即前台可见，所以这里不需要像文章那样判断发布状态。
func (h *APIHandler) GetProject(c *gin.Context) {
	slug := c.Param("slug")
	project, err := h.projectService.GetProject(slug)
	if err != nil {
		handleInternalError(c, err, "failed to get project")
		return
	}
	if project == nil {
		response.NotFound(c, "project not found")
		return
	}
	response.OK(c, project)
}

// GetFeaturedProject 返回特色项目；没有时返回 data 为 null 的 200，而不是 404。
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

// GetArchive 返回按年月分组的已发布文章归档（GET /api/archive）。
//
// 分组同时按年份与月份倒序，只包含已发布的文章；空归档也会被缓存，
// 因此新建文章后需等后台操作触发缓存失效才会出现在这里。
func (h *APIHandler) GetArchive(c *gin.Context) {
	archive, err := h.archiveService.GetArchive()
	if err != nil {
		handleInternalError(c, err, "failed to get archive")
		return
	}
	response.OK(c, archive)
}

// GetRSS 输出 RSS 2.0 订阅源（最近若干篇已发布文章）。
//
// 站点链接优先取配置的 BASE_URL，未配置时回落 http://localhost:8080，
// 生产环境忘配会让订阅源里的链接指向本机。
// 系统设置里关掉 RSS 后返回 404 而不是空 feed：空 feed 会让订阅端以为站点还在、
// 只是文章被删光了。
func (h *APIHandler) GetRSS(c *gin.Context) {
	if h.settings != nil {
		enabled, err := h.settings.RSSEnabled()
		if err != nil {
			handleInternalError(c, err, "failed to read rss setting")
			return
		}
		if !enabled {
			response.Error(c, http.StatusNotFound, "rss feed is disabled")
			return
		}
	}

	rss, err := h.rssService.GenerateRSS()
	if err != nil {
		handleInternalError(c, err, "failed to generate rss")
		return
	}
	c.Data(http.StatusOK, "application/rss+xml; charset=utf-8", []byte(rss))
}
