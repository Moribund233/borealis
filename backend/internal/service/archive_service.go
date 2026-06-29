package service

import (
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

// NewArchiveService 创建 ArchiveService 实例。
func NewArchiveService(postRepo *repository.PostRepository, cache *SiteCache) *ArchiveService {
	if cache == nil {
		cache = NewSiteCache()
	}
	return &ArchiveService{postRepo: postRepo, cache: cache}
}

// GetArchive 返回按年月分组的文章归档数据，优先从缓存读取。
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
				Month:   m,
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

func pickDotColor(tags []model.Tag) string {
	if len(tags) == 0 {
		return "cyan"
	}
	class := tags[0].ClassName
	switch class {
	case "rust":
		return "orange"
	case "go", "ts":
		return "cyan"
	case "node":
		return "green"
	case "react":
		return "purple"
	case "py":
		return "yellow"
	case "ai":
		return "pink"
	case "devops":
		return "orange"
	default:
		return "cyan"
	}
}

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
