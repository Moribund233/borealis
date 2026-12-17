package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// decodeCommentItem 从统一响应里取出评论条目。
func decodeCommentItem(t *testing.T, body []byte) dto.CommentItem {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(body, &resp))
	data, err := json.Marshal(resp.Data)
	require.NoError(t, err)
	var item dto.CommentItem
	require.NoError(t, json.Unmarshal(data, &item))
	return item
}

// 公开提交接口必须接收 parentId，并在响应里带回回复关系字段。
func TestCommentHandler_Create_WithParentID(t *testing.T) {
	r, _, db := newFeatureToggleServer(t)

	var post model.Post
	require.NoError(t, db.Where("slug = ?", "distributed-scheduler").First(&post).Error)

	rootBody := dto.CreateCommentRequest{PostID: post.ID, Author: "alice", Content: "root"}
	w := doJSONRequest(r, http.MethodPost, "/api/comments", rootBody)
	require.Equal(t, http.StatusOK, w.Code)
	root := decodeCommentItem(t, w.Body.Bytes())

	replyBody := dto.CreateCommentRequest{PostID: post.ID, Author: "bob", Content: "reply", ParentID: root.ID}
	w = doJSONRequest(r, http.MethodPost, "/api/comments", replyBody)
	require.Equal(t, http.StatusOK, w.Code)
	reply := decodeCommentItem(t, w.Body.Bytes())

	assert.Equal(t, root.ID, reply.ParentID)
	assert.Equal(t, "alice", reply.ReplyTo)
	assert.False(t, reply.IsWebmaster)

	// 列表接口同样要带出这些字段，前端才能渲染楼中楼。
	w = performRequest(r, http.MethodGet, "/api/posts/distributed-scheduler/comments")
	require.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, err := json.Marshal(resp.Data)
	require.NoError(t, err)
	var list dto.CommentListResult
	require.NoError(t, json.Unmarshal(data, &list))
	require.Len(t, list.List, 2)
	assert.Equal(t, root.ID, list.List[1].ParentID)
	assert.Equal(t, "alice", list.List[1].ReplyTo)
}

// parentId 不存在时按 400 返回，不能静默当成顶层评论写入。
func TestCommentHandler_Create_UnknownParentIsBadRequest(t *testing.T) {
	r, _, db := newFeatureToggleServer(t)

	var post model.Post
	require.NoError(t, db.Where("slug = ?", "distributed-scheduler").First(&post).Error)

	body := dto.CreateCommentRequest{PostID: post.ID, Author: "bob", Content: "reply", ParentID: "missing"}
	w := doJSONRequest(r, http.MethodPost, "/api/comments", body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
