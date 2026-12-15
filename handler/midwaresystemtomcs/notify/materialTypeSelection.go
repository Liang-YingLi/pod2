package notify

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/log"
)

type MaterialTypeSelectionDTO struct {
	ReqCode      string `json:"reqCode"`
	ReqTime      string `json:"reqTime"`
	DeviceID     string `json:"deviceId"`
	MaterialType string `json:"materialType"`
}

func MaterialTypeSelection(c *gin.Context) {
	var materialTypeSelectionDTO MaterialTypeSelectionDTO
	if err := c.ShouldBindJSON(&materialTypeSelectionDTO); err != nil {
		log.Logger.Errorf("Parameter error of DeviceOffline.：%v", err)
		return
	}
	lifter, _ := basedao.NewLifterDao().GetLifterByLifterID(materialTypeSelectionDTO.DeviceID)
	portList := lifter.PortList
	for _, portID := range portList {
		port, _ := basedao.NewPortDao().GetPortByPortID(portID)
		for i := range port.Floors {
			port.Floors[i].MaterialType = materialTypeSelectionDTO.MaterialType
		}
		if err := basedao.NewPortDao().UpdatePortTODB(port); err != nil {
			log.Logger.Errorf("Failed to update the material type in the Port table: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"reqCode": materialTypeSelectionDTO.ReqCode,
				"code":    "-1",
				"message": "Error:" + err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"reqCode": materialTypeSelectionDTO.ReqCode,
		"code":    "0",
		"message": "success",
		"data":    "",
	})
}
