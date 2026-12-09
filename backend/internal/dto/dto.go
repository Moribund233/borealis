package dto

import "time"

// Tag 标签 DTO，与前端类型一致。
type Tag struct {
	Label     string `json:"label"`
	ClassName string `json:"className"`
}

// PostListItem 文章列表项 DTO。
type PostListItem struct {
	ID       string `json:"id"`
	Slug     string `json:"slug"`
	Num      string `json:"num"`
	Title    string `json:"title"`
	Excerpt  string `json:"excerpt"`
	Date     string `json:"date"`
	ReadTime string `json:"readTime"`
	// CoverURL 是文章封面图，前台列表用它渲染卡片右侧的封面位。
	CoverURL  string `json:"coverUrl"`
	Published bool   `json:"published"`
	Views     int64  `json:"views"`
	Tags      []Tag  `json:"tags"`
}

// PostDetail 文章详情 DTO。
type PostDetail struct {
	PostListItem
	Content string `json:"content"`
}

// PostPagination 文章分页响应。
type PostPagination struct {
	List  []PostListItem `json:"list"`
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
}

// PrevNextPost 上一篇/下一篇 DTO。
type PrevNextPost struct {
	Slug  string `json:"slug,omitempty"`
	Title string `json:"title,omitempty"`
}

// PostNavigation 文章详情页导航。
type PostNavigation struct {
	Prev *PrevNextPost `json:"prev"`
	Next *PrevNextPost `json:"next"`
}

