package basemodel

import "time"

type SysUser struct {
	ID                 uint       `json:"id" gorm:"primaryKey"`
	Username           string     `json:"username" gorm:"column:username;size:64;uniqueIndex;not null"`
	DisplayName        string     `json:"displayName" gorm:"column:display_name;size:64;not null"`
	PasswordHash       string     `json:"-" gorm:"column:password_hash;size:255;not null"`
	Role               string     `json:"role" gorm:"column:role;size:16;not null"`
	Status             string     `json:"status" gorm:"column:status;size:16;not null"`
	MustChangePassword bool       `json:"mustChangePassword" gorm:"column:must_change_password;not null"`
	FailedAttempts     int        `json:"-" gorm:"column:failed_attempts;not null"`
	LockedUntil        *time.Time `json:"lockedUntil,omitempty" gorm:"column:locked_until"`
	LastLoginTime      *time.Time `json:"lastLoginTime,omitempty" gorm:"column:last_login_time"`
	CreateTime         time.Time  `json:"createTime" gorm:"column:create_time;default:current_timestamp"`
	UpdateTime         time.Time  `json:"updateTime" gorm:"column:update_time;default:current_timestamp on update current_timestamp"`
}

type SysSession struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"userId" gorm:"column:user_id;index;not null"`
	TokenHash  string    `json:"-" gorm:"column:token_hash;size:64;uniqueIndex;not null"`
	ExpiresAt  time.Time `json:"expiresAt" gorm:"column:expires_at;index;not null"`
	ClientIP   string    `json:"clientIp" gorm:"column:client_ip;size:64"`
	UserAgent  string    `json:"userAgent" gorm:"column:user_agent;size:255"`
	CreateTime time.Time `json:"createTime" gorm:"column:create_time"`
}

type SysAuditLog struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"userId" gorm:"column:user_id;index"`
	Username   string    `json:"username" gorm:"column:username;size:64;index"`
	Action     string    `json:"action" gorm:"column:action;size:64;index;not null"`
	Target     string    `json:"target" gorm:"column:target;size:255"`
	Detail     string    `json:"detail" gorm:"column:detail;size:512"`
	ClientIP   string    `json:"clientIp" gorm:"column:client_ip;size:64"`
	CreateTime time.Time `json:"createTime" gorm:"column:create_time;index"`
}
