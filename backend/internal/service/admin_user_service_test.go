package service

import (
	"testing"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/molder/borealis/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newAdminUserTestService(t *testing.T) (*AdminUserService, *repository.AdminRepository, *jwt.Manager, *gorm.DB) {
	t.Helper()

	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)
	repo := repository.NewAdminRepository(db)
	manager := jwt.NewManager("test-secret", time.Hour, 24*time.Hour)
	return NewAdminUserService(repo, manager), repo, manager, db
}

func TestAdminUserService_List(t *testing.T) {
	svc, _, _, _ := newAdminUserTestService(t)

	items, err := svc.List()
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "admin", items[0].Username)
	assert.Equal(t, string(model.AdminRoleOwner), items[0].Role)
}

func TestAdminUserService_Create(t *testing.T) {
	svc, repo, _, _ := newAdminUserTestService(t)

	item, err := svc.Create(dto.CreateAdminUserRequest{
		Username: "editor",
		Email:    "editor@example.com",
		Password: "editor123",
	})
	require.NoError(t, err)
	assert.Equal(t, "editor", item.Username)
	assert.Equal(t, string(model.AdminRoleEditor), item.Role)

	stored, err := repo.FindByUsername("editor")
	require.NoError(t, err)
	assert.True(t, VerifyPassword("editor123", stored.PasswordHash))
}

func TestAdminUserService_Create_DuplicateUsername(t *testing.T) {
	svc, _, _, _ := newAdminUserTestService(t)

	_, err := svc.Create(dto.CreateAdminUserRequest{
		Username: "admin",
		Password: "editor123",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already taken")
}

func TestAdminUserService_Create_InvalidRole(t *testing.T) {
	svc, _, _, _ := newAdminUserTestService(t)

	_, err := svc.Create(dto.CreateAdminUserRequest{
		Username: "editor",
		Password: "editor123",
		Role:     "root",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid role")
}

func TestAdminUserService_Update(t *testing.T) {
	svc, repo, manager, _ := newAdminUserTestService(t)

	created, err := svc.Create(dto.CreateAdminUserRequest{
		Username: "editor",
		Password: "editor123",
	})
	require.NoError(t, err)
	stored, err := repo.FindByUsername("editor")
	require.NoError(t, err)

	token, err := manager.GenerateAccessToken(stored.ID, stored.Username, string(stored.Role))
	require.NoError(t, err)
	claims, err := manager.ParseAccessToken(token)
	require.NoError(t, err)

	updated, err := svc.Update("owner-id", created.ID, dto.UpdateAdminUserRequest{
		Username: "editor-renamed",
		Email:    "renamed@example.com",
		Role:     string(model.AdminRoleOwner),
	})
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "editor-renamed", updated.Username)
	assert.Equal(t, "renamed@example.com", updated.Email)
	assert.Equal(t, string(model.AdminRoleOwner), updated.Role)
	assert.True(t, manager.IsTokenRevoked(claims), "角色变化后旧令牌必须失效")
}

func TestAdminUserService_Update_DuplicateUsername(t *testing.T) {
	svc, _, _, _ := newAdminUserTestService(t)

	editor, err := svc.Create(dto.CreateAdminUserRequest{
		Username: "editor",
		Password: "editor123",
	})
	require.NoError(t, err)

	_, err = svc.Update("owner-id", editor.ID, dto.UpdateAdminUserRequest{
		Username: "admin",
		Role:     string(model.AdminRoleEditor),
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already taken")
}

func TestAdminUserService_Update_CannotChangeOwnRole(t *testing.T) {
	svc, repo, _, _ := newAdminUserTestService(t)

	admin, err := repo.FindByUsername("admin")
	require.NoError(t, err)

	_, err = svc.Update(admin.ID, admin.ID, dto.UpdateAdminUserRequest{
		Username: "admin",
		Role:     string(model.AdminRoleEditor),
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot change your own role")

	unchanged, err := repo.FindByID(admin.ID)
	require.NoError(t, err)
	assert.Equal(t, model.AdminRoleOwner, unchanged.Role)
}

func TestAdminUserService_Update_NotFound(t *testing.T) {
	svc, _, _, _ := newAdminUserTestService(t)

	item, err := svc.Update("owner-id", "missing", dto.UpdateAdminUserRequest{
		Username: "nobody",
		Role:     string(model.AdminRoleEditor),
	})
	require.NoError(t, err)
	assert.Nil(t, item)
}

func TestAdminUserService_ResetPassword(t *testing.T) {
	svc, repo, manager, _ := newAdminUserTestService(t)

	created, err := svc.Create(dto.CreateAdminUserRequest{
		Username: "editor",
		Password: "editor123",
	})
	require.NoError(t, err)
	stored, err := repo.FindByUsername("editor")
	require.NoError(t, err)

	token, err := manager.GenerateAccessToken(stored.ID, stored.Username, string(stored.Role))
	require.NoError(t, err)
	claims, err := manager.ParseAccessToken(token)
	require.NoError(t, err)

	ok, err := svc.ResetPassword(created.ID, "new-password")
	require.NoError(t, err)
	assert.True(t, ok)

	stored, err = repo.FindByID(created.ID)
	require.NoError(t, err)
	assert.True(t, VerifyPassword("new-password", stored.PasswordHash))
	assert.True(t, manager.IsTokenRevoked(claims), "重置密码后旧令牌必须失效")
}

func TestAdminUserService_ResetPassword_NotFound(t *testing.T) {
	svc, _, _, _ := newAdminUserTestService(t)

	ok, err := svc.ResetPassword("missing", "new-password")
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestAdminUserService_Delete(t *testing.T) {
	svc, repo, manager, _ := newAdminUserTestService(t)

	created, err := svc.Create(dto.CreateAdminUserRequest{
		Username: "editor",
		Password: "editor123",
	})
	require.NoError(t, err)
	stored, err := repo.FindByUsername("editor")
	require.NoError(t, err)

	token, err := manager.GenerateAccessToken(stored.ID, stored.Username, string(stored.Role))
	require.NoError(t, err)
	claims, err := manager.ParseAccessToken(token)
	require.NoError(t, err)

	require.NoError(t, svc.Delete("owner-id", created.ID))

	_, err = repo.FindByID(created.ID)
	require.Error(t, err)
	assert.True(t, manager.IsTokenRevoked(claims), "删号后旧令牌必须失效")
}

func TestAdminUserService_Delete_CannotDeleteSelf(t *testing.T) {
	svc, repo, _, _ := newAdminUserTestService(t)

	admin, err := repo.FindByUsername("admin")
	require.NoError(t, err)

	err = svc.Delete(admin.ID, admin.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot delete your own account")

	stillThere, err := repo.FindByID(admin.ID)
	require.NoError(t, err)
	assert.Equal(t, "admin", stillThere.Username)
}

func TestAdminUserService_Delete_NotFound(t *testing.T) {
	svc, _, _, _ := newAdminUserTestService(t)
	require.NoError(t, svc.Delete("owner-id", "missing"))
}
