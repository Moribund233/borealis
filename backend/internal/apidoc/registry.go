package apidoc

import "github.com/molder/borealis/internal/dto"

// Route 描述一条对外暴露的 JSON 接口。
//
// Path 使用 gin 的写法（如 /api/posts/:slug），Build 时统一转成 OpenAPI 的
// {slug}；Requests 里的元素既可以是请求体结构体，也可以是 query/path 参数结构体，
// 反射器按各自 tag 决定落到 location 还是 requestBody。
type Route struct {
	// Method 是 HTTP 方法，大写。
	Method string
	// Path 是 gin 风格的路由模板。
	Path string
	// OperationID 是生成的 schema.ts 里操作的名字，全局唯一。
	OperationID string
	// Summary 是接口的一句话说明。
	Summary string
	// Tags 用于在 spec 里分组。
	Tags []string
	// Security 为 true 时该接口要求 Bearer token。
	Security bool
	// Requests 是可选的请求结构体，按顺序喂给反射器。
	Requests []any
	// Response 是 200 响应体，已是 Envelope/Ack 之类的完整信封。
	Response any
	// Errors 是除 200 外需要声明的错误状态码。
	Errors []int
}

const (
	tagPublic  = "public"
	tagAuth    = "auth"
	tagPost    = "admin-posts"
	tagProject = "admin-projects"
	tagTaxon   = "admin-taxonomy"
	tagAsset   = "admin-assets"
	tagOps     = "admin-ops"
	tagOwner   = "owner"
)

