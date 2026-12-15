package notify

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/db/model/basemodel"
	"pod2/global"
	"pod2/log"
	"pod2/service/taskhandler"
	"time"
)

type DeviceHeartbeatDTO struct {
	ReqCode        string `json:"reqCode"`
	ReqTime        string `json:"reqTime"`
	DeviceType     string `json:"deviceType"`
	DeviceID       string `json:"deviceId"`
	ReadAliveCount string `json:"readAliveCount"`
}

// DeviceHeartbeat PLC(roller)通讯中断,断线就发这支API
func DeviceHeartbeat(c *gin.Context) {
	var deviceHeartbeatDTO DeviceHeartbeatDTO
	if err := c.ShouldBindJSON(&deviceHeartbeatDTO); err != nil {
		log.Logger.Errorf("Parameter error for DeviceOffline:%v", err)
		return
	}

	switch deviceHeartbeatDTO.DeviceType {
	case "01": // roller
		// 设为在线状态
		var roller basemodel.Roller
		roller.PlcNetStatus = global.Online
		roller.RollerID = deviceHeartbeatDTO.DeviceID
		if err := basedao.NewRollerDao().UpdateRollerTODB(roller); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the roller - PLC. %s", err.Error())
		}

		if len(deviceHeartbeatDTO.DeviceType) != 2 || len(deviceHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("The length of the device ID value and the device type value needs to be 2.err：%+v", deviceHeartbeatDTO)
			return
		}

		deviceTypeAndName := fmt.Sprintf("%v%v", deviceHeartbeatDTO.DeviceType, deviceHeartbeatDTO.DeviceID)
		taskhandler.DeviceHeartbeatMap.Store(deviceTypeAndName, time.Now())
	case "02": // buffer
		// 设为在线状态
		var buffer basemodel.Buffer
		buffer.PlcNetStatus = global.Online
		buffer.BufferID = deviceHeartbeatDTO.DeviceID
		if err := basedao.NewBufferDao().UpdateBufferStatus(buffer); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the buffer-PLC.%s", err.Error())
		}

		if len(deviceHeartbeatDTO.DeviceType) != 2 || len(deviceHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("The length of the device ID value and the device type value needs to be 2，err：%+v", deviceHeartbeatDTO)
			return
		}

		deviceTypeAndName := fmt.Sprintf("%v%v", deviceHeartbeatDTO.DeviceType, deviceHeartbeatDTO.DeviceID)
		taskhandler.DeviceHeartbeatMap.Store(deviceTypeAndName, time.Now())
	case "03": // lifter
		// 设为在线状态
		var lifter basemodel.Lifter
		lifter.PlcNetStatus = global.Online
		lifter.LifterID = deviceHeartbeatDTO.DeviceID
		if err := basedao.NewLifterDao().UpdateLifterStatusByLifterID(lifter); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the lifter. %s", err.Error())
		}

		if len(deviceHeartbeatDTO.DeviceType) != 2 || len(deviceHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("Failed to update the heartbeat of the lifter.err：%+v", deviceHeartbeatDTO)
			return
		}

		deviceTypeAndName := fmt.Sprintf("%v%v", deviceHeartbeatDTO.DeviceType, deviceHeartbeatDTO.DeviceID)
		taskhandler.DeviceHeartbeatMap.Store(deviceTypeAndName, time.Now())
	}

	c.JSON(http.StatusOK, gin.H{
		"reqCode": deviceHeartbeatDTO.ReqCode,
		"code":    "0",
		"message": "success",
		"data": map[string]string{
			"readAliveCount": deviceHeartbeatDTO.ReadAliveCount,
		},
	})
}
