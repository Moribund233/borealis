package main

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// 新增的评论退审、资源反查、批量操作都属于 editor 的日常职责，不能被 owner 中间件挡住。
//
// 这几条路由挂在 admin 分组里，但"挂在哪个分组"只在装配代码里体现，写错分组
// 不会有任何编译错误，只能靠这条路由表测试兜住。
func TestRouter_EditorCanReachNewContentRoutes(t *testing.T) {
	r, db := newRouterTestServer(t)
	token := editorToken(t, r, db)

	cases := []struct{ method, path string }{
		{http.MethodPost, "/api/admin/comments/whatever/reject"},
		{http.MethodPost, "/api/admin/comments/whatever/reply"},
		{http.MethodGet, "/api/admin/assets/whatever/refs"},
	}

	for _, c := range cases {
		w := doRequest(r, c.method, c.path, token, nil)
		// 不要求 200：资源 id 是假的，业务层会给出 404/400。
		// 这里只断言"没被权限层拦下"。
		assert.NotEqualf(t, http.StatusForbidden, w.Code,
			"%s %s 对 editor 不应返回 403，实际 %d", c.method, c.path, w.Code)
		assert.NotEqualf(t, http.StatusUnauthorized, w.Code,
			"%s %s 对 editor 不应返回 401，实际 %d", c.method, c.path, w.Code)
	}
}

// 批量接口对 editor 开放，且必须校验请求体。
func TestRouter_BatchPostsValidation(t *testing.T) {
	r, db := newRouterTestServer(t)
	token := editorToken(t, r, db)

	// 未知动作按 400 拒绝
	w := doRequest(r, http.MethodPost, "/api/admin/posts/batch", token, map[string]any{
		"action": "explode",
		"ids":    []string{"a"},
	})
	assert.Equal(t, http.StatusBadRequest, w.Code, "未知 action 应当 400")

	// 空 ids 按 400 拒绝
	w = doRequest(r, http.MethodPost, "/api/admin/posts/batch", token, map[string]any{
		"action": "publish",
		"ids":    []string{},
	})
	assert.Equal(t, http.StatusBadRequest, w.Code, "空 ids 应当 400")

	// 合法请求应当是 200，且带 succeeded/failed 汇总
	w = doRequest(r, http.MethodPost, "/api/admin/posts/batch", token, map[string]any{
		"action": "publish",
		"ids":    []string{"00000000-0000-0000-0000-000000000000"},
	})
	assert.Equal(t, http.StatusOK, w.Code, "不存在的 id 也应当返回 200 并给出明细")
}

// 备份恢复是破坏性操作，必须只对 owner 开放。
//
// 备份开关默认关闭，所以 owner 那条先经 /settings 打开备份再测——否则拿到的是
// "backup is disabled" 的 403，测不到真正的权限边界与 404 语义。
func TestRouter_RestoreBackupIsOwnerOnly(t *testing.T) {
	r, db := newRouterTestServer(t)
	editor := editorToken(t, r, db)

	w := doRequest(r, http.MethodPost, "/api/admin/backups/whatever.db/restore", editor, map[string]any{})
	assert.Equal(t, http.StatusForbidden, w.Code, "editor 不应能恢复备份")

	owner := ownerToken(t, r)

	// 打开备份开关，让 owner 能走到业务层
	w = doRequest(r, http.MethodPut, "/api/admin/settings", owner, map[string]any{
		"seo":      map[string]any{"title": "t", "description": "d", "keywords": "k"},
		"rss":      true,
		"comments": true,
		"backup":   true,
	})
	assert.Equal(t, http.StatusOK, w.Code, "owner 应能打开备份开关")

	w = doRequest(r, http.MethodPost, "/api/admin/backups/whatever.db/restore", owner, map[string]any{})
	// owner 能进到业务层，文件不存在应当是 400 而不是 403/404（路由未匹配）
	assert.Equal(t, http.StatusBadRequest, w.Code, "备份不存在时 owner 应得到 400")

	// 顺带确认数据库没被这个失败的请求弄坏
	var postCount int64
	assert.NoError(t, db.Raw("SELECT COUNT(*) FROM posts").Scan(&postCount).Error)
	assert.Positive(t, postCount, "失败的恢复请求不应清空数据")
}
