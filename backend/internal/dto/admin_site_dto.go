package dto

// AdminSiteAuthor 管理员站点配置中的作者信息。
type AdminSiteAuthor struct {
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

// AdminSiteStats 管理员站点配置中的统计数据。
type AdminSiteStats struct {
	Posts    string `json:"posts"`
	Reads    string `json:"reads"`
	Projects string `json:"projects"`
	Stars    string `json:"stars"`
}

// AdminSiteSocial 管理员站点配置中的社交链接。
type AdminSiteSocial struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// AdminSiteConfig 管理员站点配置完整结构。
type AdminSiteConfig struct {
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Version      string            `json:"version"`
	Hero         Hero              `json:"hero"`
	Weather      Weather           `json:"weather"`
	DailyQuote   DailyQuote        `json:"dailyQuote"`
	Author       AdminSiteAuthor   `json:"author"`
	Stats        AdminSiteStats    `json:"stats"`
	Social       []AdminSiteSocial `json:"social"`
	TechStack    []TechStack       `json:"techStack"`
	ProjectStats ProjectStats      `json:"projectStats"`
	GhStats      GhStats           `json:"ghStats"`
	Languages    []Language        `json:"languages"`
	TopRepos     []TopRepo         `json:"topRepos"`
}

// AdminNavigation 管理员可编辑的导航配置。
//
// 与公开侧同构，只描述"哪些入口被隐藏"：导航项本身的 path/文案/图标/顺序由
// 前端路由表定义，后台不再维护条目列表，也就不会出现后端写死一个前端不存在的
// 路由、或 label 与 i18n 打架的情况。
type AdminNavigation struct {
	Hidden []string `json:"hidden"`
}
