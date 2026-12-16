package auth

import (
	"time"

	"pod2/internal/model/basemodel"
)

const (
	RoleViewer   = "viewer"
	RoleOperator = "operator"
	RoleAdmin    = "admin"
)

const (
	StatusEnabled  = "enabled"
	StatusDisabled = "disabled"
)

type Repository interface {
	CountUsers() (int64, error)
	CreateUser(user *basemodel.SysUser) error
	GetUserByID(id uint) (*basemodel.SysUser, error)
	GetUserByUsername(username string) (*basemodel.SysUser, error)
	ListUsers(keyword string) ([]basemodel.SysUser, error)
	UpdateUser(id uint, fields map[string]interface{}) error

	CreateSession(session *basemodel.SysSession) error
	GetSessionByTokenHash(tokenHash string) (*basemodel.SysSession, error)
	DeleteSessionByID(id uint) error
	DeleteSessionsByUserID(userID uint) error
	DeleteUserSessionsExcept(userID uint, exceptSessionID uint) error
	DeleteExpiredSessions(now time.Time) error

	CreateAuditLog(entry *basemodel.SysAuditLog) error
}
