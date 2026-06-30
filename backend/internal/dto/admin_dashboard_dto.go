package dto

// AdminDashboardStats 仪表盘顶部统计卡片数据。
type AdminDashboardStats struct {
	TotalPosts       int64 `json:"total_posts"`
	PublishedPosts   int64 `json:"published_posts"`
	DraftPosts       int64 `json:"draft_posts"`
	FeaturedPosts    int64 `json:"featured_posts"`
	TotalProjects    int64 `json:"total_projects"`
	FeaturedProjects int64 `json:"featured_projects"`
	TotalTags        int64 `json:"total_tags"`
	TotalCategories  int64 `json:"total_categories"`
	TotalViews       int64 `json:"total_views"`
}

// AdminDashboardRecentPost 最近发布文章摘要。
type AdminDashboardRecentPost struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	Title  string `json:"title"`
	Date   string `json:"date"`
	Status string `json:"status"`
}

// AdminDashboardRecentProject 最近更新项目摘要。
type AdminDashboardRecentProject struct {
	ID      string `json:"id"`
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	Updated string `json:"updated"`
}

// AdminDashboardTodo 仪表盘待办提醒项。
type AdminDashboardTodo struct {
	DraftsWithoutCover int64 `json:"drafts_without_cover"`
	PendingComments    int64 `json:"pending_comments"`
}

// AdminDashboardResponse 仪表盘完整响应。
type AdminDashboardResponse struct {
	Stats          AdminDashboardStats           `json:"stats"`
	RecentPosts    []AdminDashboardRecentPost    `json:"recent_posts"`
	RecentProjects []AdminDashboardRecentProject `json:"recent_projects"`
	Todo           AdminDashboardTodo            `json:"todo"`
}
