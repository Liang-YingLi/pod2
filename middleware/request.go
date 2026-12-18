package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/requestid"
	"pod2/log"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := requestid.Normalize(c.GetHeader(requestid.Header))
		c.Writer.Header().Set(requestid.Header, id)
		c.Request = c.Request.WithContext(requestid.WithContext(c.Request.Context(), id))
		c.Next()
	}
}

func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := c.Writer.Status()
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		msg := fmt.Sprintf("ACCESS | request_id=%s method=%s route=%s path=%s status=%d latency=%s client_ip=%s",
			requestid.FromContext(c.Request.Context()), c.Request.Method, route, c.Request.URL.Path,
			status, time.Since(start), c.ClientIP())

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
