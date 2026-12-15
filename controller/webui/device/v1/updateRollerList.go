package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/db/model/basemodel"
	"pod2/log"
	"strconv"
)

type updateRollerListRequest struct {
	ReqCode      string `json:"reqCode"`
	ReqTime      string `json:"reqTime"`
	RollerID     string `json:"rollerId"`
	EnableStatus string `json:"enableStatus"`
}

func (d *DeviceController) UpdateRollerList(c *gin.Context) {
	var requestParam updateRollerListRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	enableStatus, _ := strconv.Atoi(requestParam.EnableStatus)
	var roller = basemodel.Roller{
		RollerID:     requestParam.RollerID,
		EnableStatus: int32(enableStatus),
	}

	if err := d.Service.UpdateRollerList(&roller); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	rollers, _ := basedao.NewRollerDao().GetRollerByRollerID(roller.RollerID)
	if roller.EnableStatus == 1 {
		agv, _ := basedao.NewAgvDao().GetAgvByAgvID(rollers.BindAgvID)
		agv.CurrentPosition = "123456DD654321"
		if err := basedao.NewAgvDao().UpdateAgvStatus(agv); err != nil {
			log.Logger.Errorf(" reset the current position of the AGV error!")
		}

	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": requestParam.ReqCode,
		"code":    "0",
		"message": "success",
		"data":    "",
	})
}
