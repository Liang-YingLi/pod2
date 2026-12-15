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

type MidwareHeartbeatDTO struct {
	ReqCode    string `json:"reqCode"`
	ReqTime    string `json:"reqTime"`
	DeviceType string `json:"deviceType"`
	DeviceID   string `json:"deviceId"`
}

// midware有心跳，则上报MCS。"每隔15内，若没上报该API，则midware不可用(另外写逻辑判断API)"【待实现】
func MidwareHeartbeat(c *gin.Context) {
	var midwareHeartbeatDTO MidwareHeartbeatDTO
	if err := c.ShouldBindJSON(&midwareHeartbeatDTO); err != nil {
		log.Logger.Errorf("Failed to parse the request parameters of MidwareHeartbeat: %v", err)
		return
	}

	switch midwareHeartbeatDTO.DeviceType {
	case "01": // roller
		var roller basemodel.Roller
		roller.MidWareNetStatus = global.Online // 设为在线状态
		roller.RollerID = midwareHeartbeatDTO.DeviceID
		if err := basedao.NewRollerDao().UpdateRollerTODB(roller); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the roller:%s", err.Error())
		}

		// 更新心跳时间
		if len(midwareHeartbeatDTO.DeviceType) != 2 || len(midwareHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("The length of the device ID value and the device type value needs to be 2，err：%+v", midwareHeartbeatDTO)
			return
		}

		deviceTypeAndName := fmt.Sprintf("%v%v", midwareHeartbeatDTO.DeviceType, midwareHeartbeatDTO.DeviceID)
		taskhandler.MidwareHeartbeatMap.Store(deviceTypeAndName, time.Now())
	case "02": // buffer
		var buffer basemodel.Buffer
		buffer.MidWareNetStatus = global.Online // 设为在线状态
		buffer.BufferID = midwareHeartbeatDTO.DeviceID
		if err := basedao.NewBufferDao().UpdateBufferStatus(buffer); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the buffer: %s", err.Error())
		}

		if len(midwareHeartbeatDTO.DeviceType) != 2 || len(midwareHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("The length of both the device ID value and the device type value is required to be 2，err：%+v", midwareHeartbeatDTO)
			return
		}

		// 更新心跳时间
		deviceTypeAndName := fmt.Sprintf("%v%v", midwareHeartbeatDTO.DeviceType, midwareHeartbeatDTO.DeviceID)
		taskhandler.MidwareHeartbeatMap.Store(deviceTypeAndName, time.Now())
	case "03": // lifter
		var lifter basemodel.Lifter
		lifter.MidWareNetStatus = global.Online // 设为在线状态
		lifter.LifterID = midwareHeartbeatDTO.DeviceID
		if err := basedao.NewLifterDao().UpdateLifterStatusByLifterID(lifter); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the lifter. %s", err.Error())
		}

		if len(midwareHeartbeatDTO.DeviceType) != 2 || len(midwareHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("The length of the device ID value and the device type value must be 2，err：%+v", midwareHeartbeatDTO)
			return
		}

		// 更新心跳时间
		deviceTypeAndName := fmt.Sprintf("%v%v", midwareHeartbeatDTO.DeviceType, midwareHeartbeatDTO.DeviceID)
		taskhandler.MidwareHeartbeatMap.Store(deviceTypeAndName, time.Now())
	}

	c.JSON(http.StatusOK, gin.H{
		"reqCode": midwareHeartbeatDTO.ReqCode,
		"code":    "0",
		"message": "success",
	})
}
