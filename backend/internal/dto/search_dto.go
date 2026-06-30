package dto

// SearchItem 搜索结果项 DTO。
type SearchItem struct {
	ID       string `json:"id"`
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Excerpt  string `json:"excerpt"`
	ReadTime string `json:"readTime"`
}

// SearchResult 搜索结果分页响应。
type SearchResult struct {
	List  []SearchItem `json:"list"`
	Total int64        `json:"total"`
	Page  int          `json:"page"`
	Size  int          `json:"size"`
}
