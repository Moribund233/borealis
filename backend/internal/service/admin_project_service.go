package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/pkg/slug"
	"gorm.io/gorm"
)

// AdminProjectService 处理管理员项目管理业务逻辑。
type AdminProjectService struct {
	projectRepo *repository.ProjectRepository
	tagRepo     *repository.TagRepository
	cache       *SiteCache
}

// NewAdminProjectService 绑定依赖并返回 AdminProjectService 实例，自身不发起 IO。
// cache 为可选参数；未传入时使用独立的 SiteCache。
func NewAdminProjectService(projectRepo *repository.ProjectRepository, tagRepo *repository.TagRepository, cache ...*SiteCache) *AdminProjectService {
	c := NewSiteCache()
	if len(cache) > 0 && cache[0] != nil {
		c = cache[0]
	}
	return &AdminProjectService{
		projectRepo: projectRepo,
		tagRepo:     tagRepo,
		cache:       c,
	}
}

func (s *AdminProjectService) invalidatePublicCache() {
	if s.cache != nil {
		s.cache.InvalidatePublic()
	}
}

// List 返回管理员项目列表，支持搜索、语言、特色状态、标签与排序筛选。
//
// Featured 只在取值为字符串 "true"/"false" 时生效，其它值（含空串与拼错）一律
// 表示不筛选；分页参数归一化规则与文章列表一致（>100 或 <=0 重置为 10）。
func (s *AdminProjectService) List(req dto.AdminProjectListRequest) (*dto.AdminProjectPagination, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	var featured *bool
	switch req.Featured {
	case "true":
		v := true
		featured = &v
	case "false":
		v := false
		featured = &v
	}

	projects, total, err := s.projectRepo.FindAllAdmin(repository.ProjectAdminListQuery{
		Search:   req.Search,
		Language: req.Language,
		Featured: featured,
		Tag:      req.Tag,
		Sort:     req.Sort,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminProjectListItem, 0, len(projects))
	for _, p := range projects {
		items = append(items, toAdminProjectListItem(&p))
	}

	return &dto.AdminProjectPagination{
		List:  items,
		Total: total,
		Page:  page,
		Size:  pageSize,
	}, nil
}

// GetByID 按 ID 返回后台视角的项目详情，含标签与外部链接。
//
// 项目不存在时返回 (nil, nil)，handler 据此翻译成 404；真正的查询错误才带 error
// 上抛。详情里的 Links 是从 JSON 文本列解析回来的，解析失败时该字段为空而不报错。
func (s *AdminProjectService) GetByID(id string) (*dto.AdminProjectDetail, error) {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return toAdminProjectDetail(project), nil
}

// Create 新建项目并返回其详情。
//
// slug 留空时按 name 生成并自动追加数字后缀；显式传入时冲突直接报错，不做兜底
// 改写。links 以 JSON 文本存储，序列化失败即整体失败。UpdatedAt 由这里写入，
// 之后每次 Update 也会刷新，公开侧的"最近更新"就是读它。
func (s *AdminProjectService) Create(req dto.CreateProjectRequest) (*dto.AdminProjectDetail, error) {
	tagIDs, err := s.validateTagIDs(req.TagIDs)
	if err != nil {
		return nil, err
	}

	projectSlug := req.Slug
	if projectSlug == "" {
		projectSlug = slug.GenerateWithSuffix(req.Name, func(sl string) bool {
			exists, _ := s.projectRepo.ExistsBySlug(sl)
			return exists
		})
	} else {
		exists, err := s.projectRepo.ExistsBySlug(projectSlug)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("slug already exists: %s", projectSlug)
		}
	}

	linksJSON, err := marshalProjectLinks(req.Links)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	project := &model.Project{
		Slug:         projectSlug,
		Name:         req.Name,
		Description:  req.Description,
		Stars:        req.Stars,
		Language:     req.Language,
		LangColor:    req.LangColor,
		Icon:         req.Icon,
		IconGradient: req.IconGradient,
		Featured:     req.Featured,
		UpdatedAt:    &now,
		Links:        linksJSON,
		CategoryID:   req.CategoryID,
	}

	if err := s.projectRepo.Create(project, tagIDs); err != nil {
		return nil, err
	}
	s.invalidatePublicCache()

	return s.GetByID(project.ID)
}

