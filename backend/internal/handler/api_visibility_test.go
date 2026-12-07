package handler

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// seedDraftPost 直接在测试库里写一篇草稿，用于验证公开接口不会泄漏未发布内容。
func seedDraftPost(t *testing.T, db *gorm.DB, slug string) {
	t.Helper()
	date := time.Date(2025, 3, 4, 0, 0, 0, 0, time.UTC)
	require.NoError(t, db.Create(&model.Post{
		Slug:    slug,
		Title:   "未发布的草稿",
		Excerpt: "draft excerpt",
		Content: "draft content",
		Date:    &date,
		Status:  model.PostStatusDraft,
	}).Error)
}

func TestAPIHandler_GetPost_DraftReturns404(t *testing.T) {
	r, db := newTestServer(t)
	seedDraftPost(t, db, "hidden-draft")

	w := performRequest(r, "GET", "/api/posts/hidden-draft")
	assert.Equal(t, http.StatusNotFound, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "post not found", resp.Message)
}

func TestAPIHandler_ListPosts_ExcludesDraft(t *testing.T) {
	r, db := newTestServer(t)
	seedDraftPost(t, db, "hidden-draft-2")

	w := performRequest(r, "GET", "/api/posts")
	require.Equal(t, http.StatusOK, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var result struct {
		Total int64 `json:"total"`
	}
	require.NoError(t, json.Unmarshal(data, &result))
	assert.Equal(t, int64(5), result.Total, "列表里不应混入草稿")
}
