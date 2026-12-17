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

// midware有心跳，则上报MCS。"每隔15内，若没上报该API，则midware不可用(另外写逻辑判断API)"【待实现】
func (svc *Handler) MidwareHeartbeat(c *gin.Context) {
	var midwareHeartbeatDTO dto.MidwareHeartbeatDTO
	if err := c.ShouldBindJSON(&midwareHeartbeatDTO); err != nil {
		log.Logger.Errorf("Failed to parse the request parameters of MidwareHeartbeat: %v", err)
		httpresp.Failure(c, http.StatusBadRequest, "参数解析错误: "+err.Error())
		return
	}

	switch midwareHeartbeatDTO.DeviceType {
	case "01": // roller
		var roller basemodel.Roller
		roller.MidWareNetStatus = global.Online // 设为在线状态
		roller.RollerID = midwareHeartbeatDTO.DeviceID
		if err := svc.rollerRepo.UpdateRollerTODB(roller); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the roller:%s", err.Error())
		}

		// 更新心跳时间
		if len(midwareHeartbeatDTO.DeviceType) != 2 || len(midwareHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("The length of the device ID value and the device type value needs to be 2，err：%+v", midwareHeartbeatDTO)
			httpresp.Failure(c, http.StatusBadRequest, "设备类型或设备编号长度错误")
			return
		}

		deviceTypeAndName := fmt.Sprintf("%v%v", midwareHeartbeatDTO.DeviceType, midwareHeartbeatDTO.DeviceID)
		taskhandler.MidwareHeartbeatMap.Store(deviceTypeAndName, time.Now())
	case "02": // buffer
		var buffer basemodel.Buffer
		buffer.MidWareNetStatus = global.Online // 设为在线状态
		buffer.BufferID = midwareHeartbeatDTO.DeviceID
		if err := svc.bufferRepo.UpdateBufferStatus(buffer); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the buffer: %s", err.Error())
		}

		if len(midwareHeartbeatDTO.DeviceType) != 2 || len(midwareHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("The length of both the device ID value and the device type value is required to be 2，err：%+v", midwareHeartbeatDTO)
			httpresp.Failure(c, http.StatusBadRequest, "设备类型或设备编号长度错误")
			return
		}

		// 更新心跳时间
		deviceTypeAndName := fmt.Sprintf("%v%v", midwareHeartbeatDTO.DeviceType, midwareHeartbeatDTO.DeviceID)
		taskhandler.MidwareHeartbeatMap.Store(deviceTypeAndName, time.Now())
	case "03": // lifter
		var lifter basemodel.Lifter
		lifter.MidWareNetStatus = global.Online // 设为在线状态
		lifter.LifterID = midwareHeartbeatDTO.DeviceID
		if err := svc.lifterRepo.UpdateLifterStatusByLifterID(lifter); err != nil {
			log.Logger.Errorf("Failed to update the heartbeat of the lifter. %s", err.Error())
		}

		if len(midwareHeartbeatDTO.DeviceType) != 2 || len(midwareHeartbeatDTO.DeviceID) != 2 {
			log.Logger.Errorf("The length of the device ID value and the device type value must be 2，err：%+v", midwareHeartbeatDTO)
			httpresp.Failure(c, http.StatusBadRequest, "设备类型或设备编号长度错误")
			return
		}

		// 更新心跳时间
		deviceTypeAndName := fmt.Sprintf("%v%v", midwareHeartbeatDTO.DeviceType, midwareHeartbeatDTO.DeviceID)
		taskhandler.MidwareHeartbeatMap.Store(deviceTypeAndName, time.Now())
	}

	httpresp.Success(c, nil)
}