// Update 全量覆盖项目的可编辑字段，项目不存在时返回 (nil, nil)。
//
// 与文章一致：整体替换而非局部合并，请求里没带的字段会被清空。slug 留空表示
// 不改；tagIDs 为 nil 表示不动现有标签，传空切片才会清空。成功后刷新 UpdatedAt
// 并失效公开缓存。
func (s *AdminProjectService) Update(id string, req dto.UpdateProjectRequest) (*dto.AdminProjectDetail, error) {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	if req.Slug != "" && req.Slug != project.Slug {
		exists, err := s.projectRepo.ExistsBySlug(req.Slug)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("slug already exists: %s", req.Slug)
		}
		project.Slug = req.Slug
	}

	linksJSON, err := marshalProjectLinks(req.Links)
	if err != nil {
		return nil, err
	}

	project.Name = req.Name
	project.Description = req.Description
	project.Stars = req.Stars
	project.Language = req.Language
	project.LangColor = req.LangColor
	project.Icon = req.Icon
	project.IconGradient = req.IconGradient
	project.Featured = req.Featured
	project.Links = linksJSON
	project.CategoryID = req.CategoryID

	now := time.Now()
	project.UpdatedAt = &now

	tagIDs, err := s.validateTagIDs(req.TagIDs)
	if err != nil {
		return nil, err
	}

	if err := s.projectRepo.Update(project, tagIDs); err != nil {
		return nil, err
	}
	s.invalidatePublicCache()

	return s.GetByID(project.ID)
}

// Delete 删除项目（软删除），并物理清掉它在 post_tags 之外的标签关联行。
//
// 物理清关联的原因见 repository：SQLite 的外键约束没有启用，ON DELETE CASCADE
// 不会生效，留着就是孤儿行。标签本身不会被删。id 不存在时返回 nil，调用方无法
// 据此判断是否真的删掉了；成功后失效公开缓存，失败不动缓存。
func (s *AdminProjectService) Delete(id string) error {
	err := s.projectRepo.Delete(id)
	if err == nil {
		s.invalidatePublicCache()
	}
	return err
}

// Feature 设置项目的特色标记，并失效公开缓存。
//
// 与文章不同，项目没有发布状态，因此特色项目立刻对公开接口可见，不会卡在草稿上。
func (s *AdminProjectService) Feature(id string, featured bool) error {
	err := s.projectRepo.UpdateFeatured(id, featured)
	if err == nil {
		s.invalidatePublicCache()
	}
	return err
}

// Batch 对多个项目执行同一个动作，返回逐条结果（POST /api/admin/projects/batch）。
//
// 与文章的批量接口共用 runBatch，逐条走既有单条方法，因此缓存失效等副作用一致。
// 项目没有发布状态，可选动作只有 feature/unfeature/delete 三个。
// 同样先确认存在性，理由见 runBatch 的注释。
func (s *AdminProjectService) Batch(action string, ids []string) (*dto.AdminBatchResult, error) {
	exists := func(id string) (bool, error) {
		_, err := s.projectRepo.FindByID(id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return false, nil
			}
			return false, err
		}
		return true, nil
	}

	return runBatch(action, ids, exists, func(id string) error {
		switch action {
		case dto.BatchActionFeature:
			return s.Feature(id, true)
		case dto.BatchActionUnfeature:
			return s.Feature(id, false)
		case dto.BatchActionDelete:
			return s.Delete(id)
		default:
			return unknownBatchAction(action)
		}
	}), nil
}

func (s *AdminProjectService) validateTagIDs(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	allTags, err := s.tagRepo.FindAll()
	if err != nil {
		return nil, err
	}
	valid := make(map[string]bool)
	for _, t := range allTags {
		valid[t.ID] = true
	}
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		if valid[id] {
			result = append(result, id)
		}
	}
	return result, nil
}

func marshalProjectLinks(links []dto.AdminProjectLink) (string, error) {
	if len(links) == 0 {
		return "", nil
	}
	b, err := json.Marshal(links)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func toAdminProjectListItem(project *model.Project) dto.AdminProjectListItem {
	item := dto.AdminProjectListItem{
		ID:           project.ID,
		Slug:         project.Slug,
		Name:         project.Name,
		Description:  project.Description,
		Stars:        project.Stars,
		Language:     project.Language,
		LangColor:    project.LangColor,
		Icon:         project.Icon,
		IconGradient: project.IconGradient,
		Featured:     project.Featured,
		UpdatedAt:    dto.FormatDate(project.UpdatedAt),
		Tags:         make([]dto.AdminProjectTag, 0, len(project.Tags)),
		Links:        unmarshalProjectLinks(project.Links),
	}
	for _, t := range project.Tags {
		item.Tags = append(item.Tags, dto.AdminProjectTag{ID: t.ID, Label: t.Label})
	}
	return item
}

func toAdminProjectDetail(project *model.Project) *dto.AdminProjectDetail {
	return &dto.AdminProjectDetail{
		AdminProjectListItem: toAdminProjectListItem(project),
		CategoryID:           project.CategoryID,
	}
}

func unmarshalProjectLinks(linksJSON string) []dto.AdminProjectLink {
	if linksJSON == "" {
		return []dto.AdminProjectLink{}
	}
	var links []dto.AdminProjectLink
	_ = json.Unmarshal([]byte(linksJSON), &links)
	return links
}
