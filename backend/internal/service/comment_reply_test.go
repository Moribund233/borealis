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

// newReplyTestService 准备两套评论服务和两篇已发布文章，供回复关系测试使用。
func newReplyTestService(t *testing.T) (*CommentService, *AdminCommentService, *repository.CommentRepository, *model.Post, *model.Post) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	var post, other model.Post
	require.NoError(t, db.Where("slug = ?", "distributed-scheduler").First(&post).Error)
	require.NoError(t, db.Where("slug = ?", "rsc-truth").First(&other).Error)

	return NewCommentService(commentRepo, postRepo),
		NewAdminCommentService(commentRepo, postRepo),
		commentRepo, &post, &other
}

func mustCreateComment(t *testing.T, svc *CommentService, postID, author string, parentID ...string) *dto.CommentItem {
	t.Helper()
	req := dto.CreateCommentRequest{PostID: postID, Author: author, Content: author + " says hi"}
	if len(parentID) > 0 {
		req.ParentID = parentID[0]
	}
	item, err := svc.Create(req)
	require.NoError(t, err)
	return item
}

// 用户回复顶层评论：parentId 指向被回复者，replyTo 记录被回复者昵称，
// 且不能带上站长标识——普通访客只能靠后台回复入口获得该标识。
func TestCommentService_Create_ReplyMarksParentAndReplyTo(t *testing.T) {
	svc, _, _, post, _ := newReplyTestService(t)

	root := mustCreateComment(t, svc, post.ID, "alice")
	reply := mustCreateComment(t, svc, post.ID, "bob", root.ID)

	assert.Empty(t, root.ParentID)
	assert.Empty(t, root.ReplyTo)
	assert.False(t, root.IsWebmaster)

	assert.Equal(t, root.ID, reply.ParentID)
	assert.Equal(t, "alice", reply.ReplyTo)
	assert.False(t, reply.IsWebmaster)
}

// 楼中楼只有一层：回复某条回复时，parentId 上提到根节点，避免无限嵌套；
// replyTo 仍指向真正被回复的那条，前端才能显示「回复 @某人」。
func TestCommentService_Create_ReplyToReplyFlattensToRoot(t *testing.T) {
	svc, _, _, post, _ := newReplyTestService(t)

	root := mustCreateComment(t, svc, post.ID, "alice")
	reply := mustCreateComment(t, svc, post.ID, "bob", root.ID)
	nested := mustCreateComment(t, svc, post.ID, "carol", reply.ID)

	assert.Equal(t, root.ID, nested.ParentID)
	assert.Equal(t, "bob", nested.ReplyTo)
}

// 回复必须落在同一篇文章：跨文章引用的 parentId 会被拒绝，
// 否则一篇评论区里会冒出另一篇文章的对话上下文。
func TestCommentService_Create_RejectsCrossPostParent(t *testing.T) {
	svc, _, _, post, other := newReplyTestService(t)

	root := mustCreateComment(t, svc, post.ID, "alice")
	_, err := svc.Create(dto.CreateCommentRequest{
		PostID: other.ID, Author: "bob", Content: "hi", ParentID: root.ID,
	})
	assert.Error(t, err)
}

func TestCommentService_Create_RejectsUnknownParent(t *testing.T) {
	svc, _, _, post, _ := newReplyTestService(t)

	_, err := svc.Create(dto.CreateCommentRequest{
		PostID: post.ID, Author: "bob", Content: "hi", ParentID: "does-not-exist",
	})
	assert.Error(t, err)
}

// 退审的评论不该还能被回复——公开列表里看不到它，回复它会产生也无法展示的楼中楼。
func TestCommentService_Create_RejectsUnapprovedParent(t *testing.T) {
	svc, _, repo, post, _ := newReplyTestService(t)

	root := mustCreateComment(t, svc, post.ID, "alice")
	require.NoError(t, repo.Reject(root.ID))

	_, err := svc.Create(dto.CreateCommentRequest{
		PostID: post.ID, Author: "bob", Content: "hi", ParentID: root.ID,
	})
	assert.Error(t, err)
}

// 站长回复走后台入口，带上不可伪造的标识，并对回复目标做与访客回复相同的扁平化。
func TestAdminCommentService_Reply_MarksWebmasterAndFlattens(t *testing.T) {
	svc, admin, _, post, _ := newReplyTestService(t)

	root := mustCreateComment(t, svc, post.ID, "alice")
	reply := mustCreateComment(t, svc, post.ID, "bob", root.ID)

	item, err := admin.Reply(reply.ID, "site-owner", "official answer")
	require.NoError(t, err)

	assert.Equal(t, root.ID, item.ParentID)
	assert.Equal(t, "bob", item.ReplyTo)
	assert.Equal(t, "site-owner", item.Author)
	assert.Equal(t, "official answer", item.Content)
	assert.True(t, item.IsWebmaster)

	list, err := svc.ListByPost(post.ID)
	require.NoError(t, err)
	require.Len(t, list.List, 3)
	assert.True(t, list.List[2].IsWebmaster)
}

func TestAdminCommentService_Reply_RejectsUnknownTarget(t *testing.T) {
	_, admin, _, _, _ := newReplyTestService(t)

	_, err := admin.Reply("does-not-exist", "site-owner", "hi")
	assert.Error(t, err)
}

// 公开列表必须把 parentId/replyTo/isWebmaster 带出去，否则前端无法渲染楼中楼与标识。
func TestCommentService_ListByPost_ExposesReplyFields(t *testing.T) {
	svc, admin, _, post, _ := newReplyTestService(t)

	root := mustCreateComment(t, svc, post.ID, "alice")
	mustCreateComment(t, svc, post.ID, "bob", root.ID)
	_, err := admin.Reply(root.ID, "site-owner", "official")
	require.NoError(t, err)

	list, err := svc.ListByPost(post.ID)
	require.NoError(t, err)
	require.Len(t, list.List, 3)

	assert.Equal(t, root.ID, list.List[1].ParentID)
	assert.Equal(t, "alice", list.List[1].ReplyTo)
	assert.False(t, list.List[1].IsWebmaster)
	assert.Equal(t, root.ID, list.List[2].ParentID)
	assert.Equal(t, "alice", list.List[2].ReplyTo)
	assert.True(t, list.List[2].IsWebmaster)
}
