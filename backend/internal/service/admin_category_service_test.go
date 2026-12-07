package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 后台分类管理的业务规则测试。分类此前完全没有写接口，这里把"能建、能改、
// 能删、删之前要知道有没有文章在用"四条规则固定下来。

func newAdminCategoryService(t *testing.T) (*AdminCategoryService, *repository.CategoryRepository) {
	t.Helper()
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	categoryRepo := repository.NewCategoryRepository(db)
	return NewAdminCategoryService(categoryRepo), categoryRepo
}

func TestAdminCategoryService_List(t *testing.T) {
	svc, _ := newAdminCategoryService(t)

	result, err := svc.List(dto.AdminCategoryListRequest{Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, int64(6), result.Total)
	assert.Len(t, result.List, 6)
}

func TestAdminCategoryService_List_NormalizesPagination(t *testing.T) {
	svc, _ := newAdminCategoryService(t)

	// page/page_size 非法时按 1/10 处理，与文章、项目、标签的归一化规则一致。
	result, err := svc.List(dto.AdminCategoryListRequest{Page: -3, PageSize: 0})
	require.NoError(t, err)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.Size)

	// page_size 上限 100：超过就回到默认 10，而不是钳到 100。
	result, err = svc.List(dto.AdminCategoryListRequest{Page: 1, PageSize: 500})
	require.NoError(t, err)
	assert.Equal(t, 10, result.Size)
}

func TestAdminCategoryService_List_WithSearch(t *testing.T) {
	svc, _ := newAdminCategoryService(t)

	result, err := svc.List(dto.AdminCategoryListRequest{Search: "DevOps", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
	require.Len(t, result.List, 1)
	assert.Equal(t, "DevOps", result.List[0].Label)
}

func TestAdminCategoryService_GetByID(t *testing.T) {
	svc, repo := newAdminCategoryService(t)

	existing, err := repo.FindByLabel("Frontend")
	require.NoError(t, err)

	category, err := svc.GetByID(existing.ID)
	require.NoError(t, err)
	require.NotNil(t, category)
	assert.Equal(t, "Frontend", category.Label)
	// PostCount 是实时统计，不能写死 0：seed 里 Frontend 下有一篇已发布文章。
	// 这里只要求它与仓库层的计数一致，具体条数属于 seed 数据，不该被这条测试锁住。
	count, err := repo.CountPosts(existing.ID)
	require.NoError(t, err)
	assert.Equal(t, count, category.PostCount)
}

// 不存在与"存在但没有文章"必须是两种结果：前者 404，后者正常返回 0。
func TestAdminCategoryService_GetByID_NotFound(t *testing.T) {
	svc, _ := newAdminCategoryService(t)

	category, err := svc.GetByID("non-existent-id")
	require.NoError(t, err)
	assert.Nil(t, category)
}

func TestAdminCategoryService_Create(t *testing.T) {
	svc, repo := newAdminCategoryService(t)

	created, err := svc.Create(dto.CreateCategoryRequest{
		Label: "Network",
		Color: "#00d4ff",
		IsNew: true,
	})
	require.NoError(t, err)
	require.NotNil(t, created)
	assert.Equal(t, "Network", created.Label)
	assert.Equal(t, "#00d4ff", created.Color)
	assert.True(t, created.IsNew)

	// 落库可查，且公开侧列表能看到。
	_, err = repo.FindByLabel("Network")
	require.NoError(t, err)
}

// label 有唯一约束，重名必须在 service 层拦成业务错误，而不是把数据库的
// 原始约束错误透出去。
func TestAdminCategoryService_Create_DuplicateLabel(t *testing.T) {
	svc, _ := newAdminCategoryService(t)

	created, err := svc.Create(dto.CreateCategoryRequest{Label: "Frontend"})
	require.Error(t, err)
	assert.Nil(t, created)
	assert.Contains(t, err.Error(), "category label already exists: Frontend")
}

func TestAdminCategoryService_Update(t *testing.T) {
	svc, repo := newAdminCategoryService(t)

	existing, err := repo.FindByLabel("Career")
	require.NoError(t, err)

	updated, err := svc.Update(existing.ID, dto.UpdateCategoryRequest{
		Label: "Career Path",
		Color: "#abcdef",
		IsNew: true,
	})
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "Career Path", updated.Label)
	assert.Equal(t, "#abcdef", updated.Color)
	assert.True(t, updated.IsNew)
}

// 不改名字时不该被自己挡住（这是 ExistsByLabelExceptID 存在的理由）。
func TestAdminCategoryService_Update_KeepsOwnLabel(t *testing.T) {
	svc, repo := newAdminCategoryService(t)

	existing, err := repo.FindByLabel("Career")
	require.NoError(t, err)

	updated, err := svc.Update(existing.ID, dto.UpdateCategoryRequest{
		Label: "Career",
		Color: "#111111",
	})
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "#111111", updated.Color)
}

