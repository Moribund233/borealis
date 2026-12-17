package service

import (
	"errors"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// CommentService 处理公开评论业务逻辑。
type CommentService struct {
	commentRepo *repository.CommentRepository
	postRepo    *repository.PostRepository
}

// NewCommentService 绑定依赖并返回 CommentService 实例，自身不发起 IO。
func NewCommentService(commentRepo *repository.CommentRepository, postRepo *repository.PostRepository) *CommentService {
	return &CommentService{commentRepo: commentRepo, postRepo: postRepo}
}

// ListByPost 返回指定文章下所有已审核评论，不分页。
//
// 未审核评论被过滤掉，因此这里返回的条数通常少于后台看到的条数；
// Total 就是本次返回的条数（等于 len(List)），不是数据库总量。
func (s *CommentService) ListByPost(postID string) (*dto.CommentListResult, error) {
	comments, err := s.commentRepo.FindByPostID(postID)
	if err != nil {
		return nil, err
	}

	items := make([]dto.CommentItem, 0, len(comments))
	for _, c := range comments {
		items = append(items, toCommentItem(&c))
	}

	total := int64(len(items))
	return &dto.CommentListResult{List: items, Total: total}, nil
}

// ListByPostSlug 按 slug 定位文章后返回其已审核评论。
//
// slug 不存在时返回空列表而不是错误或 404，前端无需为"没人评论过"和"文章不存在"
// 写两套分支。只认已发布文章：草稿下的评论同样返回空列表，否则拿到草稿 slug 就能
// 通过评论区反推出草稿的存在与内容走向。
func (s *CommentService) ListByPostSlug(slug string) (*dto.CommentListResult, error) {
	post, err := s.postRepo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &dto.CommentListResult{List: []dto.CommentItem{}, Total: 0}, nil
		}
		return nil, err
	}
	if post.Status != model.PostStatusPublished {
		return &dto.CommentListResult{List: []dto.CommentItem{}, Total: 0}, nil
	}
	return s.ListByPost(post.ID)
}

// Create 创建一条评论并返回其展示结构。
//
// 只允许对已发布文章发表评论：PostID 不存在或对应文章不是已发布状态时都返回
// "post not found"，不区分两者，避免暴露草稿的存在。
//
// 采用先发布、后审核：新评论 IsApproved 恒为 true，提交后立刻出现在公开评论区。
// 管理员在后台按文章查看新评论，发现问题再用 Reject 退回（或 Delete 删除）。
// 这是事后治理而非事前拦截，所以本方法不加验证码、不做频率限制——被滥用的风险
// 由后台退审/删除承担，换取访客的发言即时可见。
func (s *CommentService) Create(req dto.CreateCommentRequest) (*dto.CommentItem, error) {
	post, err := s.postRepo.FindByID(req.PostID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("post not found")
		}
		return nil, err
	}
	if post.Status != model.PostStatusPublished {
		return nil, fmt.Errorf("post not found")
	}

	comment := &model.Comment{
		PostID:     req.PostID,
		Author:     req.Author,
		Email:      req.Email,
		Content:    req.Content,
		IsApproved: true,
	}
	if req.ParentID != "" {
		parent, err := s.commentRepo.FindByID(req.ParentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("parent comment not found")
			}
			return nil, err
		}
		if !parent.IsApproved || parent.PostID != req.PostID {
			return nil, fmt.Errorf("parent comment not found")
		}
		comment.ParentID, comment.ReplyTo = replyTarget(parent)
	}

	if err := s.commentRepo.Create(comment); err != nil {
		return nil, err
	}

	item := toCommentItem(comment)
	return &item, nil
}

func toCommentItem(c *model.Comment) dto.CommentItem {
	return dto.CommentItem{
		ID:          c.ID,
		PostID:      c.PostID,
		Author:      c.Author,
		Content:     c.Content,
		CreatedAt:   c.CreatedAt.Format("2006-01-02 15:04:05"),
		ParentID:    c.ParentID,
		ReplyTo:     c.ReplyTo,
		IsWebmaster: c.IsWebmaster,
	}
}

// replyTarget 把回复目标压平成一层楼中楼：rootID 恒指向顶层评论，
// replyTo 保留真正被回复者的昵称。回复顶层评论时两者都取目标自身。
func replyTarget(target *model.Comment) (rootID, replyTo string) {
	rootID = target.ID
	if target.ParentID != "" {
		rootID = target.ParentID
	}
	return rootID, target.Author
}

