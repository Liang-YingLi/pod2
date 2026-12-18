package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/metrics"
	"pod2/internal/pkg/requestid"
	"pod2/log"
)

// RequestLog 为请求设置链路ID，记录访问日志和接口监控指标。
func RequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := requestid.Normalize(c.GetHeader(requestid.Header))
		c.Writer.Header().Set(requestid.Header, id)
		c.Request = c.Request.WithContext(requestid.WithContext(c.Request.Context(), id))

		start := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		elapsed := time.Since(start)
		status := c.Writer.Status()
		metrics.ObserveHTTP(route, c.Request.Method, status, elapsed)

		msg := fmt.Sprintf("ACCESS | request_id=%s method=%s route=%s path=%s status=%d latency=%s client_ip=%s",
			id, c.Request.Method, route, c.Request.URL.Path, status, elapsed, c.ClientIP())
		switch {
		case status >= 500:
			log.WebLogger.Error(msg)
		case status >= 400:
			log.WebLogger.Warn(msg)
		default:
			log.WebLogger.Info(msg)
		}
	}
}
