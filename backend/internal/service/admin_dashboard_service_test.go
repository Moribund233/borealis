package service

import (
	"testing"

	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminDashboardService_GetDashboard(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	commentRepo := repository.NewCommentRepository(db)
	svc := NewAdminDashboardService(
		repository.NewPostRepository(db),
		repository.NewProjectRepository(db),
		repository.NewTagRepository(db),
		repository.NewCategoryRepository(db),
		commentRepo,
	)

	dashboard, err := svc.GetDashboard()
	require.NoError(t, err)
	require.NotNil(t, dashboard)

	assert.Equal(t, int64(5), dashboard.Stats.TotalPosts)
	assert.Equal(t, int64(5), dashboard.Stats.PublishedPosts)
	assert.Equal(t, int64(0), dashboard.Stats.DraftPosts)
	assert.Equal(t, int64(1), dashboard.Stats.FeaturedPosts)
	assert.Equal(t, int64(7), dashboard.Stats.TotalProjects)
	assert.Equal(t, int64(1), dashboard.Stats.FeaturedProjects)
	assert.GreaterOrEqual(t, dashboard.Stats.TotalTags, int64(10))
	assert.Equal(t, int64(6), dashboard.Stats.TotalCategories)
	assert.Greater(t, dashboard.Stats.TotalViews, int64(0))

	assert.Len(t, dashboard.RecentPosts, 5)
	assert.Equal(t, "distributed-scheduler", dashboard.RecentPosts[0].Slug)
	assert.NotEmpty(t, dashboard.RecentPosts[0].Title)
	assert.NotEmpty(t, dashboard.RecentPosts[0].Date)

	assert.Len(t, dashboard.RecentProjects, 5)
	assert.NotEmpty(t, dashboard.RecentProjects[0].Name)

	assert.GreaterOrEqual(t, dashboard.Todo.DraftsWithoutCover, int64(0))
}

func TestAdminDashboardService_GetDashboard_EmptyDB(t *testing.T) {
	db := testutil.NewTestDB(t)
	// 不插入 seed 数据

	commentRepo := repository.NewCommentRepository(db)
	svc := NewAdminDashboardService(
		repository.NewPostRepository(db),
		repository.NewProjectRepository(db),
		repository.NewTagRepository(db),
		repository.NewCategoryRepository(db),
		commentRepo,
	)

	dashboard, err := svc.GetDashboard()
	require.NoError(t, err)
	require.NotNil(t, dashboard)

	assert.Equal(t, int64(0), dashboard.Stats.TotalPosts)
	assert.Equal(t, int64(0), dashboard.Stats.TotalProjects)
	assert.Equal(t, int64(0), dashboard.Stats.TotalTags)
	assert.Equal(t, int64(0), dashboard.Stats.TotalCategories)
	assert.Equal(t, int64(0), dashboard.Stats.TotalViews)
	assert.Empty(t, dashboard.RecentPosts)
	assert.Empty(t, dashboard.RecentProjects)
}
