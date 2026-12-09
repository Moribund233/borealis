package service

import (
	"encoding/json"
	"errors"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
)

// SiteService 站点信息与配置业务逻辑。
type SiteService struct {
	cfgRepo      *repository.SiteConfigRepository
	tagRepo      *repository.TagRepository
	categoryRepo *repository.CategoryRepository
	cache        *SiteCache

	// 实时统计的数据源，由 SetStatsSources 注入。没有注入时 GetRealStats 报错，
	// 而不是悄悄返回全零——全零看起来像"站点确实没有内容"，会掩盖装配漏配。
	postRepo    *repository.PostRepository
	projectRepo *repository.ProjectRepository
}

// NewSiteService 绑定依赖并返回 SiteService 实例，自身不发起 IO。
//
// cache 传 nil 时会自建独立 SiteCache，与后台服务持有的缓存不是同一个实例，
// 后台改动不会失效到它；常规装配应显式传入共享缓存。
func NewSiteService(cfgRepo *repository.SiteConfigRepository, tagRepo *repository.TagRepository, categoryRepo *repository.CategoryRepository, cache *SiteCache) *SiteService {
	if cache == nil {
		cache = NewSiteCache()
	}
	return &SiteService{
		cfgRepo:      cfgRepo,
		tagRepo:      tagRepo,
		categoryRepo: categoryRepo,
		cache:        cache,
	}
}

// SetStatsSources 注入实时统计所需的仓库，用于 GetRealStats 与分类真实计数。
//
// 单独用一个 setter 而不是塞进构造函数：站点信息（GetSiteInfo）本身不依赖文章
// 与项目仓库，把这两个依赖加成构造参数会强制所有调用方（含只读配置的测试）都
// 去准备它们。没注入时相关方法会明确报错。
func (s *SiteService) SetStatsSources(postRepo *repository.PostRepository, projectRepo *repository.ProjectRepository) {
	s.postRepo = postRepo
	s.projectRepo = projectRepo
}

// GetSiteInfo 组装站点公开信息，优先命中缓存。
//
// 数据全部来自 site_config 表的 key/value 行；缺失的 key 保持空字符串，JSON 类
// 字段（tech_stack、languages、top_repos 等）解析失败时各自回落到内置默认值，
// 因此本方法在配置残缺时也能返回可渲染的结构而不是报错。
// 社交链接缺失时按作者邮箱生成默认项。结果会写入缓存，直到后台更新配置才失效。
//
// 唯一会返回 error 的环节是读 site_config 失败；其余所有字段缺失或格式错误都
// 静默降级。返回的是缓存里的指针，调用方不要就地修改（它是全进程共享的同一份）。
func (s *SiteService) GetSiteInfo() (*dto.SiteInfo, error) {
	if info, ok := s.cache.GetSiteInfo(); ok {
		return info, nil
	}

	configs, err := s.cfgRepo.FindAll()
	if err != nil {
		return nil, err
	}

	m := make(map[string]string, len(configs))
	for _, c := range configs {
		m[c.Key] = c.Value
	}

	social := defaultSocialLinks(m["author_email"])
	if m["social"] != "" {
		var parsed []dto.Social
		if err := json.Unmarshal([]byte(m["social"]), &parsed); err == nil {
			social = parsed
		}
	}

	info := &dto.SiteInfo{
		Title:       m["title"],
		Description: m["description"],
		Version:     m["version"],
		Hero: dto.Hero{
			Line1: m["hero_line1"],
			Line2: m["hero_line2"],
			Sub:   m["hero_sub"],
		},
		Weather:     parseWeather(m["weather"]),
		DailyQuote:  parseDailyQuote(m["daily_quote"]),
		Author: dto.Author{
			Name:      m["author_name"],
			Handle:    m["author_handle"],
			Role:      m["author_role"],
			Bio:       m["author_bio"],
			Location:  m["author_location"],
			Email:     m["author_email"],
			Reading:   m["author_reading"],
			Listening: m["author_listening"],
			Status:    m["author_status"],
			Avatar:    m["author_avatar"],
		},
		Stats: dto.Stats{
			Posts:    m["stats_posts"],
			Reads:    m["stats_reads"],
			Projects: m["stats_projects"],
			Stars:    m["stats_stars"],
		},
		Social:       social,
		TechStack:    parseJSONSlice(m["tech_stack"], defaultTechStack()),
		ProjectStats: parseProjectStats(m["project_stats"]),
		GhStats:      parseGhStats(m["gh_stats"]),
		Languages:    parseJSONSlice(m["languages"], defaultLanguages()),
		TopRepos:     parseJSONSlice(m["top_repos"], defaultTopRepos()),
	}
	s.cache.SetSiteInfo(info)
	return info, nil
}

