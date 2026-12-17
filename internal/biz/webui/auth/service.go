// Package auth provides WebUI local account, session and audit management.
package auth

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/utils"
)

const (
	maxFailedAttempts = 5
	lockDuration      = 15 * time.Minute
	auditDetailLimit  = 500
)

var (
	usernamePattern   = regexp.MustCompile(`^[A-Za-z0-9_.-]{2,32}$`)
	dummyPasswordHash = func() []byte {
		hash, _ := bcrypt.GenerateFromPassword([]byte("pod2-dummy-password"), bcrypt.DefaultCost)
		return hash
	}()
)

type Service struct {
	repo      Repository
	jwtSecret []byte
}

type Principal struct {
	User      *basemodel.SysUser
	JTI       string
	ExpiresAt time.Time
}

type LoginResult struct {
	Token              string             `json:"token"`
	ExpiresAt          time.Time          `json:"expiresAt"`
	MustChangePassword bool               `json:"mustChangePassword"`
	User               *basemodel.SysUser `json:"user"`
}

type CreateUserInput struct {
	Username    string
	DisplayName string
	Role        string
	Password    string
}

func NewService(repo Repository) *Service {
	secret := strings.TrimSpace(utils.JwtSecret)
	if secret == "" {
		panic("JWT secret is not configured: auth.jwtSecret")
	}
	if len(secret) < 32 {
		panic("JWT secret must be at least 32 bytes")
	}
	return &Service{repo: repo, jwtSecret: []byte(secret)}
}

func (s *Service) Login(username, password, clientIP, userAgent string) (*LoginResult, error) {
	username = strings.TrimSpace(username)
	user, err := s.repo.GetUserByUsername(username)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	now := time.Now()
	if user == nil {
		_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(password))
		s.audit(0, username, "login_failed", username, "用户名或密码错误", clientIP)
		return nil, apperr.New(apperr.AuthFailed, "用户名或密码错误")
	}
	if user.Status != StatusEnabled {
		s.audit(user.ID, user.Username, "login_failed", user.Username, "账号已停用", clientIP)
		return nil, apperr.New(apperr.AccountDisabled, "账号已停用，请联系管理员")
	}
	if user.LockedUntil != nil {
		if now.Before(*user.LockedUntil) {
			minutes := int(user.LockedUntil.Sub(now).Minutes()) + 1
			s.audit(user.ID, user.Username, "login_failed", user.Username, "账号锁定中", clientIP)
			return nil, apperr.New(apperr.AccountLocked, fmt.Sprintf("账号已锁定，请%d分钟后重试", minutes))
		}
		if err := s.repo.UpdateUser(user.ID, map[string]interface{}{
			"failed_attempts": 0,
			"locked_until":    nil,
		}); err != nil {
			return nil, apperr.Internal(err)
		}
		user.FailedAttempts = 0
		user.LockedUntil = nil
	}
	if len(password) > 72 || !verifyPassword(user.PasswordHash, password) {
		attempts := user.FailedAttempts + 1
		fields := map[string]interface{}{"failed_attempts": attempts}
		var loginErr error
		if attempts >= maxFailedAttempts {
			fields["failed_attempts"] = 0
			fields["locked_until"] = now.Add(lockDuration)
			loginErr = apperr.New(apperr.AccountLocked, "连续密码错误，账号已锁定15分钟")
		} else {
			loginErr = apperr.New(apperr.AuthFailed, "用户名或密码错误")
		}
		if err := s.repo.UpdateUser(user.ID, fields); err != nil {
			return nil, apperr.Internal(err)
		}
		s.audit(user.ID, user.Username, "login_failed", user.Username, "密码错误", clientIP)
		return nil, loginErr
	}

	now = time.Now()
	fields := map[string]interface{}{
		"failed_attempts": 0,
		"locked_until":    nil,
		"last_login_time": now,
	}
	if err := s.repo.UpdateUser(user.ID, fields); err != nil {
		return nil, apperr.Internal(err)
	}
	token, jti, expiresAt, err := s.issueToken(user, now)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	session := &SessionInfo{
		JTI:        jti,
		UserID:     user.ID,
		ExpiresAt:  expiresAt,
		ClientIP:   clientIP,
		UserAgent:  truncateRunes(userAgent, 255),
		CreateTime: now,
	}
	if err := s.repo.CreateSession(session); err != nil {
		return nil, apperr.Internal(err)
	}
	s.audit(user.ID, user.Username, "login_success", user.Username, "", clientIP)
	user.FailedAttempts = 0
	user.LockedUntil = nil
	user.LastLoginTime = &now
	return &LoginResult{
		Token:              token,
		ExpiresAt:          expiresAt,
		MustChangePassword: user.MustChangePassword,
		User:               user,
	}, nil
}

