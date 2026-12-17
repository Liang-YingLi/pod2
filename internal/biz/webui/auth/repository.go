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

	CreateSession(session *SessionInfo) error
	GetSession(jti string) (*SessionInfo, error)
	DeleteUserSessions(userID uint) error

	CreateAuditLog(entry *basemodel.SysAuditLog) error
}

type SessionInfo struct {
	JTI        string    `json:"jti"`
	UserID     uint      `json:"userId"`
	ExpiresAt  time.Time `json:"expiresAt"`
	ClientIP   string    `json:"clientIp,omitempty"`
	UserAgent  string    `json:"userAgent,omitempty"`
	CreateTime time.Time `json:"createTime"`
}
