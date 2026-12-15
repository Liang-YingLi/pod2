package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
)

// type FALocationRequest struct { //限制任务类型的最大任务数量
//
//		FAType     string `json:"FAType"`
//		FALocation string `json:"FALocation"`
//	}
type FALocationRequest struct { //限制任务类型的最大任务数量
	FALocation1 string `json:"FALocation1"`
	FALocation2 string `json:"FALocation2"`
}

func (d *DeviceController) GetFALocation(c *gin.Context) {

	fALocation, err := basedao.NewRepairAreaDao().GetAllRepairAreas()
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "IP is already in use by another device"})
		return
	}
	//faLocationRequests := []FALocationRequest{
	//	{
	//		FAType:     "FALocation1",
	//		FALocation: fALocation[0].RepairLocation,
	//	},
	//	{
	//		FAType:     "FALocation2",
	//		FALocation: fALocation[1].RepairLocation,
	//	},
	//}
	faLocationRequests := FALocationRequest{
		FALocation1: fALocation[0].RepairLocation,
		FALocation2: fALocation[1].RepairLocation,
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": c.Query("reqCode"),
		"code":    "0",
		"message": "success",
		"data":    faLocationRequests,
	})
}
