package controller

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
)

type updateFALocationRequest struct { //限制任务类型的最大任务数量
	ReqCode    string `json:"reqCode"`
	ReqTime    string `json:"reqTime"`
	FAType     string `json:"FAType"`
	FALocation string `json:"FALocation"`
}

func (d *DeviceController) UpdateFALocation(c *gin.Context) {
	var requestParam updateFALocationRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	switch requestParam.FAType {
	case "FALocation1":
		err := basedao.NewRepairAreaDao().UpdateRepairLocationByID(1, requestParam.FALocation)
		if err != nil {
			fmt.Println("Error getting TimeLimit:", err)
			return
		}
	case "FALocation2":
		err := basedao.NewRepairAreaDao().UpdateRepairLocationByID(2, requestParam.FALocation)
		if err != nil {
			fmt.Println("Error getting TimeLimit:", err)
			return
		}
	default:
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "LimitType Error"})
		return // 如果 typeID 无效，返回错误
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": requestParam.ReqCode,
		"code":    "0",
		"message": "success",
		"data":    "",
	})
}