// Routes 返回全部需要写进 spec 的接口，顺序与 router.go 的注册顺序保持一致，
// 方便两处对照。
func Routes() []Route {
	return []Route{
		// ---- 健康检查 ----
		{
			Method: "GET", Path: "/health", OperationID: "getHealth",
			Summary: "健康检查，数据库不可用时返回 503", Tags: []string{tagPublic},
			Response: Envelope[HealthStatus]{}, Errors: []int{503},
		},

		// ---- 站点公开信息 ----
		{
			Method: "GET", Path: "/api/site", OperationID: "getSite",
			Summary: "站点配置（标题、作者、统计等）", Tags: []string{tagPublic},
			Response: Envelope[dto.SiteInfo]{},
		},
		{
			Method: "GET", Path: "/api/navigation", OperationID: "getNavigation",
			Summary: "导航状态（被隐藏的入口 id 列表）", Tags: []string{tagPublic},
			Response: Envelope[dto.NavigationState]{},
		},
		{
			Method: "GET", Path: "/api/stats", OperationID: "getStats",
			Summary: "站点统计（缓存）", Tags: []string{tagPublic},
			Response: Envelope[dto.Stats]{},
		},
		{
			Method: "GET", Path: "/api/stats/realtime", OperationID: "getRealStats",
			Summary: "实时统计，绕过缓存", Tags: []string{tagPublic},
			Response: Envelope[dto.RealStats]{},
		},
		{
			Method: "GET", Path: "/api/tags", OperationID: "listTags",
			Summary: "全部标签", Tags: []string{tagPublic},
			Response: Envelope[[]dto.Tag]{},
		},
		{
			Method: "GET", Path: "/api/categories", OperationID: "listCategories",
			Summary: "全部分类", Tags: []string{tagPublic},
			Response: Envelope[[]dto.Category]{},
		},

		// ---- 公开文章 ----
		{
			Method: "GET", Path: "/api/posts", OperationID: "listPosts",
			Summary: "已发布文章分页列表，可按分类名与标签名筛选", Tags: []string{tagPublic},
			Requests: []any{&PostListQuery{}},
			Response: Envelope[dto.PostPagination]{},
		},
		{
			Method: "GET", Path: "/api/posts/featured", OperationID: "getFeaturedPost",
			Summary: "特色文章，未设置时 data 为 null", Tags: []string{tagPublic},
			Response: Envelope[dto.PostDetail]{},
		},
		{
			Method: "GET", Path: "/api/posts/:slug", OperationID: "getPost",
			Summary: "按 slug 取文章详情", Tags: []string{tagPublic},
			Requests: []any{&SlugPath{}},
			Response: Envelope[dto.PostDetail]{}, Errors: []int{404},
		},
		{
			Method: "GET", Path: "/api/posts/:slug/related", OperationID: "getRelatedPosts",
			Summary: "相关文章列表", Tags: []string{tagPublic},
			Requests: []any{&RelatedQuery{}},
			Response: Envelope[[]dto.PostListItem]{},
		},
		{
			Method: "GET", Path: "/api/posts/:slug/prev-next", OperationID: "getPostPrevNext",
			Summary: "相邻文章，边界处为 null", Tags: []string{tagPublic},
			Requests: []any{&SlugPath{}},
			Response: Envelope[dto.PostNavigation]{},
		},
		{
			Method: "GET", Path: "/api/posts/:slug/comments", OperationID: "listPostComments",
			Summary: "文章下已通过的评论，评论关闭时返回空列表", Tags: []string{tagPublic},
			Requests: []any{&SlugCommentQuery{}},
			Response: Envelope[dto.CommentListResult]{},
		},

		// ---- 公开项目 ----
		{
			Method: "GET", Path: "/api/projects", OperationID: "listProjects",
			Summary: "项目分页列表，按 star 倒序", Tags: []string{tagPublic},
			Requests: []any{&ProjectListQuery{}},
			Response: Envelope[dto.ProjectPagination]{},
		},
		{
			Method: "GET", Path: "/api/projects/featured", OperationID: "getFeaturedProject",
			Summary: "特色项目，未设置时 data 为 null", Tags: []string{tagPublic},
			Response: Envelope[dto.Project]{},
		},
		{
			Method: "GET", Path: "/api/projects/:slug", OperationID: "getProject",
			Summary: "按 slug 取项目详情", Tags: []string{tagPublic},
			Requests: []any{&SlugPath{}},
			Response: Envelope[dto.Project]{}, Errors: []int{404},
		},

		// ---- 其它公开接口 ----
		{
			Method: "GET", Path: "/api/archive", OperationID: "getArchive",
			Summary: "按年月归档", Tags: []string{tagPublic},
			Response: Envelope[[]dto.ArchiveYear]{},
		},
		{
			Method: "GET", Path: "/api/contribution", OperationID: "getContribution",
			Summary: "贡献日历", Tags: []string{tagPublic},
			Response: Envelope[dto.ContributionCalendar]{},
		},
		{
			Method: "POST", Path: "/api/comments", OperationID: "createComment",
			Summary: "提交评论，立即公开（后台可事后退审）", Tags: []string{tagPublic},
			Requests: []any{&dto.CreateCommentRequest{}},
			Response: Envelope[dto.CommentItem]{}, Errors: []int{400, 403},
		},
		{
			Method: "GET", Path: "/api/search", OperationID: "searchPosts",
			Summary: "全文搜索文章", Tags: []string{tagPublic},
			Requests: []any{&SearchQuery{}},
			Response: Envelope[dto.SearchResult]{},
		},
		{
			Method: "GET", Path: "/api/wallpapers", OperationID: "listWallpapers",
			Summary: "公开的壁纸候选列表，供前台壁纸选择器使用", Tags: []string{tagPublic},
			Response: Envelope[[]dto.WallpaperItem]{},
		},

		// ---- 实验室 ----
		{
			Method: "GET", Path: "/api/lab/apps", OperationID: "listLabApps",
			Summary: "实验室应用分页列表，只返回已启用的应用", Tags: []string{tagPublic},
			Requests: []any{&LabAppListQuery{}},
			Response: Envelope[dto.LabAppPagination]{},
		},
		{
			Method: "GET", Path: "/api/lab/comments", OperationID: "listLabComments",
			Summary: "实验室气泡评论列表，按 slug 取最近 50 条并按时序返回", Tags: []string{tagPublic},
			Requests: []any{&LabCommentListQuery{}},
			Response: Envelope[dto.LabCommentListResult]{},
		},
		{
			Method: "POST", Path: "/api/lab/comments", OperationID: "createLabComment",
			Summary: "提交实验室气泡评论，立即公开；应用未启用时返回 404", Tags: []string{tagPublic},
			Requests: []any{&dto.CreateLabCommentRequest{}},
			Response: Envelope[dto.LabCommentItem]{}, Errors: []int{400, 404},
		},

		// ---- 登录（公开） ----
		{
			Method: "POST", Path: "/api/admin/login", OperationID: "adminLogin",
			Summary: "管理员登录，返回 access/refresh token", Tags: []string{tagAuth},
			Requests: []any{&dto.AdminLoginRequest{}},
			Response: Envelope[dto.AdminLoginResponse]{}, Errors: []int{401},
		},
		{
			Method: "POST", Path: "/api/admin/refresh", OperationID: "adminRefresh",
			Summary: "用 refresh token 换新的 access token", Tags: []string{tagAuth},
			Requests: []any{&dto.AdminRefreshRequest{}},
			Response: Envelope[dto.AdminLoginResponse]{}, Errors: []int{401},
		},

		// ---- 会话与个人信息 ----
		{
			Method: "POST", Path: "/api/admin/logout", OperationID: "adminLogout",
			Summary: "登出（无状态，仅返回成功文案）", Tags: []string{tagAuth}, Security: true,
			Response: Ack{},
		},
		{
			Method: "GET", Path: "/api/admin/profile", OperationID: "getAdminProfile",
			Summary: "当前管理员信息", Tags: []string{tagAuth}, Security: true,
			Response: Envelope[dto.AdminProfileResponse]{},
		},
		{
			Method: "PUT", Path: "/api/admin/profile", OperationID: "updateAdminProfile",
			Summary: "修改管理员用户名/邮箱", Tags: []string{tagAuth}, Security: true,
			Requests: []any{&dto.AdminUpdateProfileRequest{}},
			Response: Ack{}, Errors: []int{400},
		},
		{
			Method: "PUT", Path: "/api/admin/password", OperationID: "changeAdminPassword",
			Summary: "修改密码，新密码至少 6 位", Tags: []string{tagAuth}, Security: true,
			Requests: []any{&dto.AdminChangePasswordRequest{}},
			Response: Ack{}, Errors: []int{400},
		},
		{
			Method: "GET", Path: "/api/admin/dashboard", OperationID: "getDashboard",
			Summary: "后台仪表盘统计与待办", Tags: []string{tagOps}, Security: true,
			Response: Envelope[dto.AdminDashboardResponse]{},
		},

		// ---- 后台文章 ----
		{
			Method: "GET", Path: "/api/admin/posts", OperationID: "adminListPosts",
			Summary: "后台文章列表，含草稿", Tags: []string{tagPost}, Security: true,
			Requests: []any{&dto.AdminPostListRequest{}},
			Response: Envelope[dto.AdminPostPagination]{}, Errors: []int{400},
		},
		{
			Method: "POST", Path: "/api/admin/posts", OperationID: "adminCreatePost",
			Summary: "新建文章，status 留空即为草稿", Tags: []string{tagPost}, Security: true,
			Requests: []any{&dto.CreatePostRequest{}},
			Response: Envelope[dto.AdminPostDetail]{}, Errors: []int{400},
		},
		{
			Method: "POST", Path: "/api/admin/posts/batch", OperationID: "adminBatchPosts",
			Summary: "批量改变文章状态或删除，逐条执行不保证原子性", Tags: []string{tagPost}, Security: true,
			Requests: []any{&dto.AdminBatchRequest{}},
			Response: Envelope[dto.AdminBatchResult]{}, Errors: []int{400},
		},
		{
			Method: "GET", Path: "/api/admin/posts/:id", OperationID: "adminGetPost",
			Summary: "按 id 取文章详情（含草稿）", Tags: []string{tagPost}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Envelope[dto.AdminPostDetail]{}, Errors: []int{404},
		},
		{
			Method: "PUT", Path: "/api/admin/posts/:id", OperationID: "adminUpdatePost",
			Summary: "全量覆盖文章字段，未传字段写成零值", Tags: []string{tagPost}, Security: true,
			Requests: []any{&IDPath{}, &dto.UpdatePostRequest{}},
			Response: Envelope[dto.AdminPostDetail]{}, Errors: []int{400, 404},
		},
		{
			Method: "DELETE", Path: "/api/admin/posts/:id", OperationID: "adminDeletePost",
			Summary: "软删除文章，id 不存在也算成功", Tags: []string{tagPost}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/posts/:id/publish", OperationID: "adminPublishPost",
			Summary: "发布文章", Tags: []string{tagPost}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/posts/:id/unpublish", OperationID: "adminUnpublishPost",
			Summary: "下线文章，保留首发时间", Tags: []string{tagPost}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/posts/:id/feature", OperationID: "adminFeaturePost",
			Summary: "设为特色文章", Tags: []string{tagPost}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/posts/:id/unfeature", OperationID: "adminUnfeaturePost",
			Summary: "取消特色文章", Tags: []string{tagPost}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/posts/:id/pin", OperationID: "adminPinPost",
			Summary: "置顶文章", Tags: []string{tagPost}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/posts/:id/unpin", OperationID: "adminUnpinPost",
			Summary: "取消置顶", Tags: []string{tagPost}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},

		// ---- 后台项目 ----
		{
			Method: "GET", Path: "/api/admin/projects", OperationID: "adminListProjects",
			Summary: "后台项目列表", Tags: []string{tagProject}, Security: true,
			Requests: []any{&dto.AdminProjectListRequest{}},
			Response: Envelope[dto.AdminProjectPagination]{}, Errors: []int{400},
		},
		{
			Method: "POST", Path: "/api/admin/projects", OperationID: "adminCreateProject",
			Summary: "新建项目", Tags: []string{tagProject}, Security: true,
			Requests: []any{&dto.CreateProjectRequest{}},
			Response: Envelope[dto.AdminProjectDetail]{}, Errors: []int{400},
		},
		{
			Method: "POST", Path: "/api/admin/projects/batch", OperationID: "adminBatchProjects",
			Summary: "批量设置特色标记或删除项目，逐条执行不保证原子性", Tags: []string{tagProject}, Security: true,
			Requests: []any{&dto.AdminBatchRequest{}},
			Response: Envelope[dto.AdminBatchResult]{}, Errors: []int{400},
		},
		{
			Method: "GET", Path: "/api/admin/projects/:id", OperationID: "adminGetProject",
			Summary: "按 id 取项目详情", Tags: []string{tagProject}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Envelope[dto.AdminProjectDetail]{}, Errors: []int{404},
		},
		{
			Method: "PUT", Path: "/api/admin/projects/:id", OperationID: "adminUpdateProject",
			Summary: "全量覆盖项目字段", Tags: []string{tagProject}, Security: true,
			Requests: []any{&IDPath{}, &dto.UpdateProjectRequest{}},
			Response: Envelope[dto.AdminProjectDetail]{}, Errors: []int{400, 404},
		},
		{
			Method: "DELETE", Path: "/api/admin/projects/:id", OperationID: "adminDeleteProject",
			Summary: "删除项目", Tags: []string{tagProject}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/projects/:id/feature", OperationID: "adminFeatureProject",
			Summary: "设为特色项目", Tags: []string{tagProject}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/projects/:id/unfeature", OperationID: "adminUnfeatureProject",
			Summary: "取消特色项目", Tags: []string{tagProject}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},

		// ---- 后台标签 ----
		{
			Method: "GET", Path: "/api/admin/tags", OperationID: "adminListTags",
			Summary: "后台标签列表", Tags: []string{tagTaxon}, Security: true,
			Requests: []any{&dto.AdminTagListRequest{}},
			Response: Envelope[dto.AdminTagPagination]{}, Errors: []int{400},
		},
		{
			Method: "POST", Path: "/api/admin/tags", OperationID: "adminCreateTag",
			Summary: "新建标签", Tags: []string{tagTaxon}, Security: true,
			Requests: []any{&dto.CreateTagRequest{}},
			Response: Envelope[dto.AdminTagDetail]{}, Errors: []int{400},
		},
		{
			Method: "GET", Path: "/api/admin/tags/:id", OperationID: "adminGetTag",
			Summary: "按 id 取标签详情", Tags: []string{tagTaxon}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Envelope[dto.AdminTagDetail]{}, Errors: []int{404},
		},
		{
			Method: "PUT", Path: "/api/admin/tags/:id", OperationID: "adminUpdateTag",
			Summary: "更新标签", Tags: []string{tagTaxon}, Security: true,
			Requests: []any{&IDPath{}, &dto.UpdateTagRequest{}},
			Response: Envelope[dto.AdminTagDetail]{}, Errors: []int{400, 404},
		},
		{
			Method: "DELETE", Path: "/api/admin/tags/:id", OperationID: "adminDeleteTag",
			Summary: "删除标签，仍被引用时返回 400", Tags: []string{tagTaxon}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{}, Errors: []int{400},
		},

		// ---- 后台分类 ----
		{
			Method: "GET", Path: "/api/admin/categories", OperationID: "adminListCategories",
			Summary: "后台分类列表", Tags: []string{tagTaxon}, Security: true,
			Requests: []any{&dto.AdminCategoryListRequest{}},
			Response: Envelope[dto.AdminCategoryPagination]{}, Errors: []int{400},
		},
		{
			Method: "POST", Path: "/api/admin/categories", OperationID: "adminCreateCategory",
			Summary: "新建分类", Tags: []string{tagTaxon}, Security: true,
			Requests: []any{&dto.CreateCategoryRequest{}},
			Response: Envelope[dto.AdminCategoryDetail]{}, Errors: []int{400},
		},
		{
			Method: "GET", Path: "/api/admin/categories/:id", OperationID: "adminGetCategory",
			Summary: "按 id 取分类详情", Tags: []string{tagTaxon}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Envelope[dto.AdminCategoryDetail]{}, Errors: []int{404},
		},
		{
			Method: "PUT", Path: "/api/admin/categories/:id", OperationID: "adminUpdateCategory",
			Summary: "更新分类", Tags: []string{tagTaxon}, Security: true,
			Requests: []any{&IDPath{}, &dto.UpdateCategoryRequest{}},
			Response: Envelope[dto.AdminCategoryDetail]{}, Errors: []int{400, 404},
		},
		{
			Method: "DELETE", Path: "/api/admin/categories/:id", OperationID: "adminDeleteCategory",
			Summary: "删除分类", Tags: []string{tagTaxon}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},

		// ---- 资源 ----
		{
			Method: "POST", Path: "/api/admin/upload", OperationID: "adminUploadAssets",
			Summary: "上传文件，multipart 字段为 files 或 file，可选 kind 指定用途", Tags: []string{tagAsset}, Security: true,
			Requests: []any{&UploadRequest{}},
			Response: Envelope[[]dto.AdminAssetItem]{}, Errors: []int{400},
		},
		{
			Method: "GET", Path: "/api/admin/assets", OperationID: "adminListAssets",
			Summary: "资源分页列表", Tags: []string{tagAsset}, Security: true,
			Requests: []any{&dto.AdminAssetListRequest{}},
			Response: Envelope[dto.AdminAssetPagination]{}, Errors: []int{400},
		},
		{
			Method: "GET", Path: "/api/admin/assets/:id/refs", OperationID: "adminGetAssetRefs",
			Summary: "反查资源被哪些文章、项目或站点配置引用", Tags: []string{tagAsset}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Envelope[dto.AdminAssetRefs]{}, Errors: []int{404},
		},
		{
			Method: "PUT", Path: "/api/admin/assets/:id", OperationID: "adminUpdateAsset",
			Summary: "修改资源用途（general / wallpaper）", Tags: []string{tagAsset}, Security: true,
			Requests: []any{&IDPath{}, &dto.AdminAssetUpdateRequest{}},
			Response: Envelope[dto.AdminAssetItem]{}, Errors: []int{400, 404},
		},
		{
			Method: "DELETE", Path: "/api/admin/assets/:id", OperationID: "adminDeleteAsset",
			Summary: "删除资源", Tags: []string{tagAsset}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{}, Errors: []int{400},
		},

		// ---- 贡献日历 ----
		{
			Method: "POST", Path: "/api/admin/contribution/refresh", OperationID: "adminRefreshContribution",
			Summary: "强制刷新贡献日历", Tags: []string{tagOps}, Security: true,
			Response: Envelope[dto.ContributionCalendar]{},
		},
		{
			Method: "GET", Path: "/api/admin/contribution", OperationID: "adminGetContributionStatus",
			Summary: "贡献日历缓存状态", Tags: []string{tagOps}, Security: true,
			Response: Envelope[dto.AdminContributionStatus]{},
		},

		// ---- 评论管理 ----
		{
			Method: "GET", Path: "/api/admin/comments", OperationID: "adminListComments",
			Summary: "评论列表，可按审核状态筛选", Tags: []string{tagOps}, Security: true,
			Requests: []any{&dto.AdminCommentListRequest{}},
			Response: Envelope[dto.AdminCommentPagination]{}, Errors: []int{400},
		},
		{
			Method: "POST", Path: "/api/admin/comments/:id/approve", OperationID: "adminApproveComment",
			Summary: "通过评论审核", Tags: []string{tagOps}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/comments/:id/reject", OperationID: "adminRejectComment",
			Summary: "退回评论为待审，使其从公开评论区消失", Tags: []string{tagOps}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/comments/:id/reply", OperationID: "adminReplyComment",
			Summary: "以站长身份回复评论，带站长标识", Tags: []string{tagOps}, Security: true,
			Requests: []any{&IDPath{}, &dto.CreateAdminCommentReplyRequest{}},
			Response: Envelope[dto.CommentItem]{}, Errors: []int{400},
		},
		{
			Method: "DELETE", Path: "/api/admin/comments/:id", OperationID: "adminDeleteComment",
			Summary: "删除评论", Tags: []string{tagOps}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},

		// ---- 实验室 ----
		{
			Method: "GET", Path: "/api/admin/lab/apps", OperationID: "adminListLabApps",
			Summary: "后台实验室应用列表，可按启用状态筛选", Tags: []string{tagOps}, Security: true,
			Requests: []any{&dto.AdminLabAppListRequest{}},
			Response: Envelope[dto.AdminLabAppPagination]{}, Errors: []int{400},
		},
		{
			Method: "PUT", Path: "/api/admin/lab/apps/:id", OperationID: "adminUpdateLabApp",
			Summary: "修改应用名称/描述/入口或启用状态，未传字段保持不变", Tags: []string{tagOps}, Security: true,
			Requests: []any{&IDPath{}, &dto.AdminLabAppUpdateRequest{}},
			Response: Envelope[dto.AdminLabAppItem]{}, Errors: []int{400, 404},
		},
		{
			Method: "GET", Path: "/api/admin/lab/comments", OperationID: "adminListLabComments",
			Summary: "后台实验室气泡评论列表，可按 slug 与关键词筛选", Tags: []string{tagOps}, Security: true,
			Requests: []any{&dto.AdminLabCommentListRequest{}},
			Response: Envelope[dto.AdminLabCommentPagination]{}, Errors: []int{400},
		},
		{
			Method: "DELETE", Path: "/api/admin/lab/comments/:id", OperationID: "adminDeleteLabComment",
			Summary: "删除实验室气泡评论（软删除）", Tags: []string{tagOps}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{},
		},
		{
			Method: "POST", Path: "/api/admin/lab/apps", OperationID: "ownerUploadLabApp",
			Summary: "上传 zip 包安装实验室应用，默认不启用（owner）", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&LabAppUploadRequest{}},
			Response: Envelope[dto.AdminLabAppItem]{}, Errors: []int{400},
		},
		{
			Method: "DELETE", Path: "/api/admin/lab/apps/:id", OperationID: "ownerDeleteLabApp",
			Summary: "删除实验室应用及其磁盘目录（owner）", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{}, Errors: []int{404},
		},

		// ---- owner 专属 ----
		{
			Method: "GET", Path: "/api/admin/users", OperationID: "ownerListAdmins",
			Summary: "管理员账号列表（owner）", Tags: []string{tagOwner}, Security: true,
			Response: Envelope[[]dto.AdminUserItem]{},
		},
		{
			Method: "POST", Path: "/api/admin/users", OperationID: "ownerCreateAdmin",
			Summary: "新建管理员账号，role 留空默认 editor（owner）", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&dto.CreateAdminUserRequest{}},
			Response: Envelope[dto.AdminUserItem]{}, Errors: []int{400},
		},
		{
			Method: "PUT", Path: "/api/admin/users/:id", OperationID: "ownerUpdateAdmin",
			Summary: "更新管理员用户名/邮箱/角色，不能改自己的角色（owner）", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&IDPath{}, &dto.UpdateAdminUserRequest{}},
			Response: Envelope[dto.AdminUserItem]{}, Errors: []int{400, 404},
		},
		{
			Method: "PUT", Path: "/api/admin/users/:id/password", OperationID: "ownerResetAdminPassword",
			Summary: "重置管理员密码并吊销其历史令牌（owner）", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&IDPath{}, &dto.ResetAdminUserPasswordRequest{}},
			Response: Ack{}, Errors: []int{400, 404},
		},
		{
			Method: "DELETE", Path: "/api/admin/users/:id", OperationID: "ownerDeleteAdmin",
			Summary: "软删除管理员账号，不能删除自己（owner）", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&IDPath{}},
			Response: Ack{}, Errors: []int{400},
		},
		{
			Method: "GET", Path: "/api/admin/site", OperationID: "ownerGetSiteConfig",
			Summary: "读取站点配置（owner）", Tags: []string{tagOwner}, Security: true,
			Response: Envelope[dto.AdminSiteConfig]{},
		},
		{
			Method: "PUT", Path: "/api/admin/site", OperationID: "ownerUpdateSiteConfig",
			Summary: "整体覆盖站点配置（owner）", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&dto.AdminSiteConfig{}},
			Response: Ack{}, Errors: []int{400},
		},
		{
			Method: "GET", Path: "/api/admin/navigation", OperationID: "ownerGetNavigation",
			Summary: "读取导航配置（owner）", Tags: []string{tagOwner}, Security: true,
			Response: Envelope[dto.AdminNavigation]{},
		},
		{
			Method: "PUT", Path: "/api/admin/navigation", OperationID: "ownerUpdateNavigation",
			Summary: "覆盖导航配置（owner）", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&dto.AdminNavigation{}},
			Response: Ack{}, Errors: []int{400},
		},
		{
			Method: "GET", Path: "/api/admin/settings", OperationID: "ownerGetSettings",
			Summary: "读取系统开关（owner）", Tags: []string{tagOwner}, Security: true,
			Response: Envelope[dto.AdminSystemSettings]{},
		},
		{
			Method: "PUT", Path: "/api/admin/settings", OperationID: "ownerUpdateSettings",
			Summary: "覆盖系统开关（owner）", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&dto.AdminSystemSettings{}},
			Response: Ack{}, Errors: []int{400},
		},
		{
			Method: "POST", Path: "/api/admin/backup", OperationID: "ownerCreateBackup",
			Summary: "创建数据库备份，备份开关关闭时返回 403", Tags: []string{tagOwner}, Security: true,
			Response: Envelope[dto.BackupItem]{}, Errors: []int{403},
		},
		{
			Method: "GET", Path: "/api/admin/backups", OperationID: "ownerListBackups",
			Summary: "备份文件列表", Tags: []string{tagOwner}, Security: true,
			Response: Envelope[[]dto.BackupItem]{},
		},
		{
			Method: "POST", Path: "/api/admin/backups/:fileName/restore", OperationID: "ownerRestoreBackup",
			Summary: "用备份整体覆盖数据库，恢复前自动生成安全副本（owner）", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&FileNamePath{}},
			Response: Envelope[dto.BackupRestoreResult]{}, Errors: []int{400, 403},
		},
		{
			Method: "DELETE", Path: "/api/admin/backups/:fileName", OperationID: "ownerDeleteBackup",
			Summary: "删除备份文件", Tags: []string{tagOwner}, Security: true,
			Requests: []any{&FileNamePath{}},
			Response: Ack{}, Errors: []int{404},
		},
	}
}

// NonJSONRoutes 是不进 spec 的路由：它们返回 XML、文件或静态资源，
// 没有 JSON 契约可描述。键的口径与 gin 的 RouteInfo 一致（"METHOD path"）。
//
// 保留这份清单是为了让 cmd/server 的漂移测试能区分"故意不写"和"忘了写"。
func NonJSONRoutes() []string {
	return []string{
		"GET /rss.xml",
		"GET /api/assets/:file_key",
		"GET /uploads/*filepath",
		"HEAD /uploads/*filepath",
		"GET /api/admin/backups/:fileName",
		"GET /api/admin/export",
		// 实验室应用产物：按文件直出（html/wasm/图片），没有 JSON 契约。
		"GET /labapp/:slug/*filepath",
		// 实验室实时中继：协议升级成 WebSocket，不是 JSON 请求/响应。
		"GET /api/lab/relay",
	}
}
