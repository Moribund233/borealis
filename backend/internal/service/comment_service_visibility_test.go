package service

import (
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommentService_ListByPostSlug_PublishedPost(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	post, err := postRepo.FindBySlug("rsc-truth")
	require.NoError(t, err)

	require.NoError(t, commentRepo.Create(&model.Comment{
		PostID:     post.ID,
		Author:     "reader",
		Content:    "写得很好",
		IsApproved: true,
	}))
	require.NoError(t, commentRepo.Create(&model.Comment{
		PostID:     post.ID,
		Author:     "spammer",
		Content:    "待审核的评论",
		IsApproved: false,
	}))

	svc := NewCommentService(commentRepo, postRepo)
	result, err := svc.ListByPostSlug("rsc-truth")
	require.NoError(t, err)
	require.Len(t, result.List, 1, "只应返回已审核评论")
	assert.Equal(t, "reader", result.List[0].Author)
	assert.Equal(t, int64(1), result.Total)
}

func TestCommentService_Create_IsPublicImmediately(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	post, err := postRepo.FindBySlug("rsc-truth")
	require.NoError(t, err)

	svc := NewCommentService(commentRepo, postRepo)
	item, err := svc.Create(dto.CreateCommentRequest{
		PostID:  post.ID,
		Author:  "new-reader",
		Content: "刚发的评论",
	})
	require.NoError(t, err)

	stored, err := commentRepo.FindByID(item.ID)
	require.NoError(t, err)
	assert.True(t, stored.IsApproved, "先发布后审核：新评论应立即可见")

	result, err := svc.ListByPostSlug("rsc-truth")
	require.NoError(t, err)
	assert.Len(t, result.List, 1)
}

func TestCommentService_ListByPostSlug_DraftPostLooksEmpty(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	draft := createDraftPost(t, postRepo, "draft-with-comments", "带评论的草稿")
	require.NoError(t, commentRepo.Create(&model.Comment{
		PostID:     draft.ID,
		Author:     "reader",
		Content:    "草稿下的已审核评论",
		IsApproved: true,
	}))

	svc := NewCommentService(commentRepo, postRepo)
	result, err := svc.ListByPostSlug("draft-with-comments")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Empty(t, result.List, "草稿下的评论不应被匿名列出")
	assert.Equal(t, int64(0), result.Total)
}

func TestCommentService_ListByPostSlug_NotFound(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	svc := NewCommentService(commentRepo, postRepo)
	result, err := svc.ListByPostSlug("not-exist-at-all")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Empty(t, result.List)
	assert.Equal(t, int64(0), result.Total)
}

func TestCommentService_Create_RejectsDraft(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	draft := createDraftPost(t, postRepo, "draft-no-comment", "不允许评论的草稿")

	svc := NewCommentService(commentRepo, postRepo)
	_, err := svc.Create(dto.CreateCommentRequest{
		PostID:  draft.ID,
		Author:  "reader",
		Content: "试试看",
	})
	require.Error(t, err)
	assert.Equal(t, "post not found", err.Error())
}
