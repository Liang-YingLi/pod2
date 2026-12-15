package middleware

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"pod2/log"
)

// 记录请求至本服务的请求路径和参数
func ToMcsRequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet {
			query := c.Request.URL.Query()
			log.Logger.Infof("%v: %v \nrequest param: %+v \n", c.Request.Method, c.Request.URL.Path, query)
		}

		if c.Request.Method == http.MethodPost {
			requestParam, err := io.ReadAll(c.Request.Body)
			if err != nil {
				log.Logger.Errorf("io.ReadAll(c.Request.Body) err: %v \n", err)
			}

			// 除了心跳日志不记录，其他都记录
			if c.Request.URL.Path != "/api/v1/mcs/notify/midwareHeartbeat" && c.Request.URL.Path != "/api/v1/mcs/notify/deviceHeartbeat" {
				log.Logger.Infof("%v: %v \nrequest param: %v \n", c.Request.Method, c.Request.URL.Path, string(requestParam[0:]))
			}

			c.Request.Body = io.NopCloser(bytes.NewReader(requestParam))
		}

		c.Next()
	}
}
