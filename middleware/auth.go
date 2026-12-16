package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	webauth "pod2/internal/biz/webui/auth"
	"pod2/internal/pkg/apperr"
	"pod2/internal/pkg/httpresp"
)

const principalKey = "authPrincipal"

func RequireAuth(service *webauth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c.GetHeader("Authorization"))
		if token == "" {
			httpresp.Error(c, httpresp.ReqCode(c), apperr.New(apperr.Unauthorized, "未登录或登录已过期"))
			c.Abort()
			return
		}
		principal, err := service.Authenticate(token)
		if err != nil {
			httpresp.Error(c, httpresp.ReqCode(c), err)
			c.Abort()
			return
		}
		c.Set(principalKey, principal)
		if principal.User.MustChangePassword && !passwordChangeAllowed(c.FullPath()) {
			httpresp.Error(c, httpresp.ReqCode(c), apperr.New(apperr.PasswordChangeRequired, "首次登录或密码被重置，请先修改密码"))
			c.Abort()
			return
		}
		c.Next()
	}
}

func CurrentPrincipal(c *gin.Context) *webauth.Principal {
	value, exists := c.Get(principalKey)
	if !exists {
		return nil
	}
	principal, _ := value.(*webauth.Principal)
	return principal
}

func RequireAnyRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal := CurrentPrincipal(c)
		if principal == nil {
			httpresp.Error(c, httpresp.ReqCode(c), apperr.New(apperr.Unauthorized, "未登录或登录已过期"))
			c.Abort()
			return
		}
		for _, role := range roles {
			if principal.User.Role == role {
				c.Next()
				return
			}
		}
		httpresp.Error(c, httpresp.ReqCode(c), apperr.New(apperr.Forbidden, "无权限执行该操作"))
		c.Abort()
	}
}

func AuditWebUIMutation(service *webauth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || shouldSkipAudit(c.FullPath()) {
			c.Next()
			return
		}
		c.Next()
		principal := CurrentPrincipal(c)
		if principal == nil {
			return
		}
		service.RecordAudit(principal, "webui_write", c.FullPath(), fmt.Sprintf("%s %d", c.Request.Method, c.Writer.Status()), c.ClientIP())
	}
}

func bearerToken(header string) string {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}

func passwordChangeAllowed(path string) bool {
	switch path {
	case "/api/v1/webUI/auth/profile", "/api/v1/webUI/auth/logout", "/api/v1/webUI/auth/changePassword":
		return true
	default:
		return false
	}
}

func shouldSkipAudit(path string) bool {
	return strings.HasPrefix(path, "/api/v1/webUI/auth/") || strings.HasPrefix(path, "/api/v1/webUI/user/")
}
