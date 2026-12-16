package auth

import (
	"strings"
	"unicode/utf8"

	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
)

func (s *Service) ListUsers(keyword string) ([]basemodel.SysUser, error) {
	users, err := s.repo.ListUsers(strings.TrimSpace(keyword))
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return users, nil
}

func (s *Service) CreateUser(principal *Principal, input CreateUserInput, clientIP string) (*basemodel.SysUser, error) {
	username := strings.TrimSpace(input.Username)
	if err := validateUsername(username); err != nil {
		return nil, err
	}
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		displayName = username
	}
	if utf8.RuneCountInString(displayName) > 64 {
		return nil, apperr.New(apperr.InvalidParams, "姓名长度不能超过64个字符")
	}
	if !validRole(input.Role) {
		return nil, apperr.New(apperr.InvalidParams, "角色不合法")
	}
	if err := validatePassword(input.Password); err != nil {
		return nil, err
	}
	existing, err := s.repo.GetUserByUsername(username)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if existing != nil {
		return nil, apperr.New(apperr.UsernameExists, "用户名已存在")
	}
	passwordHash, err := hashPassword(input.Password)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	user := &basemodel.SysUser{
		Username:           username,
		DisplayName:        displayName,
		PasswordHash:       passwordHash,
		Role:               input.Role,
		Status:             StatusEnabled,
		MustChangePassword: true,
	}
	if err := s.repo.CreateUser(user); err != nil {
		return nil, apperr.Internal(err)
	}
	s.RecordAudit(principal, "user_create", username, "role="+input.Role, clientIP)
	return user, nil
}

func (s *Service) SetUserStatus(principal *Principal, userID uint, enabled bool, clientIP string) error {
	target, err := s.repo.GetUserByID(userID)
	if err != nil {
		return apperr.Internal(err)
	}
	if target == nil {
		return apperr.New(apperr.UserNotFound, "用户不存在")
	}
	if !enabled && principal != nil && principal.User != nil && target.ID == principal.User.ID {
		return apperr.New(apperr.InvalidParams, "不能停用自己的账号")
	}
	status := StatusDisabled
	action := "user_disable"
	if enabled {
		status = StatusEnabled
		action = "user_enable"
	}
	if err := s.repo.UpdateUser(userID, map[string]interface{}{
		"status":          status,
		"failed_attempts": 0,
		"locked_until":    nil,
	}); err != nil {
		return apperr.Internal(err)
	}
	if !enabled {
		if err := s.repo.DeleteSessionsByUserID(userID); err != nil {
			return apperr.Internal(err)
		}
	}
	s.RecordAudit(principal, action, target.Username, "", clientIP)
	return nil
}

func (s *Service) ResetPassword(principal *Principal, userID uint, newPassword, clientIP string) error {
	target, err := s.repo.GetUserByID(userID)
	if err != nil {
		return apperr.Internal(err)
	}
	if target == nil {
		return apperr.New(apperr.UserNotFound, "用户不存在")
	}
	if principal != nil && principal.User != nil && target.ID == principal.User.ID {
		return apperr.New(apperr.InvalidParams, "不能重置自己的密码，请使用修改密码")
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	passwordHash, err := hashPassword(newPassword)
	if err != nil {
		return apperr.Internal(err)
	}
	if err := s.repo.UpdateUser(userID, map[string]interface{}{
		"password_hash":        passwordHash,
		"must_change_password": true,
		"failed_attempts":      0,
		"locked_until":         nil,
	}); err != nil {
		return apperr.Internal(err)
	}
	if err := s.repo.DeleteSessionsByUserID(userID); err != nil {
		return apperr.Internal(err)
	}
	s.RecordAudit(principal, "user_reset_password", target.Username, "", clientIP)
	return nil
}