// ProjectLink 项目外部链接 DTO。
type ProjectLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Project 项目 DTO。
type Project struct {
	ID           string        `json:"id"`
	Slug         string        `json:"slug"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	Stars        int64         `json:"stars"`
	Language     string        `json:"language"`
	LangColor    string        `json:"langColor"`
	Tags         []Tag         `json:"tags"`
	Icon         string        `json:"icon"`
	IconGradient string        `json:"iconGradient"`
	Featured     bool          `json:"featured"`
	UpdatedAt    string        `json:"updatedAt,omitempty"`
	Links        []ProjectLink `json:"links,omitempty"`
}

// ProjectPagination 项目分页响应。
//
// 与文章分页结构一致；项目此前是全量返回，加这个结构是为了让前端能按页取，
// Total 是筛选后、分页前的总条数。
type ProjectPagination struct {
	List  []Project `json:"list"`
	Total int64     `json:"total"`
	Page  int       `json:"page"`
	Size  int       `json:"size"`
}

// Category 分类 DTO。
type Category struct {
	Label string `json:"label"`
	Color string `json:"color"`
	// Count 是写入时固定下来的展示值（可能被人工调过），不对应真实文章数。
	Count int64 `json:"count"`
	// RealCount 是该分类下已发布文章的真实篇数，每次查询实时统计。
	RealCount int64 `json:"realCount"`
	IsNew     bool  `json:"isNew"`
}

// NavigationState 公开侧导航的**状态**，不是导航项本身。
//
// 导航项（path / 文案 / 图标 / 顺序）全部由前端定义：页面本来就是前端实现的，
// 让后端描述前端路由只会让两边各写一份、长期对不上；而且后端给的 label 无法
// 参与 i18n，也没有图标与顺序的概念。后端在这里只负责存"哪些入口被隐藏了"
// 这类状态，前端拿自己的路由表与之合并后渲染。
//
// Hidden 里放的是前端路由表的稳定标识（见前端 siteRoutes 的 id），未知 id
// 一律忽略，因此后端可以先于前端升级而不至于把侧栏搞坏。
type NavigationState struct {
	// Hidden 是被管理员隐藏的入口 id 列表。
	Hidden []string `json:"hidden"`
}

// SiteInfo 站点信息 DTO。
//
// 这里只放站点自身的展示数据；风格化的装饰字段（终端提示符、开机动画台词等）
// 属于旧主题的产物，已随视觉改版移除，不要再往这里加回来。
type SiteInfo struct {
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	Version      string       `json:"version"`
	Hero         Hero         `json:"hero"`
	Weather      Weather      `json:"weather"`
	DailyQuote   DailyQuote   `json:"dailyQuote"`
	Author       Author       `json:"author"`
	Stats        Stats        `json:"stats"`
	Social       []Social     `json:"social"`
	TechStack    []TechStack  `json:"techStack"`
	ProjectStats ProjectStats `json:"projectStats"`
	GhStats      GhStats      `json:"ghStats"`
	Languages    []Language   `json:"languages"`
	TopRepos     []TopRepo    `json:"topRepos"`
}

// Hero 是首页大标题区文案。字段留空时前端回落到当前界面语言的默认文案，
// 因此后台配置是可选覆盖，不影响中英文切换。
type Hero struct {
	Line1 string `json:"line1"`
	Line2 string `json:"line2"`
	Sub   string `json:"sub"`
}

// Weather 是顶栏天气胶囊的展示数据。
//
// 目前是后台手工维护的静态文案：Temperature 原样展示（"18°" 这类写法合法），
// City 与 Condition 是城市名与天气描述。字段全部留空时前端不渲染天气胶囊，
// 因此"没配过"与"不想显示"是同一个状态，不需要额外的开关。
//
// 后续接入真实气象源时应当只改数据来源，结构保持不变。
type Weather struct {
	Temperature string `json:"temperature"`
	City        string `json:"city"`
	Condition   string `json:"condition"`
}

// DailyQuote 是首页"今日一句"的展示数据。
//
// Text 为空时前端整块不渲染；Author 是出处，可以留空。
type DailyQuote struct {
	Text   string `json:"text"`
	Author string `json:"author"`
}

// Author 作者信息 DTO。
type Author struct {
	Name      string `json:"name"`
	Handle    string `json:"handle"`
	Role      string `json:"role"`
	Bio       string `json:"bio"`
	Location  string `json:"location"`
	Email     string `json:"email"`
	Reading   string `json:"reading"`
	Listening string `json:"listening"`
	Status    string `json:"status"`
	Avatar    string `json:"avatar"`
}

// Stats 站点统计数据 DTO。
type Stats struct {
	Posts    string `json:"posts"`
	Reads    string `json:"reads"`
	Projects string `json:"projects"`
	Stars    string `json:"stars"`
}

// RealStats 是实时统计，全部为库里真实行数，与 Stats 的展示文案语义不同。
//
// 分开两个结构是有意的：前端首页的"42 posts / 128k reads"是精心调过的展示文案，
// 直接换成真实 5 篇会让页面看起来比实际冷清；而运维/图表需要真实数字。混在一个
// 结构里迟早会被误用，所以字段也保持数字类型，由前端决定怎么格式化。
type RealStats struct {
	Posts      int64 `json:"posts"`
	Projects   int64 `json:"projects"`
	Tags       int64 `json:"tags"`
	Categories int64 `json:"categories"`
	// Views 是全部文章 views 之和（含草稿），无文章时为 0。
	Views int64 `json:"views"`
}

// Social 社交链接 DTO。
type Social struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// TechStack 技术栈项 DTO。
type TechStack struct {
	Name  string `json:"name"`
	Level int    `json:"level"`
}

// ProjectStats 项目统计 DTO。
type ProjectStats struct {
	Total        string `json:"total"`
	Stars        string `json:"stars"`
	Forks        string `json:"forks"`
	Contributors string `json:"contributors"`
}

// GhStats GitHub 统计 DTO。
type GhStats struct {
	Repos         int `json:"repos"`
	Stars         int `json:"stars"`
	Forks         int `json:"forks"`
	Contributions int `json:"contributions"`
	OpenIssues    int `json:"openIssues"`
	OpenPRs       int `json:"openPRs"`
}

// Language 语言分布 DTO。
type Language struct {
	Name  string `json:"name"`
	Pct   int    `json:"pct"`
	Color string `json:"color"`
}

// TopRepo 热门仓库 DTO。
type TopRepo struct {
	Name  string `json:"name"`
	Stars string `json:"stars"`
}

// ArchiveEntry 归档条目 DTO。
type ArchiveEntry struct {
	Date     string `json:"date"`
	Title    string `json:"title"`
	Slug     string `json:"slug"`
	Tags     []Tag  `json:"tags"`
	ReadTime string `json:"readTime"`
	// DotColor 是归档条目圆点的 hex 色值（如 "#2f9d8f"），由后端按首个标签的
	// className 映射好；前端直接填进 CSS，不需要再查主题色表。
	DotColor string `json:"dotColor"`
}

// ArchiveMonth 归档月份 DTO。
type ArchiveMonth struct {
	// Month 是给人看的中文月份（"1 月"），不是分组用的键。
	Month   string         `json:"month"`
	Entries []ArchiveEntry `json:"entries"`
}

// ArchiveYear 归档年份 DTO。
type ArchiveYear struct {
	Year   int            `json:"year"`
	Months []ArchiveMonth `json:"months"`
}

// ContributionDay 贡献日历中的单日数据。
type ContributionDay struct {
	Date      string `json:"date"`
	Count     int    `json:"count"`
	Intensity string `json:"intensity"`
}

// ContributionCalendar 贡献日历完整响应。
type ContributionCalendar struct {
	Total         int                 `json:"total"`
	Contributions [][]ContributionDay `json:"contributions"`
	UpdatedAt     string              `json:"updatedAt"`
}

// AdminContributionStatus 管理后台贡献缓存状态。
type AdminContributionStatus struct {
	Username    string `json:"username"`
	Total       int    `json:"total"`
	CachedAt    string `json:"cachedAt"`
	NextRefresh string `json:"nextRefresh"`
	AutoRefresh bool   `json:"autoRefresh"`
}

// PaginationQuery 通用分页查询参数。
type PaginationQuery struct {
	Page     int
	PageSize int
}

// Normalize 把分页参数收敛到合法范围，就地修改接收者。
//
// Page 小于等于 0 时置为 1；PageSize 小于等于 0 或超过 100 时置为 10。
// 注意上限不是钳制而是重置：传 500 会得到 10 而不是 100。
func (p *PaginationQuery) Normalize() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 || p.PageSize > 100 {
		p.PageSize = 10
	}
}

// FormatDate 把可空时间格式化成 YYYY-MM-DD 字符串。
//
// nil 返回空串而非零值日期，前端据此判断"没有日期"。
// 时区沿用 time.Time 自身携带的时区，不做转换。
func FormatDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}
