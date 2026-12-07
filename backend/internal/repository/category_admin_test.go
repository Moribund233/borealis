package repository

import (
	"testing"
	"time"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// 分类此前只有只读方法，后台连一个能创建分类的入口都没有：新建站点后
// 分类只能靠 seed 或者直接改库。这组测试锁住补上的写路径。

func TestCategoryRepository_CreateAndFindByID(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)
	created, err := repo.Create(&model.Category{Label: "Network", Color: "#00d4ff", Count: 0})
	require.NoError(t, err)
	require.NotEmpty(t, created.ID, "主键应由 Base 的 BeforeCreate 生成")

	found, err := repo.FindByID(created.ID)
	require.NoError(t, err)
	assert.Equal(t, "Network", found.Label)
	assert.Equal(t, "#00d4ff", found.Color)
}

func TestCategoryRepository_FindByID_NotFound(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)
	_, err := repo.FindByID("00000000-0000-0000-0000-000000000000")
	require.Error(t, err)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestCategoryRepository_ExistsByLabel(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)

	// seed 里已有 Frontend。
	exists, err := repo.ExistsByLabel("Frontend")
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = repo.ExistsByLabel("Frontend2")
	require.NoError(t, err)
	assert.False(t, exists)
}

// 改名时排除自身，否则"把 A 改成 A"会被自己挡住。
func TestCategoryRepository_ExistsByLabelExceptID(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)
	existing, err := repo.FindByLabel("Frontend")
	require.NoError(t, err)

	exists, err := repo.ExistsByLabelExceptID("Frontend", existing.ID)
	require.NoError(t, err)
	assert.False(t, exists, "自己不算重名")

	exists, err = repo.ExistsByLabelExceptID("Backend", existing.ID)
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = repo.ExistsByLabelExceptID("Brand New", existing.ID)
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestCategoryRepository_Update(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)
	existing, err := repo.FindByLabel("Frontend")
	require.NoError(t, err)

	existing.Label = "Frontend & UI"
	existing.Color = "#123456"
	existing.IsNew = true
	require.NoError(t, repo.Update(existing))

	reloaded, err := repo.FindByID(existing.ID)
	require.NoError(t, err)
	assert.Equal(t, "Frontend & UI", reloaded.Label)
	assert.Equal(t, "#123456", reloaded.Color)
	assert.True(t, reloaded.IsNew)
}

// 删除是软删：列表里不再出现，但底层行还在。
func TestCategoryRepository_Delete(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)
	existing, err := repo.FindByLabel("Career")
	require.NoError(t, err)

	require.NoError(t, repo.Delete(existing.ID))

	_, err = repo.FindByID(existing.ID)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)

	all, err := repo.FindAll()
	require.NoError(t, err)
	assert.Len(t, all, 5)
}

// 后台列表页需要搜索和分页，公开的 FindAll 不带这些能力。
func TestCategoryRepository_FindAllAdmin_Search(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)

	items, total, err := repo.FindAllAdmin(CategoryAdminListQuery{Search: "End", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total, "Frontend 与 Backend 都含 End")
	assert.Len(t, items, 2)

	items, total, err = repo.FindAllAdmin(CategoryAdminListQuery{Search: "nothing-matches", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, items)
}

func TestCategoryRepository_FindAllAdmin_Pagination(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)

	page1, total, err := repo.FindAllAdmin(CategoryAdminListQuery{Page: 1, PageSize: 4})
	require.NoError(t, err)
	assert.Equal(t, int64(6), total, "total 是筛选后分页前的总数")
	assert.Len(t, page1, 4)

	page2, _, err := repo.FindAllAdmin(CategoryAdminListQuery{Page: 2, PageSize: 4})
	require.NoError(t, err)
	assert.Len(t, page2, 2)

	assert.NotEqual(t, page1[0].ID, page2[0].ID, "两页不应重叠")
}

// 删除前要知道有没有文章挂在这个分类下：外键在 SQLite 里默认不启用，
// 直接删会留下指向不存在分类的 category_id。
//
// 断言以"改动前的计数"为基准而不是写死 0：seed 里每篇文章都挂了分类，Frontend
// 下本来就有一篇，把基线写成 0 会让这条测试随着 seed 数据变动而误报。
func TestCategoryRepository_CountPosts(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)
	category, err := repo.FindByLabel("Frontend")
	require.NoError(t, err)

	before, err := repo.CountPosts(category.ID)
	require.NoError(t, err)

	post := model.Post{
		Slug:       "categorized-post",
		Title:      "Categorized",
		Status:     model.PostStatusPublished,
		Date:       ptrCategoryTime(time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)),
		CategoryID: category.ID,
	}
	require.NoError(t, db.Create(&post).Error)
	count, err := repo.CountPosts(category.ID)
	require.NoError(t, err)
	assert.Equal(t, before+1, count)

	// 软删除的文章不该继续挡住分类删除。
	require.NoError(t, db.Delete(&post).Error)
	count, err = repo.CountPosts(category.ID)
	require.NoError(t, err)
	assert.Equal(t, before, count)
}

func ptrCategoryTime(t time.Time) *time.Time {
	return &t
}