// AdminCommentService 处理管理员评论管理业务逻辑。
type AdminCommentService struct {
	commentRepo *repository.CommentRepository
	postRepo    *repository.PostRepository
}

// NewAdminCommentService 绑定依赖并返回 AdminCommentService 实例，自身不发起 IO。
func NewAdminCommentService(commentRepo *repository.CommentRepository, postRepo *repository.PostRepository) *AdminCommentService {
	return &AdminCommentService{commentRepo: commentRepo, postRepo: postRepo}
}

// List 返回管理员评论列表，支持按文章、审核状态、关键词筛选与排序。
//
// Approved 取 "true"/"false" 才生效，空串表示不筛选。每条评论都会单独查一次
// 所属文章标题（N+1），文章已被删除或查不到时 PostTitle 留空而不是报错。
// 分页归一化规则与其它后台列表一致。
func (s *AdminCommentService) List(req dto.AdminCommentListRequest) (*dto.AdminCommentPagination, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	comments, total, err := s.commentRepo.FindAllAdmin(repository.AdminCommentListQuery{
		PostID:   req.PostID,
		Approved: req.Approved,
		Search:   req.Search,
		Sort:     req.Sort,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminCommentItem, 0, len(comments))
	for _, c := range comments {
		postTitle := ""
		if post, err := s.postRepo.FindByID(c.PostID); err == nil {
			postTitle = post.Title
		}
		items = append(items, dto.AdminCommentItem{
			ID:          c.ID,
			PostID:      c.PostID,
			PostTitle:   postTitle,
			Author:      c.Author,
			Email:       c.Email,
			Content:     c.Content,
			IsApproved:  c.IsApproved,
			CreatedAt:   c.CreatedAt.Format("2006-01-02 15:04:05"),
			IsWebmaster: c.IsWebmaster,
		})
	}

	return &dto.AdminCommentPagination{
		List:  items,
		Total: total,
		Page:  page,
		Size:  pageSize,
	}, nil
}

// Approve 把评论标记为已通过审核，之后会出现在公开评论区。
//
// 幂等：已审核的再调一次也返回 nil；id 不存在同样返回 nil，不区分"审核成功"
// 与"记录不存在"。
func (s *AdminCommentService) Approve(id string) error {
	return s.commentRepo.Approve(id)
}

// Reject 把评论退回未通过状态，使其从公开评论区消失。
//
// 这是 Approve 的逆操作，用来处理"审错了"和"不愿意公开但也不想删"两种情况：
// 删掉评论对作者是彻底消失，退审只是不展示，记录与原文都还在后台。
// 与 Approve 一样幂等，id 不存在时返回 nil。
func (s *AdminCommentService) Reject(id string) error {
	return s.commentRepo.Reject(id)
}

// Delete 删除评论（软删除），之后不会再出现在任何列表里。
//
// id 不存在时返回 nil，调用方无法区分是否真的删掉了。
func (s *AdminCommentService) Delete(id string) error {
	return s.commentRepo.Delete(id)
}

// Reply 以站长身份回复一条评论，返回可立即展示的公开评论条目。
//
// 作者取认证用户的用户名，is_webmaster 由服务端固定写入，客户端无法伪造。
// 回复关系与访客回复走同一套压平规则，因此楼中楼永远只有一层。
func (s *AdminCommentService) Reply(commentID, author, content string) (*dto.CommentItem, error) {
	target, err := s.commentRepo.FindByID(commentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("comment not found")
		}
		return nil, err
	}

	rootID, replyTo := replyTarget(target)
	comment := &model.Comment{
		PostID:      target.PostID,
		Author:      author,
		Content:     content,
		IsApproved:  true,
		IsWebmaster: true,
		ParentID:    rootID,
		ReplyTo:     replyTo,
	}
	if err := s.commentRepo.Create(comment); err != nil {
		return nil, err
	}

	item := toCommentItem(comment)
	return &item, nil
}

// CountPending 返回尚未审核的评论总数，用于仪表盘待办提示。
func (s *AdminCommentService) CountPending() (int64, error) {
	return s.commentRepo.CountPending()
}
