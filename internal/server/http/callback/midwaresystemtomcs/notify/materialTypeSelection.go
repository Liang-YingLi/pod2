package notify

import (
	"net/http"

	"pod2/internal/server/http/callback/midwaresystemtomcs/notify/dto"

	"github.com/gin-gonic/gin"

	"pod2/log"
)

func (svc *Handler) MaterialTypeSelection(c *gin.Context) {
	var materialTypeSelectionDTO dto.MaterialTypeSelectionDTO
	if err := c.ShouldBindJSON(&materialTypeSelectionDTO); err != nil {
		log.Logger.Errorf("Parameter error of DeviceOffline.：%v", err)
		return
	}
	lifter, _ := svc.lifterRepo.GetLifterByLifterID(materialTypeSelectionDTO.DeviceID)
	portList := lifter.PortList
	for _, portID := range portList {
		port, _ := svc.portRepo.GetPortByPortID(portID)
		for i := range port.Floors {
			port.Floors[i].MaterialType = materialTypeSelectionDTO.MaterialType
		}
		if err := svc.portRepo.UpdatePortTODB(port); err != nil {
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
