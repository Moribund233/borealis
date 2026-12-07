package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/pkg/jwt"
	"gorm.io/gorm"
)

// AdminUserService 处理 owner 对管理员账号的增删改查与密码重置。
//
// 账号管理会改变权限边界，因此所有写操作都要考虑已签发令牌：改角色、重置密码
// 与删号都会吊销目标账号的历史令牌，旧令牌不能继续带着旧角色访问。
type AdminUserService struct {
	adminRepo  *repository.AdminRepository
	jwtManager *jwt.Manager
}

// NewAdminUserService 绑定依赖并返回 AdminUserService 实例，自身不发起 IO。
func NewAdminUserService(adminRepo *repository.AdminRepository, jwtManager *jwt.Manager) *AdminUserService {
	return &AdminUserService{adminRepo: adminRepo, jwtManager: jwtManager}
}

// List 返回全部管理员账号，按创建时间升序。
func (s *AdminUserService) List() ([]dto.AdminUserItem, error) {
	admins, err := s.adminRepo.FindAll()
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminUserItem, 0, len(admins))
	for i := range admins {
		items = append(items, toAdminUserItem(&admins[i]))
	}
	return items, nil
}

// Create 新建管理员账号，role 留空时默认 editor。
//
// 用户名重复与非法角色都返回业务错误；密码只保存 bcrypt 哈希，不记录明文。
func (s *AdminUserService) Create(req dto.CreateAdminUserRequest) (*dto.AdminUserItem, error) {
	role, err := normalizeAdminRole(req.Role, model.AdminRoleEditor)
	if err != nil {
		return nil, err
	}

	exists, err := s.adminRepo.ExistsByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("username already taken")
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	admin := &model.Admin{
		Username:     req.Username,
		PasswordHash: hash,
		Email:        req.Email,
		Role:         role,
	}
	if err := s.adminRepo.Create(admin); err != nil {
		return nil, err
	}

	item := toAdminUserItem(admin)
	return &item, nil
}

// Update 全量覆盖指定账号的用户名、邮箱与角色，账号不存在时返回 (nil, nil)。
//
// 不允许 owner 改自己的角色：否则一次误操作就可能把系统里唯一的 owner 降成
// editor。角色变化会吊销目标账号之前签发的令牌，旧权限立即失效。
func (s *AdminUserService) Update(actorID, id string, req dto.UpdateAdminUserRequest) (*dto.AdminUserItem, error) {
	admin, err := s.adminRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	role := admin.Role
	if req.Role != "" {
		role, err = normalizeAdminRole(req.Role, "")
		if err != nil {
			return nil, err
		}
	}
	if actorID == id && role != admin.Role {
		return nil, fmt.Errorf("cannot change your own role")
	}

	if req.Username != admin.Username {
		exists, err := s.adminRepo.ExistsByUsernameExceptID(req.Username, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("username already taken")
		}
	}

	roleChanged := role != admin.Role
	admin.Username = req.Username
	admin.Email = req.Email
	admin.Role = role

	if err := s.adminRepo.Update(admin); err != nil {
		return nil, err
	}
	if roleChanged {
		s.jwtManager.RevokeAdminTokens(id, time.Now())
	}

	item := toAdminUserItem(admin)
	return &item, nil
}

// ResetPassword 由 owner 直接设置指定账号的新密码，账号不存在时返回 false。
//
// 不校验旧密码；重置成功后吊销该账号所有历史令牌，旧设备需要重新登录。
func (s *AdminUserService) ResetPassword(id, newPassword string) (bool, error) {
	if _, err := s.adminRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}

	hash, err := HashPassword(newPassword)
	if err != nil {
		return false, err
	}
	if err := s.adminRepo.UpdatePasswordHash(id, hash); err != nil {
		return false, err
	}

	s.jwtManager.RevokeAdminTokens(id, time.Now())
	return true, nil
}

// Delete 软删除指定账号，账号不存在时按成功处理。
//
// 不允许删除自己；删除成功后吊销目标账号的所有令牌。软删除不会释放用户名，
// 同名账号之后仍无法重新创建。
func (s *AdminUserService) Delete(actorID, id string) error {
	if actorID == id {
		return fmt.Errorf("cannot delete your own account")
	}

	if _, err := s.adminRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	if err := s.adminRepo.Delete(id); err != nil {
		return err
	}
	s.jwtManager.RevokeAdminTokens(id, time.Now())
	return nil
}

func normalizeAdminRole(raw string, fallback model.AdminRole) (model.AdminRole, error) {
	if raw == "" {
		if fallback == "" {
			return "", fmt.Errorf("role is required")
		}
		return fallback, nil
	}

	role := model.AdminRole(raw)
	if role != model.AdminRoleOwner && role != model.AdminRoleEditor {
		return "", fmt.Errorf("invalid role: %s", raw)
	}
	return role, nil
}

func toAdminUserItem(admin *model.Admin) dto.AdminUserItem {
	item := dto.AdminUserItem{
		ID:        admin.ID,
		Username:  admin.Username,
		Email:     admin.Email,
		Role:      string(admin.Role),
		CreatedAt: admin.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	if admin.LastLoginAt != nil {
		item.LastLoginAt = admin.LastLoginAt.Format("2006-01-02 15:04:05")
	}
	return item
}
