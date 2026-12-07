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
//
// SessionID 来自中间件解析出的令牌，是吊销的落点：一次登录签发的访问令牌与
// 刷新令牌共享同一个会话 ID，吊销它才能把这一对一起作废。
type LogoutRequest struct {
	TokenID   string
	SessionID string
	ExpiresAt time.Time
}

// AdminAuthService 处理管理员认证相关业务逻辑。
type AdminAuthService struct {
	adminRepo  *repository.AdminRepository
	jwtManager *jwt.Manager
}

// NewAdminAuthService 绑定依赖并返回 AdminAuthService 实例，自身不发起 IO。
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
// 用户名不存在与密码错误都折叠成同一个 error（"invalid username or password"），
// 调用方不要试图从错误文本里区分这两种情况，否则等于给攻击者提供了用户名枚举
// 通道。ExpiresIn 是访问令牌剩余秒数，取自 JWT 配置而非本次签发的实际差值。
// 注意签名成功后仍可能因为写 last_login_at 失败而整体返回 error：此时令牌已经
// 生成但不会返回给调用方，属于白丢一次签名，不影响安全。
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
//
// 解析失败统一返回 "invalid or expired refresh token"，签名不匹配、过期、类型不对
// 三种原因不做区分。刷新是**一次性**的：旧会话在换出新的一对之后立即被吊销，
// 同一个刷新令牌不能再用第二次；已登出会话的刷新令牌同样会被拒绝。管理员被删后
// 返回 "admin not found"。需要吊销某管理员全部令牌时走 ChangePassword 的路径。
func (s *AdminAuthService) Refresh(refreshToken string) (*LoginResult, error) {
	claims, err := s.jwtManager.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, errors.New("invalid or expired refresh token")
	}

	if s.jwtManager.IsTokenRevoked(claims) {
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

	// 旧会话在换发成功之后才能作废，否则签发失败会让用户既没有新令牌也用不了旧的。
	expiry := time.Now().Add(s.jwtManager.RefreshExpiry())
	if claims.ExpiresAt != nil {
		expiry = claims.ExpiresAt.Time
	}
	s.jwtManager.RevokeSession(claims.SessionID, expiry)

	return &LoginResult{
		AdminID:      admin.ID,
		Username:     admin.Username,
		Role:         string(admin.Role),
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(s.jwtManager.AccessExpiry().Seconds()),
	}, nil
}

// Logout 吊销当前这次登录签发的整对令牌（访问 + 刷新）。
//
// 吊销按会话进行：会话 ID 缺失时退化为只吊销当前令牌 ID，TokenID 也缺失则视为
// 无事可做。ExpiresAt 用于决定条目在内存里保留到什么时候，零值时按刷新令牌有效期
// 估算——宁可多留一会儿，也不要让刚登出的刷新令牌因为条目被提前清理而复活。
// 本方法对任何输入都不会报错。
func (s *AdminAuthService) Logout(req LogoutRequest) error {
	expiry := req.ExpiresAt
	if req.SessionID == "" {
		if req.TokenID == "" || expiry.IsZero() {
			return nil
		}
		s.jwtManager.Blacklist(req.TokenID, expiry)
		return nil
	}

	if expiry.IsZero() {
		expiry = time.Now().Add(s.jwtManager.RefreshExpiry())
	}
	s.jwtManager.RevokeSession(req.SessionID, expiry)
	return nil
}

// ChangePassword 校验旧密码并为当前管理员设置新密码，成功后踢掉所有已登录设备。
//
// 旧密码错误统一返回 "invalid old password"；管理员不存在返回 "admin not found"，
// 两个错误文本不同，调用方若把它们直接回显给前端就会泄露账号是否存在——后台接口
// 有认证前置，这里是有意保留可读性。
//
// 改密成功后调用 RevokeAdminTokens 把该管理员在改密前签发的全部访问/刷新令牌作废：
// 改密的常见动机就是密码可能泄露，如果旧会话还能继续用，改密等于没改。吊销以
// "当前时刻"为界，紧接着用新密码登录拿到的令牌签发时刻更晚，不受影响。哈希失败
// 与写库失败原样上抛，且此时不会吊销任何令牌（密码没改成，就不该踢人）。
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

	if err := s.adminRepo.UpdatePasswordHash(admin.ID, newHash); err != nil {
		return err
	}

	s.jwtManager.RevokeAdminTokens(admin.ID, time.Now())
	return nil
}

// GetProfile 查询完整的管理员信息。
//
// 只返回 AdminID / Username / Email / Role 四个字段，密码哈希等敏感列不会出现在
// DTO 里。管理员不存在返回 "admin not found"，不做空值返回。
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
//
// 只有用户名真的变了才会做唯一性检查；新用户名与他人重复返回 "username already
// taken"，与自己的当前用户名相同则跳过检查直接写。底层是 Update 全字段覆盖，
// 因此这里先把整条记录读出来再改，避免把密码哈希等列写没。**改用户名不会让已
// 签发的令牌失效**：JWT 里存的是 AdminID 而非用户名，旧令牌继续可用。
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

// HashPassword 用 bcrypt.DefaultCost 对明文密码做哈希，返回可直接落库的字符串。
//
// 同一个密码每次调用都会得到不同结果（bcrypt 自带随机盐），所以不能用哈希值做
// 相等比较来判断"密码是否改过"。bcrypt 只取前 72 字节，超长密码会被静默截断。
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// VerifyPassword 校验明文密码与 bcrypt 哈希是否匹配，返回布尔值而非错误。
//
// 哈希串格式非法、为空或算法不匹配都统一按 false 处理，调用方无法区分"密码错"
// 与"库里的哈希坏了"，这正是登录流程需要的语义。内部用 ConstantTimeCompare，
// 不泄露时间侧信道。
func VerifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