// GetRealStats 返回实时统计：文章数、项目数、标签数、分类数、总阅读量。
//
// 与 GetStats 的分工是刻意的：GetStats 返回 site_config 里的展示值（"42"、"2.4k"
// 这种给人看的文案），这个返回库里真实的行数。两者混用会让前台数字对不上，
// 因此格式也不同——这里全是 int64，前端要自己决定怎么格式化。
//
// 文章数只统计已发布：草稿数属于后台信息，不该通过公开接口泄漏出去。
func (s *SiteService) GetRealStats() (*dto.RealStats, error) {
	if s.postRepo == nil || s.projectRepo == nil {
		return nil, errors.New("stats sources are not configured")
	}

	posts, err := s.postRepo.CountByStatus(model.PostStatusPublished)
	if err != nil {
		return nil, err
	}
	projects, err := s.projectRepo.Count()
	if err != nil {
		return nil, err
	}
	tags, err := s.tagRepo.Count()
	if err != nil {
		return nil, err
	}
	categories, err := s.categoryRepo.Count()
	if err != nil {
		return nil, err
	}
	views, err := s.postRepo.SumViews()
	if err != nil {
		return nil, err
	}

	return &dto.RealStats{
		Posts:      posts,
		Projects:   projects,
		Tags:       tags,
		Categories: categories,
		Views:      views,
	}, nil
}

// GetStats 返回站点统计信息（文章数、阅读数、项目数、stars 等）。
//
// 它只是 GetSiteInfo 结果里的 Stats 子结构，走同一条缓存；因此这些数字**不是**
// 实时 COUNT，而是 site_config 里存的配置值，后台改文章不会自动跟着变。需要
// 真实计数请用 GetRealStats。
func (s *SiteService) GetStats() (*dto.Stats, error) {
	info, err := s.GetSiteInfo()
	if err != nil {
		return nil, err
	}
	return &info.Stats, nil
}

// ListTags 返回所有标签，顺序由 repository 决定（按 label 升序）。
//
// 输出是精简结构，只保留 label 与 className，标签 ID 不出现在公开接口里。
// 结果为空时返回空切片而非 nil，不经过缓存，每次调用都查库。
func (s *SiteService) ListTags() ([]dto.Tag, error) {
	tags, err := s.tagRepo.FindAll()
	if err != nil {
		return nil, err
	}
	return toTagDTOs(tags), nil
}

// ListCategories 返回所有分类，字段逐项从 model 拷贝到 DTO。
//
// Count 与 IsNew 是写入时就固定下来的展示用标记，不会根据文章实时统计出来；
// RealCount 才是该分类下已发布文章的真实篇数（需要文章仓库，未注入时保持 0）。
// 结果为空同样是空切片，不缓存。
func (s *SiteService) ListCategories() ([]dto.Category, error) {
	categories, err := s.categoryRepo.FindAll()
	if err != nil {
		return nil, err
	}

	// 一次查出所有分类下已发布文章数，避免按分类逐个 COUNT。
	realCounts := map[string]int64{}
	if s.postRepo != nil {
		counts, err := s.postRepo.CountPublishedByCategory()
		if err != nil {
			return nil, err
		}
		realCounts = counts
	}

	items := make([]dto.Category, 0, len(categories))
	for _, c := range categories {
		items = append(items, dto.Category{
			Label:     c.Label,
			Color:     c.Color,
			Count:     c.Count,
			RealCount: realCounts[c.ID],
			IsNew:     c.IsNew,
		})
	}
	return items, nil
}

// GetNavigation 返回公开侧导航的**状态**（哪些入口被隐藏），优先命中缓存。
//
// 这个方法不返回 error 也不返回导航项：入口列表由前端路由表定义，后端读配置
// 失败、字段缺失或 JSON 损坏时，一律回落到"什么都没隐藏"，前端仍能渲染出完整
// 菜单。这样后端坏掉最多是隐藏设置失效，而不是整条侧栏消失。
func (s *SiteService) GetNavigation() dto.NavigationState {
	if nav, ok := s.cache.GetNavigation(); ok {
		return nav
	}

	state := dto.NavigationState{Hidden: []string{}}

	configs, err := s.cfgRepo.FindAll()
	if err != nil {
		// 读库失败：不缓存，下次请求再试。
		return state
	}

	m := make(map[string]string, len(configs))
	for _, c := range configs {
		m[c.Key] = c.Value
	}

	if m["navigation"] != "" {
		var parsed dto.NavigationState
		// 解析失败同样静默降级为"没有隐藏项"：旧版本存的是导航项数组，
		// 结构已经不兼容，让升级后的站点直接回到全部可见，比报错更安全。
		if err := json.Unmarshal([]byte(m["navigation"]), &parsed); err == nil && parsed.Hidden != nil {
			state.Hidden = parsed.Hidden
		}
	}

	s.cache.SetNavigation(&state)
	return state
}

// defaultSocialLinks 按作者邮箱生成默认社交链接。
//
// 只在 site_config 里完全没有 social 这个 key 时使用；key 存在但内容坏了，调用方
// 拿到的是空列表而不是这份默认值。Mail 项的 URL 是 "mailto:" 拼上 email，email
// 为空时会得到裸的 "mailto:"。
func defaultSocialLinks(email string) []dto.Social {
	return []dto.Social{
		{Label: "GitHub", URL: "https://github.com"},
		{Label: "Twitter", URL: "https://twitter.com"},
		{Label: "RSS", URL: "/rss.xml"},
		{Label: "Mail", URL: "mailto:" + email},
	}
}
