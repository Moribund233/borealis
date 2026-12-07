package service

import (
	"fmt"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
)

// AdminDashboardService 处理管理员仪表盘统计数据聚合。
type AdminDashboardService struct {
	postRepo     *repository.PostRepository
	projectRepo  *repository.ProjectRepository
	tagRepo      *repository.TagRepository
	categoryRepo *repository.CategoryRepository
	commentRepo  *repository.CommentRepository
}

// NewAdminDashboardService 绑定依赖并返回 AdminDashboardService 实例，自身不发起 IO。
func NewAdminDashboardService(
	postRepo *repository.PostRepository,
	projectRepo *repository.ProjectRepository,
	tagRepo *repository.TagRepository,
	categoryRepo *repository.CategoryRepository,
	commentRepo *repository.CommentRepository,
) *AdminDashboardService {
	return &AdminDashboardService{
		postRepo:     postRepo,
		projectRepo:  projectRepo,
		tagRepo:      tagRepo,
		categoryRepo: categoryRepo,
		commentRepo:  commentRepo,
	}
}

// GetDashboard 串行查询并汇总仪表盘所需的全部统计。
//
// 十几次独立 COUNT 是逐条发的，没有事务也没有批量，数据量大或并发高时会成为
// 慢接口；任一查询失败即整体返回错误，不做部分降级。RecentPosts / RecentProjects
// 恒为非 nil 切片（空即 []），前端无需判空；待办里的"无封面草稿"只统计草稿状态。
func (s *AdminDashboardService) GetDashboard() (*dto.AdminDashboardResponse, error) {
	resp := &dto.AdminDashboardResponse{
		RecentPosts:    []dto.AdminDashboardRecentPost{},
		RecentProjects: []dto.AdminDashboardRecentProject{},
	}

	// 顶部统计卡片
	totalPosts, err := s.postRepo.Count()
	if err != nil {
		return nil, fmt.Errorf("failed to count posts: %w", err)
	}
	publishedPosts, err := s.postRepo.CountByStatus(model.PostStatusPublished)
	if err != nil {
		return nil, fmt.Errorf("failed to count published posts: %w", err)
	}
	draftPosts, err := s.postRepo.CountByStatus(model.PostStatusDraft)
	if err != nil {
		return nil, fmt.Errorf("failed to count draft posts: %w", err)
	}
	featuredPosts, err := s.postRepo.CountFeatured()
	if err != nil {
		return nil, fmt.Errorf("failed to count featured posts: %w", err)
	}
	totalProjects, err := s.projectRepo.Count()
	if err != nil {
		return nil, fmt.Errorf("failed to count projects: %w", err)
	}
	featuredProjects, err := s.projectRepo.CountFeatured()
	if err != nil {
		return nil, fmt.Errorf("failed to count featured projects: %w", err)
	}
	totalTags, err := s.tagRepo.Count()
	if err != nil {
		return nil, fmt.Errorf("failed to count tags: %w", err)
	}
	totalCategories, err := s.categoryRepo.Count()
	if err != nil {
		return nil, fmt.Errorf("failed to count categories: %w", err)
	}
	totalViews, err := s.postRepo.SumViews()
	if err != nil {
		return nil, fmt.Errorf("failed to sum views: %w", err)
	}

	resp.Stats = dto.AdminDashboardStats{
		TotalPosts:       totalPosts,
		PublishedPosts:   publishedPosts,
		DraftPosts:       draftPosts,
		FeaturedPosts:    featuredPosts,
		TotalProjects:    totalProjects,
		FeaturedProjects: featuredProjects,
		TotalTags:        totalTags,
		TotalCategories:  totalCategories,
		TotalViews:       totalViews,
	}

	// 最近发布文章
	recentPosts, err := s.postRepo.FindRecentPublished(5)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch recent posts: %w", err)
	}
	resp.RecentPosts = s.convertRecentPosts(recentPosts)

	// 最近更新项目
	recentProjects, err := s.projectRepo.FindRecentUpdated(5)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch recent projects: %w", err)
	}
	resp.RecentProjects = s.convertRecentProjects(recentProjects)

	// 待办提醒
	draftsWithoutCover, err := s.postRepo.CountDraftsWithoutCover()
	if err != nil {
		return nil, fmt.Errorf("failed to count drafts without cover: %w", err)
	}
	pendingComments, err := s.commentRepo.CountPending()
	if err != nil {
		return nil, fmt.Errorf("failed to count pending comments: %w", err)
	}
	resp.Todo = dto.AdminDashboardTodo{
		DraftsWithoutCover: draftsWithoutCover,
		PendingComments:    pendingComments,
	}

	return resp, nil
}

func (s *AdminDashboardService) convertRecentPosts(posts []model.Post) []dto.AdminDashboardRecentPost {
	result := make([]dto.AdminDashboardRecentPost, 0, len(posts))
	for _, p := range posts {
		result = append(result, dto.AdminDashboardRecentPost{
			ID:     p.ID,
			Slug:   p.Slug,
			Title:  p.Title,
			Date:   formatDate(p.Date),
			Status: string(p.Status),
		})
	}
	return result
}

func (s *AdminDashboardService) convertRecentProjects(projects []model.Project) []dto.AdminDashboardRecentProject {
	result := make([]dto.AdminDashboardRecentProject, 0, len(projects))
	for _, p := range projects {
		result = append(result, dto.AdminDashboardRecentProject{
			ID:      p.ID,
			Slug:    p.Slug,
			Name:    p.Name,
			Updated: formatDate(p.UpdatedAt),
		})
	}
	return result
}

func formatDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}
