package handler

import (
	"net/http"
	"strings"
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 评论是匿名可写的入口，字符串字段必须有长度上限：没有上限时单条评论可以接近
// MAX_BODY_SIZE（默认 10MB），既能把库撑大，也会在每次读取时整段返回给前端。
// 这些长度都远超正常输入，用来验证服务端拒绝而不是依赖前端截断。
func TestCommentHandler_RejectsOverlongFields(t *testing.T) {
	r, _, db := newFeatureToggleServer(t)

	var post model.Post
	require.NoError(t, db.Where("slug = ?", "distributed-scheduler").First(&post).Error)

	valid := func() dto.CreateCommentRequest {
		return dto.CreateCommentRequest{
			PostID:  post.ID,
			Author:  "someone",
			Email:   "someone@example.com",
			Content: "hello",
		}
	}

	cases := []struct {
		name   string
		mutate func(*dto.CreateCommentRequest)
	}{
		{"content over 10000", func(b *dto.CreateCommentRequest) { b.Content = strings.Repeat("x", 10_001) }},
		{"author over 100", func(b *dto.CreateCommentRequest) { b.Author = strings.Repeat("a", 101) }},
		{"email over 254", func(b *dto.CreateCommentRequest) { b.Email = strings.Repeat("a", 250) + "@example.com" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := valid()
			tc.mutate(&body)

			w := doJSONRequest(r, http.MethodPost, "/api/comments", body)
			assert.Equal(t, http.StatusBadRequest, w.Code, "超长字段应被拒绝，实际 %d", w.Code)
		})
	}
}