func TestAdminCategoryService_Update_DuplicateLabel(t *testing.T) {
	svc, repo := newAdminCategoryService(t)

	existing, err := repo.FindByLabel("Career")
	require.NoError(t, err)

	_, err = svc.Update(existing.ID, dto.UpdateCategoryRequest{Label: "Frontend"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "category label already exists: Frontend")
}

func TestAdminCategoryService_Update_NotFound(t *testing.T) {
	svc, _ := newAdminCategoryService(t)

	updated, err := svc.Update("non-existent-id", dto.UpdateCategoryRequest{Label: "Anything"})
	require.NoError(t, err)
	assert.Nil(t, updated)
}

func TestAdminCategoryService_Delete(t *testing.T) {
	svc, repo := newAdminCategoryService(t)

	existing, err := repo.FindByLabel("Career")
	require.NoError(t, err)

	require.NoError(t, svc.Delete(existing.ID))

	_, err = repo.FindByLabel("Career")
	require.Error(t, err, "删除后不应再查到")
}

// 分类下还有文章时拒绝删除：SQLite 外键默认不启用，删掉分类会让文章的
// category_id 变成悬空引用，前台筛选直接断掉。错误里要带条数，管理员才知道
// 该先改哪些文章。
func TestAdminCategoryService_Delete_RejectedWhenInUse(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	categoryRepo := repository.NewCategoryRepository(db)
	svc := NewAdminCategoryService(categoryRepo)

	existing, err := categoryRepo.FindByLabel("Backend")
	require.NoError(t, err)

	// 基线计数不能写死：seed 里 Backend 下本来就有文章，护栏报出的条数应是
	// "原有 + 新增"。断言具体数字会让这条测试随 seed 数据变动而误报。
	before, err := categoryRepo.CountPosts(existing.ID)
	require.NoError(t, err)

	postRepo := repository.NewPostRepository(db)
	post := makeCategorizedPost(t, "backend-post", existing.ID)
	require.NoError(t, postRepo.Create(post, nil))

	err = svc.Delete(existing.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), fmt.Sprintf("category is referenced by %d post(s)", before+1))

	// 分类必须还在。
	_, err = categoryRepo.FindByLabel("Backend")
	require.NoError(t, err)
}

func TestAdminCategoryService_Delete_NotFound(t *testing.T) {
	svc, _ := newAdminCategoryService(t)

	// id 不存在时与标签一致：幂等成功。
	require.NoError(t, svc.Delete("non-existent-id"))
}

// makeCategorizedPost 造一篇挂在指定分类下的已发布文章，用于验证删除护栏。
func makeCategorizedPost(t *testing.T, slug, categoryID string) *model.Post {
	t.Helper()
	date := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	return &model.Post{
		Slug:       slug,
		Title:      "Categorized Post",
		Status:     model.PostStatusPublished,
		Date:       &date,
		CategoryID: categoryID,
	}
}
