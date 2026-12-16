// Package httpresp encodes the shared HTTP response envelope.
package httpresp

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"pod2/internal/pkg/apperr"
	"pod2/log"
)

type Response struct {
	ReqCode string `json:"reqCode"`
	Code    string `json:"code"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func Success(c *gin.Context, reqCode string, data any) {
	c.JSON(http.StatusOK, Response{
		ReqCode: reqCode,
		Code:    "0",
		Message: "success",
		Data:    data,
	})
}

func Error(c *gin.Context, reqCode string, err error) {
	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		appErr = apperr.Internal(err)
	}

	if appErr.Cause != nil {
		log.WebLogger.WithFields(logrus.Fields{
			"code":    appErr.Code,
			"reason":  appErr.Reason,
			"reqCode": reqCode,
			"path":    c.FullPath(),
		}).Error(appErr.Cause)
	}

	c.JSON(appErr.HTTPStatus, Response{
		ReqCode: reqCode,
		Code:    strconv.Itoa(appErr.Code),
		Reason:  appErr.Reason,
		Message: appErr.Message,
		Data:    nil,
	})
}

// Handle wraps a WebUI handler and writes the shared response envelope.
func Handle(handler func(c *gin.Context) (reqCode string, data any, err error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqCode, data, err := handler(c)
		if err != nil {
			Error(c, reqCode, err)
			return
		}
		Success(c, reqCode, data)
	}
}
