package data

import (
	"errors"
	"time"

	"gorm.io/gorm"

	webauth "pod2/internal/biz/webui/auth"
	"pod2/internal/model/basemodel"
)

type authRepo struct {
	db *gorm.DB
}

func NewAuthRepo(db *gorm.DB) webauth.Repository {
	return &authRepo{db: db}
}

func (r *authRepo) CountUsers() (int64, error) {
	var count int64
	if err := r.db.Model(&basemodel.SysUser{}).Count(&count).Error; err != nil {
		return count, err
	}

	return count, nil
}

func (r *authRepo) CreateUser(user *basemodel.SysUser) error {
	if err := r.db.Create(user).Error; err != nil {
		return err
	}

	return nil
}

func (r *authRepo) GetUserByID(id uint) (*basemodel.SysUser, error) {
	return r.getUser("id = ?", id)
}

func (r *authRepo) GetUserByUsername(username string) (*basemodel.SysUser, error) {
	return r.getUser("username = ?", username)
}

func (r *authRepo) getUser(query string, arg interface{}) (*basemodel.SysUser, error) {
	var user basemodel.SysUser
	if err := r.db.Where(query, arg).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

func (r *authRepo) ListUsers(keyword string) ([]basemodel.SysUser, error) {
	var users []basemodel.SysUser
	query := r.db.Model(&basemodel.SysUser{}).Order("id ASC")
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("username LIKE ? OR display_name LIKE ?", like, like)
	}
	if err := query.Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

func (r *authRepo) UpdateUser(id uint, fields map[string]interface{}) error {
	if err := r.db.Model(&basemodel.SysUser{}).Where("id = ?", id).Updates(fields).Error; err != nil {
		return err
	}

	return nil
}

func (r *authRepo) CreateSession(session *basemodel.SysSession) error {
	if err := r.db.Create(session).Error; err != nil {
		return err
	}

	return nil
}

func (r *authRepo) GetSessionByTokenHash(tokenHash string) (*basemodel.SysSession, error) {
	var session basemodel.SysSession
	if err := r.db.Where("token_hash = ?", tokenHash).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &session, nil
}

func (r *authRepo) DeleteSessionByID(id uint) error {
	if err := r.db.Delete(&basemodel.SysSession{}, id).Error; err != nil {
		return err
	}

	return nil
}

func (r *authRepo) DeleteSessionsByUserID(userID uint) error {
	if err := r.db.Where("user_id = ?", userID).Delete(&basemodel.SysSession{}).Error; err != nil {
		return err
	}

	return nil
}

func (r *authRepo) DeleteUserSessionsExcept(userID uint, exceptSessionID uint) error {
	if err := r.db.Where("user_id = ? AND id <> ?", userID, exceptSessionID).Delete(&basemodel.SysSession{}).Error; err != nil {
		return err
	}

	return nil
}

func (r *authRepo) DeleteExpiredSessions(now time.Time) error {
	if err := r.db.Where("expires_at <= ?", now).Delete(&basemodel.SysSession{}).Error; err != nil {
		return err
	}

	return nil
}

func (r *authRepo) CreateAuditLog(entry *basemodel.SysAuditLog) error {
	if err := r.db.Create(entry).Error; err != nil {
		return err
	}

	return nil
}
