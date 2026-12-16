package taskhttp

import (
	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/task/dto"
	"pod2/internal/server/http/webui/task/vo"
)

func (h *Handler) ResetMainTask(c *gin.Context) (string, error) {
	var requestParam dto.ResetMainTaskRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return "", apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	if err := h.uc.ResetMainTask(requestParam.MainTaskID); err != nil {
		return "", err
	}

	return "", nil
}

func (h *Handler) GetTimeLimit(c *gin.Context) (*vo.TimeLimitResponse, error) {
	timeLimit, err := h.uc.GetTimeLimit()
	if err != nil {
		return nil, err
	}

	return &vo.TimeLimitResponse{
		TimeLimitForAgvMoving:        timeLimit.TimeLimitForAgvMoving,
		TimeLimitForDocking:          timeLimit.TimeLimitForDocking,
		TimeLimitForRawAndDispatched: timeLimit.TimeLimitForRawAndDispatched,
		TimeLimitForAGVRecover:       timeLimit.TimeLimitForAGVRecover,
	}, nil
}

func (h *Handler) UpdateTimeLimit(c *gin.Context) (string, error) {
	var requestParam dto.UpdateTimeLimitRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return "", apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	if err := h.uc.UpdateTimeLimit(requestParam.LimitType, requestParam.LimitTime); err != nil {
		return "", err
	}

	return "", nil
}
