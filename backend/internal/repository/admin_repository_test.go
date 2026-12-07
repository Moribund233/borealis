package repository

import (
	"testing"
	"time"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestAdminRepository_FindByUsername(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewAdminRepository(db)
	admin, err := repo.FindByUsername("admin")
	require.NoError(t, err)
	require.NotNil(t, admin)
	assert.Equal(t, "admin", admin.Username)
	assert.Equal(t, model.AdminRoleOwner, admin.Role)
	assert.NotEmpty(t, admin.PasswordHash)
}

func TestAdminRepository_FindByUsername_NotFound(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewAdminRepository(db)
	admin, err := repo.FindByUsername("not-exist")
	assert.Error(t, err)
	assert.Nil(t, admin)
}

func TestAdminRepository_FindByID(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewAdminRepository(db)
	existing, err := repo.FindByUsername("admin")
	require.NoError(t, err)

	admin, err := repo.FindByID(existing.ID)
	require.NoError(t, err)
	require.NotNil(t, admin)
	assert.Equal(t, existing.ID, admin.ID)
}

func TestAdminRepository_UpdateLastLoginAt(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewAdminRepository(db)
	admin, err := repo.FindByUsername("admin")
	require.NoError(t, err)

	now := time.Now()
	err = repo.UpdateLastLoginAt(admin.ID, now)
	require.NoError(t, err)

	updated, err := repo.FindByID(admin.ID)
	require.NoError(t, err)
	require.NotNil(t, updated.LastLoginAt)
	assert.WithinDuration(t, now, *updated.LastLoginAt, time.Second)
}

func TestAdminRepository_ExistsByUsername(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewAdminRepository(db)
	exists, err := repo.ExistsByUsername("admin")
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = repo.ExistsByUsername("not-exist")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestAdminRepository_ExistsByUsernameExceptID(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewAdminRepository(db)
	admin, err := repo.FindByUsername("admin")
	require.NoError(t, err)

	exists, err := repo.ExistsByUsernameExceptID("admin", admin.ID)
	require.NoError(t, err)
	assert.False(t, exists, "排除自身后不应再判定为占用")

	exists, err = repo.ExistsByUsernameExceptID("admin", "another-id")
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestAdminRepository_FindAll(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewAdminRepository(db)

	hash, err := bcrypt.GenerateFromPassword([]byte("editor123"), bcrypt.DefaultCost)
	require.NoError(t, err)
	require.NoError(t, repo.Create(&model.Admin{
		Username: "editor", PasswordHash: string(hash), Role: model.AdminRoleEditor,
	}))

	admins, err := repo.FindAll()
	require.NoError(t, err)
	require.Len(t, admins, 2)

	usernames := make([]string, 0, len(admins))
	for _, a := range admins {
		usernames = append(usernames, a.Username)
	}
	assert.ElementsMatch(t, []string{"admin", "editor"}, usernames)
}

func TestAdminRepository_Count(t *testing.T) {
	db := testutil.NewTestDB(t)

	repo := NewAdminRepository(db)
	count, err := repo.Count()
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)

	testutil.SeedTestDB(t, db)

	count, err = repo.Count()
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
}

func TestAdminRepository_Create(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	hash, err := bcrypt.GenerateFromPassword([]byte("editor123"), bcrypt.DefaultCost)
	require.NoError(t, err)

	repo := NewAdminRepository(db)
	admin := &model.Admin{
		Username:     "editor",
		PasswordHash: string(hash),
		Email:        "editor@example.com",
		Role:         model.AdminRoleEditor,
	}
	err = repo.Create(admin)
	require.NoError(t, err)
	assert.NotEmpty(t, admin.ID)

	found, err := repo.FindByUsername("editor")
	require.NoError(t, err)
	assert.Equal(t, "editor", found.Username)
	assert.Equal(t, model.AdminRoleEditor, found.Role)
}

func TestAdminRepository_Delete(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewAdminRepository(db)
	admin, err := repo.FindByUsername("admin")
	require.NoError(t, err)

	err = repo.Delete(admin.ID)
	require.NoError(t, err)

	_, err = repo.FindByID(admin.ID)
	assert.Error(t, err)
}
