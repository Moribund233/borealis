package service

import (
	"errors"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

// LogoutRequest 登出请求参数。
type LogoutRequest struct {
	TokenID   string
	ExpiresAt time.Time
}

// AdminAuthService 处理管理员认证相关业务逻辑。
type AdminAuthService struct {
	adminRepo  *repository.AdminRepository
	jwtManager *jwt.Manager
}

// NewAdminAuthService 创建 AdminAuthService 实例。
func NewAdminAuthService(adminRepo *repository.AdminRepository, jwtManager *jwt.Manager) *AdminAuthService {
	return &AdminAuthService{
		adminRepo:  adminRepo,
		jwtManager: jwtManager,
	}
}

// LoginResult 登录成功后的结果。
type LoginResult struct {
	AdminID      string `json:"admin_id"`
	Username     string `json:"username"`
	Role         string `json:"role"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// Login 校验用户名和密码，成功后返回令牌对并更新最后登录时间。
//
// 为安全考虑，无论用户名还是密码错误，均返回统一的“用户名或密码错误”提示。
func (s *AdminAuthService) Login(username, password string) (*LoginResult, error) {
	admin, err := s.adminRepo.FindByUsername(username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("invalid username or password")
	}

	accessToken, refreshToken, err := s.jwtManager.GeneratePair(admin.ID, admin.Username, string(admin.Role))
	if err != nil {
		return nil, err
	}

	now := time.Now()
	if err := s.adminRepo.UpdateLastLoginAt(admin.ID, now); err != nil {
		return nil, err
	}

	return &LoginResult{
		AdminID:      admin.ID,
		Username:     admin.Username,
		Role:         string(admin.Role),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.jwtManager.AccessExpiry().Seconds()),
	}, nil
}

// Refresh 使用刷新令牌重新签发访问令牌和刷新令牌。
func (s *AdminAuthService) Refresh(refreshToken string) (*LoginResult, error) {
	claims, err := s.jwtManager.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, errors.New("invalid or expired refresh token")
	}

	admin, err := s.adminRepo.FindByID(claims.AdminID)
	if err != nil {
		return nil, errors.New("admin not found")
	}

	accessToken, newRefreshToken, err := s.jwtManager.GeneratePair(admin.ID, admin.Username, string(admin.Role))
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		AdminID:      admin.ID,
		Username:     admin.Username,
		Role:         string(admin.Role),
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(s.jwtManager.AccessExpiry().Seconds()),
	}, nil
}

// Logout 处理登出逻辑。
//
// 将当前访问令牌加入黑名单，使其在过期前无法继续使用，从而解决"登出后泄露 token 仍可用"的问题。
func (s *AdminAuthService) Logout(req LogoutRequest) error {
	if req.TokenID == "" || req.ExpiresAt.IsZero() {
		return nil
	}
	s.jwtManager.Blacklist(req.TokenID, req.ExpiresAt)
	return nil
}

// ChangePassword 校验旧密码并为当前管理员设置新密码。
//
// 为安全考虑，旧密码错误时返回统一的“旧密码错误”提示，避免泄露账号是否存在。
func (s *AdminAuthService) ChangePassword(adminID, oldPassword, newPassword string) error {
	admin, err := s.adminRepo.FindByID(adminID)
	if err != nil {
		return errors.New("admin not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.New("invalid old password")
	}

	newHash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	return s.adminRepo.UpdatePasswordHash(admin.ID, newHash)
}

// GetProfile 查询完整的管理员信息。
func (s *AdminAuthService) GetProfile(adminID string) (*dto.AdminProfileResponse, error) {
	admin, err := s.adminRepo.FindByID(adminID)
	if err != nil {
		return nil, errors.New("admin not found")
	}
	return &dto.AdminProfileResponse{
		AdminID:  admin.ID,
		Username: admin.Username,
		Email:    admin.Email,
		Role:     string(admin.Role),
	}, nil
}

// UpdateProfile 更新管理员用户名和邮箱。
func (s *AdminAuthService) UpdateProfile(adminID, username, email string) error {
	admin, err := s.adminRepo.FindByID(adminID)
	if err != nil {
		return errors.New("admin not found")
	}

	if username != admin.Username {
		exists, err := s.adminRepo.ExistsByUsername(username)
		if err != nil {
			return err
		}
		if exists {
			return errors.New("username already taken")
		}
	}

	admin.Username = username
	admin.Email = email
	return s.adminRepo.Update(admin)
}

// HashPassword 使用 bcrypt 对明文密码进行哈希。
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// VerifyPassword 校验明文密码与 bcrypt 哈希是否匹配。
func VerifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
