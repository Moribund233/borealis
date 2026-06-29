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

// AdminSitePath 管理员站点配置中的路径信息。
type AdminSitePath struct {
	User string `json:"user"`
	Host string `json:"host"`
	Dir  string `json:"dir"`
}

// AdminSiteConfig 管理员站点配置完整结构。
type AdminSiteConfig struct {
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Version      string            `json:"version"`
	Path         AdminSitePath     `json:"path"`
	Author       AdminSiteAuthor   `json:"author"`
	Stats        AdminSiteStats    `json:"stats"`
	Social       []AdminSiteSocial `json:"social"`
	TechStack    []TechStack       `json:"techStack"`
	BootLines    []string          `json:"bootLines"`
	ProjectStats ProjectStats      `json:"projectStats"`
	GhStats      GhStats           `json:"ghStats"`
	Languages    []Language        `json:"languages"`
	TopRepos     []TopRepo         `json:"topRepos"`
}

// AdminNavItem 管理员导航项。
type AdminNavItem struct {
	Label string `json:"label"`
	Path  string `json:"path"`
	Badge string `json:"badge,omitempty"`
}

// AdminNavigation 管理员导航配置。
type AdminNavigation struct {
	Explorer []AdminNavItem `json:"explorer"`
	Links    []AdminNavItem `json:"links"`
}
