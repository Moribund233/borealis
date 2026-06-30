package dto

import "time"

// Tag 标签 DTO，与前端类型一致。
type Tag struct {
	Label     string `json:"label"`
	ClassName string `json:"className"`
}

// PostListItem 文章列表项 DTO。
type PostListItem struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Num       string `json:"num"`
	Title     string `json:"title"`
	Excerpt   string `json:"excerpt"`
	Date      string `json:"date"`
	ReadTime  string `json:"readTime"`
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

// Category 分类 DTO。
type Category struct {
	Label string `json:"label"`
	Color string `json:"color"`
	Count int64  `json:"count"`
	IsNew bool   `json:"isNew"`
}

// NavItem 导航项 DTO。
type NavItem struct {
	Label string `json:"label"`
	Path  string `json:"path"`
	Badge string `json:"badge,omitempty"`
}

// SiteInfo 站点信息 DTO。
type SiteInfo struct {
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Version     string        `json:"version"`
	Path        SitePath      `json:"path"`
	Author      Author        `json:"author"`
	Stats       Stats         `json:"stats"`
	Social      []Social      `json:"social"`
	TechStack   []TechStack   `json:"techStack"`
	BootLines   []string      `json:"bootLines"`
	ProjectStats ProjectStats `json:"projectStats"`
	GhStats     GhStats       `json:"ghStats"`
	Languages   []Language    `json:"languages"`
	TopRepos    []TopRepo     `json:"topRepos"`
}

// SitePath 站点路径信息 DTO。
type SitePath struct {
	User string `json:"user"`
	Host string `json:"host"`
	Dir  string `json:"dir"`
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
	DotColor string `json:"dotColor"`
}

// ArchiveMonth 归档月份 DTO。
type ArchiveMonth struct {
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

// Normalize 确保分页参数合法。
func (p *PaginationQuery) Normalize() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 || p.PageSize > 100 {
		p.PageSize = 10
	}
}

// FormatDate 将 time.Time 格式化为前端日期字符串。
func FormatDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}