func (s *Service) Authenticate(token string) (*Principal, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, apperr.New(apperr.Unauthorized, "未登录或登录已过期")
	}
	claims, err := s.parseToken(token)
	if err != nil {
		return nil, apperr.New(apperr.Unauthorized, "未登录或登录已过期")
	}
	session, err := s.repo.GetSession(claims.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if session == nil || session.UserID != claims.UID {
		return nil, apperr.New(apperr.Unauthorized, "未登录或登录已过期")
	}
	if !time.Now().Before(session.ExpiresAt) {
		return nil, apperr.New(apperr.Unauthorized, "登录已过期，请重新登录")
	}
	user, err := s.repo.GetUserByID(session.UserID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if user == nil || user.Status != StatusEnabled {
		return nil, apperr.New(apperr.Unauthorized, "登录已失效，请重新登录")
	}
	return &Principal{User: user, JTI: claims.ID, ExpiresAt: session.ExpiresAt}, nil
}

func (s *Service) Logout(principal *Principal, clientIP string) error {
	if principal == nil || principal.User == nil {
		return nil
	}
	if err := s.repo.DeleteUserSessions(principal.User.ID); err != nil {
		return apperr.Internal(err)
	}
	s.audit(principal.User.ID, principal.User.Username, "logout", principal.User.Username, "", clientIP)
	return nil
}

func (s *Service) ChangePassword(principal *Principal, oldPassword, newPassword, clientIP string) error {
	if principal == nil || principal.User == nil {
		return apperr.New(apperr.Unauthorized, "未登录或登录已过期")
	}
	if !verifyPassword(principal.User.PasswordHash, oldPassword) {
		return apperr.New(apperr.AuthFailed, "原密码错误")
	}
	if oldPassword == newPassword {
		return apperr.New(apperr.InvalidParams, "新密码不能与原密码相同")
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	passwordHash, err := hashPassword(newPassword)
	if err != nil {
		return apperr.Internal(err)
	}
	if err := s.repo.DeleteUserSessions(principal.User.ID); err != nil {
		return apperr.Internal(err)
	}
	if err := s.repo.UpdateUser(principal.User.ID, map[string]interface{}{
		"password_hash":        passwordHash,
		"must_change_password": false,
		"failed_attempts":      0,
		"locked_until":         nil,
	}); err != nil {
		return apperr.Internal(err)
	}
	principal.User.PasswordHash = passwordHash
	principal.User.MustChangePassword = false
	s.audit(principal.User.ID, principal.User.Username, "change_password", principal.User.Username, "", clientIP)
	return nil
}

func (s *Service) BootstrapAdmin(username, password string) (bool, error) {
	count, err := s.repo.CountUsers()
	if err != nil {
		return false, apperr.Internal(err)
	}
	if count > 0 {
		return false, nil
	}
	username = strings.TrimSpace(username)
	if err := validateUsername(username); err != nil {
		return false, err
	}
	if err := validatePassword(password); err != nil {
		return false, err
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return false, apperr.Internal(err)
	}
	user := &basemodel.SysUser{
		Username:           username,
		DisplayName:        username,
		PasswordHash:       passwordHash,
		Role:               RoleAdmin,
		Status:             StatusEnabled,
		MustChangePassword: true,
	}
	if err := s.repo.CreateUser(user); err != nil {
		return false, apperr.Internal(err)
	}
	s.audit(0, "system", "bootstrap_admin", username, "", "")
	return true, nil
}

func validateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return apperr.New(apperr.InvalidParams, "用户名只能包含字母、数字、下划线、点和短横线，长度为2-32位")
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < 8 || len(password) > 64 {
		return apperr.New(apperr.InvalidParams, "密码长度需为8-64位")
	}
	var hasLetter, hasDigit bool
	for _, ch := range password {
		switch {
		case ch >= 'a' && ch <= 'z', ch >= 'A' && ch <= 'Z':
			hasLetter = true
		case ch >= '0' && ch <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return apperr.New(apperr.InvalidParams, "密码必须同时包含字母和数字")
	}
	return nil
}

func validRole(role string) bool {
	switch role {
	case RoleViewer, RoleOperator, RoleAdmin:
		return true
	default:
		return false
	}
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func verifyPassword(passwordHash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) == nil
}

func truncateRunes(value string, limit int) string {
	if utf8.RuneCountInString(value) <= limit {
		return value
	}
	return string([]rune(value)[:limit])
}
