package service

import (
	"testing"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/require"
)

// TestSearchPosts_RepeatedSyncDoesNotDuplicate 钉住一个真实缺陷：
// post_fts 是 FTS5 虚表，INSERT OR REPLACE 对它不起去重作用（post_id 是
// UNINDEXED 列，没有唯一约束），每次同步都追加一行。文章反复保存后索引里会
// 积累大量完全相同的行，JOIN 后搜索结果出现成倍重复。
func TestSearchPosts_RepeatedSyncDoesNotDuplicate(t *testing.T) {
	db := testutil.NewTestDB(t)
	postRepo := repository.NewPostRepository(db)
	svc := NewSearchService(db, postRepo)

	post := &model.Post{
		Slug:    "repeat-sync",
		Title:   "Rust 性能实战",
		Excerpt: "用 Rust 重写服务",
		Content: "Rust 的所有权模型让并发更安全。",
		Status:  model.PostStatusPublished,
	}
	require.NoError(t, db.Create(post).Error)

	// 模拟反复保存：每次保存都会同步一次索引
	for i := 0; i < 5; i++ {
		require.NoError(t, svc.SyncFTSIndex(post.ID))
	}

	var ftsRows int64
	require.NoError(t, db.Raw(`SELECT COUNT(*) FROM post_fts WHERE post_id = ?`, post.ID).Scan(&ftsRows).Error)
	require.Equal(t, int64(1), ftsRows, "同一篇文章在索引里应只有一行，实际 %d 行", ftsRows)

	results, _, err := svc.SearchPosts(`"Rust"`, 10, 0)
	require.NoError(t, err)

	seen := map[string]bool{}
	for _, r := range results {
		require.False(t, seen[r.ID], "搜索结果出现重复 id: %s", r.ID)
		seen[r.ID] = true
	}
}
