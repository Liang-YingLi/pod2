// Package httpresp encodes the shared HTTP response envelope.
package httpresp

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/apperr"
	"pod2/internal/pkg/requestid"
	"pod2/log"
)

type Response struct {
	Code    string `json:"code"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Success writes a successful response for WebUI and callback APIs.
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code:    "0",
		Message: "success",
		Data:    data,
	})
}

// Failure writes a callback-style failed response.
func Failure(c *gin.Context, httpStatus int, message string) {
	c.JSON(httpStatus, Response{
		Code:    "-1",
		Message: message,
	})
}

func Error(c *gin.Context, err error) {
	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		appErr = apperr.Internal(err)
	}

	if appErr.Cause != nil {
		log.WebLogger.Errorf("request_id=%s code=%d reason=%s path=%s error=%v",
			requestid.FromContext(c.Request.Context()), appErr.Code, appErr.Reason, c.FullPath(), appErr.Cause)
	}

	c.JSON(appErr.HTTPStatus, Response{
		Code:    strconv.Itoa(appErr.Code),
		Reason:  appErr.Reason,
		Message: appErr.Message,
	})
}

// Handle wraps a WebUI handler and writes the shared response envelope.
func Handle[T any](handler func(c *gin.Context) (T, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := handler(c)
		if err != nil {
			Error(c, err)
			return
		}
		Success(c, data)
	}
}
