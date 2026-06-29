package dto

// AdminSEOSettings 系统设置中的 SEO 配置。
type AdminSEOSettings struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Keywords    string `json:"keywords"`
}

// AdminSystemSettings 系统级功能开关与配置。
type AdminSystemSettings struct {
	SEO      AdminSEOSettings `json:"seo"`
	RSS      bool             `json:"rss"`
	Comments bool             `json:"comments"`
	Backup   bool             `json:"backup"`
}
