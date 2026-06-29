package service

import (
	"errors"
	"time"

	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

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
// 当前实现为无状态 JWT，因此服务端无需额外处理；后续若引入令牌黑名单可在此扩展。
func (s *AdminAuthService) Logout(_ string) error {
	return nil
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
