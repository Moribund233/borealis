package dto

// AdminSEOSettings 系统设置中的 SEO 配置。
type AdminSEOSettings struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Keywords    string `json:"keywords"`
}

// AdminWallpaperSourceSettings 前台壁纸的外部图源配置。
//
// Source 取值：""/"none" 关闭外部图源；"bing" 拉 Bing 每日一图；"picsum" 用
// Picsum 随机图。Enabled 是总开关，关掉后即使 Source 有值也不拉取。
// Count 是注入壁纸候选列表的数量（1-8）。
type AdminWallpaperSourceSettings struct {
	Enabled bool   `json:"enabled"`
	Source  string `json:"source"`
	Count   int    `json:"count"`
}

// AdminSystemSettings 系统级功能开关与配置。
type AdminSystemSettings struct {
	SEO       AdminSEOSettings              `json:"seo"`
	RSS       bool                          `json:"rss"`
	Comments  bool                          `json:"comments"`
	Backup    bool                          `json:"backup"`
	Wallpaper AdminWallpaperSourceSettings  `json:"wallpaper"`
}
