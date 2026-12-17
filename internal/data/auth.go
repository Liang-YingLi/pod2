package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	redislib "github.com/go-redis/redis/v8"
	"gorm.io/gorm"

	webauth "pod2/internal/biz/webui/auth"
	"pod2/internal/model/basemodel"
)

const (
	authRedisPrefix   = "pod2:auth:"
	authJtiPrefix     = authRedisPrefix + "jti:"
	authUserJtiPrefix = authRedisPrefix + "user:"
)

const createSessionScript = `
local setKey = KEYS[1]
local jtiKey = KEYS[2]
local jti = ARGV[1]
local payload = ARGV[2]
local ttl = tonumber(ARGV[3])
local prefix = ARGV[4]

local members = redis.call('SMEMBERS', setKey)
for _, member in ipairs(members) do
    if redis.call('EXISTS', prefix .. member) == 0 then
        redis.call('SREM', setKey, member)
    end
end

redis.call('SET', jtiKey, payload, 'EX', ttl)
redis.call('SADD', setKey, jti)
redis.call('EXPIRE', setKey, ttl)
return 1
`

const deleteUserSessionsScript = `
local setKey = KEYS[1]
local prefix = ARGV[1]
local members = redis.call('SMEMBERS', setKey)
for _, jti in ipairs(members) do
    redis.call('DEL', prefix .. jti)
end
redis.call('DEL', setKey)
return #members
`

type authRepo struct {
	db    *gorm.DB
	redis *redislib.Client
}

func NewAuthRepo(db *gorm.DB, redisClient *redislib.Client) webauth.Repository {
	return &authRepo{db: db, redis: redisClient}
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

func (r *authRepo) CreateSession(session *webauth.SessionInfo) error {
	payload, err := json.Marshal(session)
	if err != nil {
		return err
	}
	ttl := int64(session.ExpiresAt.Sub(time.Now()).Seconds())
	if ttl <= 0 {
		return fmt.Errorf("session already expired")
	}
	setKey := authUserJtiKey(session.UserID)
	jtiKey := authJtiPrefix + session.JTI
	if err := r.redis.Eval(
		context.Background(),
		createSessionScript,
		[]string{setKey, jtiKey},
		session.JTI,
		string(payload),
		ttl,
		authJtiPrefix,
	).Err(); err != nil {
		return err
	}
	return nil
}

func (r *authRepo) GetSession(jti string) (*webauth.SessionInfo, error) {
	raw, err := r.redis.Get(context.Background(), authJtiPrefix+jti).Result()
	if errors.Is(err, redislib.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var session webauth.SessionInfo
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *authRepo) DeleteUserSessions(userID uint) error {
	setKey := authUserJtiKey(userID)
	if err := r.redis.Eval(
		context.Background(),
		deleteUserSessionsScript,
		[]string{setKey},
		authJtiPrefix,
	).Err(); err != nil {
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

func authUserJtiKey(userID uint) string {
	return fmt.Sprintf("%s%d:jtis", authUserJtiPrefix, userID)
}
