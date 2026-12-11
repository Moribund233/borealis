package service

import (
	"errors"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// labCommentLimit 是气泡层一次拉取的上限：气泡只是即时互动，不做历史归档。
const labCommentLimit = 50

// ErrLabCommentAppNotFound 表示目标应用不存在或未启用。
//
// 两种情况对匿名访问者不作区分，避免靠气泡评论反推出未上线的应用。
var ErrLabCommentAppNotFound = errors.New("lab app not found")

// LabCommentService 处理实验室气泡评论的公开业务逻辑。
type LabCommentService struct {
	commentRepo *repository.LabCommentRepository
	labRepo     *repository.LabAppRepository
}

// NewLabCommentService 绑定依赖并返回实例，自身不发 SQL。
func NewLabCommentService(commentRepo *repository.LabCommentRepository, labRepo *repository.LabAppRepository) *LabCommentService {
	return &LabCommentService{commentRepo: commentRepo, labRepo: labRepo}
}

// List 返回某应用最近的气泡评论，按时间正序（气泡从上往下长）。
//
// 未启用或不存在的 slug 返回空列表而不是错误，和公开应用列表的口径一致。
func (s *LabCommentService) List(slug string) (*dto.LabCommentListResult, error) {
	ok, err := s.appEnabled(slug)
	if err != nil || !ok {
		return &dto.LabCommentListResult{List: []dto.LabCommentItem{}}, err
	}

	comments, err := s.commentRepo.FindRecentBySlug(slug, labCommentLimit)
	if err != nil {
		return nil, err
	}
	items := make([]dto.LabCommentItem, 0, len(comments))
	for i := len(comments) - 1; i >= 0; i-- {
		items = append(items, toLabCommentItem(&comments[i]))
	}
	return &dto.LabCommentListResult{List: items, Total: int64(len(items))}, nil
}

// Create 提交一条气泡评论，提交后立即可见（无审核阶段）。
//
// 只接受已启用的应用 slug；草稿态/未上线的应用不接受留言。
func (s *LabCommentService) Create(req dto.CreateLabCommentRequest) (*dto.LabCommentItem, error) {
	ok, err := s.appEnabled(req.Slug)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrLabCommentAppNotFound
	}

	comment := &model.LabComment{
		Slug:    req.Slug,
		Author:  req.Author,
		Content: req.Content,
	}
	if err := s.commentRepo.Create(comment); err != nil {
		return nil, err
	}
	item := toLabCommentItem(comment)
	return &item, nil
}

// AdminList 返回后台气泡评论分页列表；slug 与 search 都是可选筛选。
func (s *LabCommentService) AdminList(req dto.AdminLabCommentListRequest) (*dto.AdminLabCommentPagination, error) {
	page, pageSize := req.Page, req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	comments, total, err := s.commentRepo.FindAllAdmin(repository.AdminLabCommentListQuery{
		Slug: req.Slug, Search: req.Search, Page: page, PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]dto.AdminLabCommentItem, 0, len(comments))
	for _, c := range comments {
		item := toLabCommentItem(&c)
		items = append(items, dto.AdminLabCommentItem{
			ID:        item.ID,
			Slug:      item.Slug,
			Author:    item.Author,
			Content:   item.Content,
			CreatedAt: c.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	return &dto.AdminLabCommentPagination{List: items, Total: total, Page: page, Size: pageSize}, nil
}

// Delete 软删除一条气泡评论，供后台处置垃圾留言。
func (s *LabCommentService) Delete(id string) error {
	return s.commentRepo.Delete(id)
}

func (s *LabCommentService) appEnabled(slug string) (bool, error) {
	if slug == "" {
		return false, nil
	}
	app, err := s.labRepo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return app.Enabled, nil
}

func toLabCommentItem(c *model.LabComment) dto.LabCommentItem {
	created := c.CreatedAt
	if created.IsZero() {
		created = time.Now()
	}
	return dto.LabCommentItem{
		ID:        c.ID,
		Slug:      c.Slug,
		Author:    c.Author,
		Content:   c.Content,
		CreatedAt: created.Format("15:04"),
	}
}
