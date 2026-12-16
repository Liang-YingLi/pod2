package taskhttp

import (
	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/task/dto"
	"pod2/internal/server/http/webui/task/vo"
)

func (h *Handler) ResetMainTask(c *gin.Context) (string, any, error) {
	var requestParam dto.ResetMainTaskRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	if err := h.uc.ResetMainTask(requestParam.MainTaskID); err != nil {
		return requestParam.ReqCode, nil, err
	}

	return requestParam.ReqCode, "", nil
}

func (h *Handler) GetTimeLimit(c *gin.Context) (string, any, error) {
	timeLimit, err := h.uc.GetTimeLimit()
	if err != nil {
		return c.Query("reqCode"), nil, err
	}

	return c.Query("reqCode"), vo.TimeLimitResponse{
		TimeLimitForAgvMoving:        timeLimit.TimeLimitForAgvMoving,
		TimeLimitForDocking:          timeLimit.TimeLimitForDocking,
		TimeLimitForRawAndDispatched: timeLimit.TimeLimitForRawAndDispatched,
		TimeLimitForAGVRecover:       timeLimit.TimeLimitForAGVRecover,
	}, nil
}

func (h *Handler) UpdateTimeLimit(c *gin.Context) (string, any, error) {
	var requestParam dto.UpdateTimeLimitRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	if err := h.uc.UpdateTimeLimit(requestParam.LimitType, requestParam.LimitTime); err != nil {
		return requestParam.ReqCode, nil, err
	}

	return requestParam.ReqCode, "", nil
}
