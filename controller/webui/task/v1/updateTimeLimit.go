package v1

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
)

type updateTimeLimitRequest struct { //限制任务类型的最大任务数量
	ReqCode   string `json:"reqCode"`
	ReqTime   string `json:"reqTime"`
	LimitType string `json:"limitType"`
	LimitTime string `json:"limitTime"`
}

func (t *TaskController) UpdateTimeLimit(c *gin.Context) {
	var requestParam updateTimeLimitRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	switch requestParam.LimitType {
	case "1":
		requestParam.LimitType = "TimeLimitForAgvMoving"
	case "2":
		requestParam.LimitType = "TimeLimitForDocking"
	case "3":
		requestParam.LimitType = "TimeLimitForRawAndDispatched"
	case "4":
		requestParam.LimitType = "TimeLimitForAGVRecover"
	default:
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "LimitType Error"})
		return // 如果 typeID 无效，返回错误
	}

	err := basedao.NewTimeLimitDao().UpdateTimeLimit(requestParam.LimitType, requestParam.LimitTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error})
		return
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": requestParam.ReqCode,
		"code":    "0",
		"message": "success",
		"data":    "",
	})
}
