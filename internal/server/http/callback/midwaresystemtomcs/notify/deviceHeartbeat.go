package notify

import (
	"fmt"
	"net/http"
	"time"

	"pod2/internal/server/http/callback/midwaresystemtomcs/notify/dto"

	"github.com/gin-gonic/gin"

	"pod2/global"
	"pod2/internal/biz/taskhandler"
	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/httpresp"
	"pod2/log"
)

// DeviceHeartbeat PLC(roller)通讯中断,断线就发这支API
func (svc *Handler) DeviceHeartbeat(c *gin.Context) {
	var deviceHeartbeatDTO dto.DeviceHeartbeatDTO
	if err := c.ShouldBindJSON(&deviceHeartbeatDTO); err != nil {
		log.Logger.Errorf("Parameter error for DeviceOffline:%v", err)
		httpresp.Failure(c, http.StatusBadRequest, "参数解析错误: "+err.Error())
		return
	}

	switch deviceHeartbeatDTO.DeviceType {
	case "01": // roller
		// 设为在线状态
		var roller basemodel.Roller
		roller.PlcNetStatus = global.Online
		roller.RollerID = deviceHeartbeatDTO.DeviceID
		if err := svc.rollerRepo.UpdateRollerTODB(roller); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the roller - PLC. %s", err.Error())
		}

		if len(deviceHeartbeatDTO.DeviceType) != 2 || len(deviceHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("The length of the device ID value and the device type value needs to be 2.err：%+v", deviceHeartbeatDTO)
			httpresp.Failure(c, http.StatusBadRequest, "设备类型或设备编号长度错误")
			return
		}

		deviceTypeAndName := fmt.Sprintf("%v%v", deviceHeartbeatDTO.DeviceType, deviceHeartbeatDTO.DeviceID)
		taskhandler.DeviceHeartbeatMap.Store(deviceTypeAndName, time.Now())
	case "02": // buffer
		// 设为在线状态
		var buffer basemodel.Buffer
		buffer.PlcNetStatus = global.Online
		buffer.BufferID = deviceHeartbeatDTO.DeviceID
		if err := svc.bufferRepo.UpdateBufferStatus(buffer); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the buffer-PLC.%s", err.Error())
		}

		if len(deviceHeartbeatDTO.DeviceType) != 2 || len(deviceHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("The length of the device ID value and the device type value needs to be 2，err：%+v", deviceHeartbeatDTO)
			httpresp.Failure(c, http.StatusBadRequest, "设备类型或设备编号长度错误")
			return
		}

		deviceTypeAndName := fmt.Sprintf("%v%v", deviceHeartbeatDTO.DeviceType, deviceHeartbeatDTO.DeviceID)
		taskhandler.DeviceHeartbeatMap.Store(deviceTypeAndName, time.Now())
	case "03": // lifter
		// 设为在线状态
		var lifter basemodel.Lifter
		lifter.PlcNetStatus = global.Online
		lifter.LifterID = deviceHeartbeatDTO.DeviceID
		if err := svc.lifterRepo.UpdateLifterStatusByLifterID(lifter); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the lifter. %s", err.Error())
		}

		if len(deviceHeartbeatDTO.DeviceType) != 2 || len(deviceHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("Failed to update the heartbeat of the lifter.err：%+v", deviceHeartbeatDTO)
			httpresp.Failure(c, http.StatusBadRequest, "设备类型或设备编号长度错误")
			return
		}

		deviceTypeAndName := fmt.Sprintf("%v%v", deviceHeartbeatDTO.DeviceType, deviceHeartbeatDTO.DeviceID)
		taskhandler.DeviceHeartbeatMap.Store(deviceTypeAndName, time.Now())
	}

	httpresp.Success(c, map[string]string{
		"readAliveCount": deviceHeartbeatDTO.ReadAliveCount,
	})
}
