package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
)

type updateRollerProductTypeRequest struct {
	ReqCode      string `json:"reqCode"`
	ReqTime      string `json:"reqTime"`
	RollerID     string `json:"rollerId"`
	MaterialType string `json:"materialType"`
}

func (d *DeviceController) UpdateRollerProductType(c *gin.Context) {
	var requestParam updateRollerProductTypeRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var materialType int8
	if requestParam.MaterialType == "Vulcan" {
		materialType = 1
	} else if requestParam.MaterialType == "Umbriel" {
		materialType = 2
	}

	if err := basedao.NewRollerDao().UpdateMaterialTypeByID(requestParam.RollerID, materialType); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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
