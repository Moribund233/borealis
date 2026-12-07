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

// newAdminCommentTestService 建一个带种子数据的评论服务，便于取到真实文章 id。
func newAdminCommentTestService(t *testing.T) (*AdminCommentService, *repository.CommentRepository, *model.Post) {
	t.Helper()

	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	commentRepo := repository.NewCommentRepository(db)
	postRepo := repository.NewPostRepository(db)
	svc := NewAdminCommentService(commentRepo, postRepo)

	posts, _, err := postRepo.FindAllAdmin(repository.AdminListQuery{Page: 1, PageSize: 1})
	require.NoError(t, err)
	require.NotEmpty(t, posts, "种子数据里应当至少有一篇文章")

	return svc, commentRepo, &posts[0]
}

// createTestComment 直接在库里造一条待审评论，绕过公开接口的文章状态校验。
func createTestComment(t *testing.T, repo *repository.CommentRepository, postID string) *model.Comment {
	t.Helper()
	comment := &model.Comment{
		PostID:     postID,
		Author:     "tester",
		Email:      "tester@example.com",
		Content:    "a comment for the admin moderation test",
		IsApproved: false,
	}
	require.NoError(t, repo.Create(comment))
	return comment
}

// Reject 是 Approve 的逆操作：审错了要能退回去。
func TestAdminCommentService_Reject_RevertsApproval(t *testing.T) {
	svc, repo, post := newAdminCommentTestService(t)
	comment := createTestComment(t, repo, post.ID)

	// 先通过，确认标记位被写成 true
	require.NoError(t, svc.Approve(comment.ID))
	stored, err := repo.FindByID(comment.ID)
	require.NoError(t, err)
	assert.True(t, stored.IsApproved, "approve 之后应当是已通过")

	// 退回后不再通过
	require.NoError(t, svc.Reject(comment.ID))
	stored, err = repo.FindByID(comment.ID)
	require.NoError(t, err)
	assert.False(t, stored.IsApproved, "reject 之后应当回到待审")
}

// 退回是幂等的：对本来就待审的评论再退一次不该报错。
func TestAdminCommentService_Reject_IsIdempotent(t *testing.T) {
	svc, repo, post := newAdminCommentTestService(t)
	comment := createTestComment(t, repo, post.ID)

	assert.NoError(t, svc.Reject(comment.ID))
	assert.NoError(t, svc.Reject(comment.ID))
}

// id 不存在时返回 nil，与 Approve 的既有约定保持一致。
func TestAdminCommentService_Reject_UnknownIDIsNotAnError(t *testing.T) {
	svc, _, _ := newAdminCommentTestService(t)
	assert.NoError(t, svc.Reject("00000000-0000-0000-0000-000000000000"))
}

// 退审不能把软删除的评论复活：它已经不在任何列表里，改标记位只会留下脏数据。
func TestAdminCommentService_Reject_DoesNotTouchDeletedComments(t *testing.T) {
	svc, repo, post := newAdminCommentTestService(t)
	comment := createTestComment(t, repo, post.ID)

	require.NoError(t, svc.Approve(comment.ID))
	require.NoError(t, svc.Delete(comment.ID))

	// 删除后记录查不到，reject 只是影响 0 行；关键是不能报错、也不能让它重新出现
	assert.NoError(t, svc.Reject(comment.ID))

	list, err := svc.List(dto.AdminCommentListRequest{Page: 1, PageSize: 100})
	require.NoError(t, err)
	for _, item := range list.List {
		assert.NotEqual(t, comment.ID, item.ID, "已删除的评论不应出现在后台列表里")
	}
}
