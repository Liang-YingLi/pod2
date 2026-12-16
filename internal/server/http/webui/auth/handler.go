package authhttp

import (
	"github.com/gin-gonic/gin"

	webauth "pod2/internal/biz/webui/auth"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/auth/dto"
	"pod2/internal/server/http/webui/auth/vo"
	"pod2/middleware"
)

type Handler struct {
	service *webauth.Service
}

func NewHandler(service *webauth.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Login(c *gin.Context) (*vo.LoginVO, error) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}
	result, err := h.service.Login(req.Username, req.Password, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		return nil, err
	}
	return &vo.LoginVO{
		Token:              result.Token,
		ExpiresAt:          result.ExpiresAt,
		MustChangePassword: result.MustChangePassword,
		User:               vo.NewUserVO(result.User),
	}, nil
}

func (h *Handler) Profile(c *gin.Context) (*vo.UserVO, error) {
	principal, err := currentPrincipal(c)
	if err != nil {
		return nil, err
	}
	return vo.NewUserVO(principal.User), nil
}

func (h *Handler) Logout(c *gin.Context) (*vo.Empty, error) {
	principal, err := currentPrincipal(c)
	if err != nil {
		return nil, err
	}
	if err := h.service.Logout(principal, c.ClientIP()); err != nil {
		return nil, err
	}
	return nil, nil
}

func (h *Handler) ChangePassword(c *gin.Context) (*vo.Empty, error) {
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}
	principal, err := currentPrincipal(c)
	if err != nil {
		return nil, err
	}
	if err := h.service.ChangePassword(principal, req.OldPassword, req.NewPassword, c.ClientIP()); err != nil {
		return nil, err
	}
	return nil, nil
}

func (h *Handler) ListUsers(c *gin.Context) ([]*vo.UserVO, error) {
	users, err := h.service.ListUsers(c.Query("keyword"))
	if err != nil {
		return nil, err
	}
	var userVOList []*vo.UserVO
	for i := range users {
		userVOList = append(userVOList, vo.NewUserVO(&users[i]))
	}
	return userVOList, nil
}

func (h *Handler) CreateUser(c *gin.Context) (*vo.UserVO, error) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}
	principal, err := currentPrincipal(c)
	if err != nil {
		return nil, err
	}
	user, err := h.service.CreateUser(principal, webauth.CreateUserInput{
		Username:    req.Username,
		DisplayName: req.DisplayName,
		Role:        req.Role,
		Password:    req.Password,
	}, c.ClientIP())
	if err != nil {
		return nil, err
	}
	return vo.NewUserVO(user), nil
}

func (h *Handler) DisableUser(c *gin.Context) (*vo.Empty, error) {
	return h.setUserStatus(c, false)
}

func (h *Handler) EnableUser(c *gin.Context) (*vo.Empty, error) {
	return h.setUserStatus(c, true)
}

func (h *Handler) setUserStatus(c *gin.Context, enabled bool) (*vo.Empty, error) {
	var req dto.UserIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}
	principal, err := currentPrincipal(c)
	if err != nil {
		return nil, err
	}
	if err := h.service.SetUserStatus(principal, req.UserID, enabled, c.ClientIP()); err != nil {
		return nil, err
	}
	return nil, nil
}

func (h *Handler) ResetPassword(c *gin.Context) (*vo.Empty, error) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}
	principal, err := currentPrincipal(c)
	if err != nil {
		return nil, err
	}
	if err := h.service.ResetPassword(principal, req.UserID, req.NewPassword, c.ClientIP()); err != nil {
		return nil, err
	}
	return nil, nil
}

func currentPrincipal(c *gin.Context) (*webauth.Principal, error) {
	principal := middleware.CurrentPrincipal(c)
	if principal == nil {
		return nil, apperr.New(apperr.Unauthorized, "未登录或登录已过期")
	}
	return principal, nil
}
