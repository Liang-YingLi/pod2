package vo

import (
	"time"

	"pod2/internal/model/basemodel"
)

type Empty struct{}

type LoginVO struct {
	Token              string    `json:"token"`
	ExpiresAt          time.Time `json:"expiresAt"`
	MustChangePassword bool      `json:"mustChangePassword"`
	User               *UserVO   `json:"user"`
}

type UserVO struct {
	ID                 uint       `json:"id"`
	Username           string     `json:"username"`
	DisplayName        string     `json:"displayName"`
	Role               string     `json:"role"`
	Status             string     `json:"status"`
	MustChangePassword bool       `json:"mustChangePassword"`
	LockedUntil        *time.Time `json:"lockedUntil,omitempty"`
	LastLoginTime      *time.Time `json:"lastLoginTime,omitempty"`
	CreateTime         time.Time  `json:"createTime"`
	UpdateTime         time.Time  `json:"updateTime"`
}

func NewUserVO(user *basemodel.SysUser) *UserVO {
	if user == nil {
		return nil
	}
	return &UserVO{
		ID:                 user.ID,
		Username:           user.Username,
		DisplayName:        user.DisplayName,
		Role:               user.Role,
		Status:             user.Status,
		MustChangePassword: user.MustChangePassword,
		LockedUntil:        user.LockedUntil,
		LastLoginTime:      user.LastLoginTime,
		CreateTime:         user.CreateTime,
		UpdateTime:         user.UpdateTime,
	}
}
