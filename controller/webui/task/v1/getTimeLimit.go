package v1

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/log"
)

func (t *TaskController) GetTimeLimit(c *gin.Context) {

	timeLimit, err := basedao.NewTimeLimitDao().GetTimeLimit()
	if err != nil {
		log.Logger.Errorf("Error getting TimeLimit: %v", err)
		return
	}
	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": c.Query("reqCode"),
		"code":    "0",
		"message": "success",
		"data":    timeLimit,
	})
}
