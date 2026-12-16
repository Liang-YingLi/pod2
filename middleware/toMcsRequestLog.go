package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/httpresp"
	"pod2/log"
)

// 记录请求至本服务的请求路径和参数
func ToMcsRequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet {
			query := c.Request.URL.Query()
			log.WebLogger.Infof("%v: %v \nrequest param: %+v \n", c.Request.Method, c.Request.URL.Path, query)
		}

		if c.Request.Method == http.MethodPost {
			requestParam, err := io.ReadAll(c.Request.Body)
			if err != nil {
				log.WebLogger.Errorf("io.ReadAll(c.Request.Body) err: %v \n", err)
			}

			if strings.HasPrefix(c.Request.URL.Path, "/api/v1/webUI/") {
				var meta struct {
					ReqCode string `json:"reqCode"`
				}
				if err := json.Unmarshal(requestParam, &meta); err == nil {
					httpresp.SetReqCode(c, meta.ReqCode)
				}
			}

			// 除了心跳和含密码的接口，其他都记录
			sensitivePath := strings.HasPrefix(c.Request.URL.Path, "/api/v1/webUI/auth/") || strings.HasPrefix(c.Request.URL.Path, "/api/v1/webUI/user/")
			if !sensitivePath && c.Request.URL.Path != "/api/v1/mcs/notify/midwareHeartbeat" && c.Request.URL.Path != "/api/v1/mcs/notify/deviceHeartbeat" {
				log.WebLogger.Infof("%v: %v \nrequest param: %v \n", c.Request.Method, c.Request.URL.Path, string(requestParam[0:]))
			}

			c.Request.Body = io.NopCloser(bytes.NewReader(requestParam))
		}

		c.Next()
	}
}
