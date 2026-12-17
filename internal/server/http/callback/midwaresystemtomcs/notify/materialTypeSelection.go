package notify

import (
	"net/http"

	"pod2/internal/server/http/callback/midwaresystemtomcs/notify/dto"

	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/httpresp"
	"pod2/log"
)

func (svc *Handler) MaterialTypeSelection(c *gin.Context) {
	var materialTypeSelectionDTO dto.MaterialTypeSelectionDTO
	if err := c.ShouldBindJSON(&materialTypeSelectionDTO); err != nil {
		log.Logger.Errorf("Parameter error of DeviceOffline.：%v", err)
		httpresp.Failure(c, http.StatusBadRequest, "参数解析错误: "+err.Error())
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
			httpresp.Failure(c, http.StatusInternalServerError, err.Error())
			return
		}
	}

	httpresp.Success(c, nil)
}
