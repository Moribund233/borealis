package service

import (
	"fmt"
	"sort"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
)

// ArchiveService 归档业务逻辑。
type ArchiveService struct {
	postRepo *repository.PostRepository
	cache    *SiteCache
}

// NewArchiveService 绑定依赖并返回 ArchiveService 实例，自身不发起 IO。
//
// cache 传 nil 时会自建独立 SiteCache，与后台服务持有的缓存不是同一个实例，
// 后台改动不会失效到它；常规装配应显式传入共享缓存。
func NewArchiveService(postRepo *repository.PostRepository, cache *SiteCache) *ArchiveService {
	if cache == nil {
		cache = NewSiteCache()
	}
	return &ArchiveService{postRepo: postRepo, cache: cache}
}

// GetArchive 返回按年月分组的文章归档数据，优先从缓存读取。
//
// 只统计状态为已发布的文章，且只按 Post.Date 分组——没有 Date 的已发布文章不会
// 出现在任何年份下。缓存没有过期时间，只有后台写操作调用 InvalidatePublic 才会
// 重新查库；空归档也会被缓存成一个有效空值。返回值是缓存内的切片副本，条目本身
// 仍是浅拷贝，不要就地改。
func (s *ArchiveService) GetArchive() ([]dto.ArchiveYear, error) {
	if cached, ok := s.cache.GetArchive(); ok {
		return cached, nil
	}

	posts, err := s.postRepo.FindPublishedForArchive(model.PostStatusPublished)
	if err != nil {
		return nil, err
	}

	result := buildArchive(posts)
	s.cache.SetArchive(result)
	return result, nil
}

// buildArchive 把已发布文章按年份、月份两级分组。
//
// 年按降序、月按降序排列，分组键取自 Post.Date（发布日期而非创建时间），
// Date 为空的文章直接跳过、不出现在归档里。归档条目只带列表页需要的字段，
// 不加载正文。
func buildArchive(posts []model.Post) []dto.ArchiveYear {
	groups := make(map[int]map[string][]dto.ArchiveEntry)
	for _, p := range posts {
		if p.Date == nil {
			continue
		}
		year := p.Date.Year()
		month := p.Date.Month().String()

		if groups[year] == nil {
			groups[year] = make(map[string][]dto.ArchiveEntry)
		}

		groups[year][month] = append(groups[year][month], dto.ArchiveEntry{
			Date:     p.Date.Format("01-02"),
			Title:    p.Title,
			Slug:     p.Slug,
			Tags:     toTagDTOs(p.Tags),
			ReadTime: p.ReadTime,
			DotColor: pickDotColor(p.Tags),
		})
	}

	years := make([]int, 0, len(groups))
	for y := range groups {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))

	result := make([]dto.ArchiveYear, 0, len(years))
	for _, year := range years {
		monthMap := groups[year]
		months := make([]string, 0, len(monthMap))
		for m := range monthMap {
			months = append(months, m)
		}
		sort.Slice(months, func(i, j int) bool {
			return monthIndex(months[i]) > monthIndex(months[j])
		})

		archiveMonths := make([]dto.ArchiveMonth, 0, len(months))
		for _, m := range months {
			archiveMonths = append(archiveMonths, dto.ArchiveMonth{
				Month:   monthLabel(m),
				Entries: monthMap[m],
			})
		}

		result = append(result, dto.ArchiveYear{
			Year:   year,
			Months: archiveMonths,
		})
	}

	return result
}

// pickDotColor 为归档条目挑选小圆点的颜色，只看文章的第一个标签。
//
// 返回值是 hex 色值，取自站点当前设计稿的低饱和色板。此前这里是 "cyan"、
// "purple" 这类旧主题的样式类名，前端要再查一张 tailwind 映射表才能上色；
// 换主题时两边都得改。改版后直接给颜色，前端按原值填 --dot 即可。
//
// 映射表按现有标签的 className 硬编码，未知 className 与无标签的文章统一落到
// 默认的青色；新增语言标签时需要同步这里，否则只会显示默认色。
func pickDotColor(tags []model.Tag) string {
	const (
		teal   = "#2f9d8f"
		blue   = "#3b8fd4"
		violet = "#8d7cf0"
		rose   = "#d4698a"
		gold   = "#c08a2e"
	)

	if len(tags) == 0 {
		return teal
	}
	class := tags[0].ClassName
	switch class {
	case "rust":
		return gold
	case "go", "ts":
		return blue
	case "node":
		return teal
	case "react":
		return violet
	case "py":
		return gold
	case "ai":
		return rose
	case "devops":
		return violet
	default:
		return teal
	}
}

// monthIndex 返回英文月份名在一年中的序号（January 为 0），用于月份排序。
//
// 依赖 time.Month.String() 产出的英文全称，匹配失败时返回 -1——这会让该月
// 排到所有正常月份之后，而不是报错。
func monthIndex(name string) int {
	months := []string{
		"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December",
	}
	for i, m := range months {
		if m == name {
			return i
		}
	}
	return -1
}

// monthLabel 把英文月份名翻成归档页展示用的中文月份。
//
// 分组与排序仍然用英文名做键（见 monthIndex），只有下发前这一层翻译；未知名字
// 原样返回，避免把脏数据吞成空串。改版前的接口直接把 "January" 这类英文名给前端，
// 与新设计稿全中文的文案不一致。
func monthLabel(name string) string {
	idx := monthIndex(name)
	if idx < 0 {
		return name
	}
	return fmt.Sprintf("%d 月", idx+1)
}
