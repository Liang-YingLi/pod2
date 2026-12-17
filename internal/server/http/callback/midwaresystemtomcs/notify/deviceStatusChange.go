package notify

import (
	"encoding/json"
	"net/http"
	"strconv"

	"pod2/internal/server/http/callback/midwaresystemtomcs/notify/dto"

	"github.com/gin-gonic/gin"

	"pod2/global"
	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/httpresp"
	"pod2/log"
)

func (svc *Handler) DeviceStatusChange(c *gin.Context) {
	var deviceStatusChangeDTO dto.DeviceStatusChangeDTO
	if err := c.ShouldBindJSON(&deviceStatusChangeDTO); err != nil {
		log.Logger.Errorf("Failed to parse the request parameters. %v", err)
		httpresp.Failure(c, http.StatusBadRequest, "参数解析错误: "+err.Error())
		return
	}

	switch deviceStatusChangeDTO.DeviceType {
	case "01": // roller
		param, marshalErr := json.Marshal(deviceStatusChangeDTO.Param)
		if marshalErr != nil {
			log.Logger.Errorf("json.Marshal(deviceStatusChangeDTO.Info) Error : %v", marshalErr)
		}

		var rollerStatus basemodel.RollerStatus
		if err := json.Unmarshal(param, &rollerStatus); err != nil {
			log.Logger.Errorf("json.Unmarshal(info, &rollerStatus) Error : %v", err)
		}

		rollerStatus.DeviceID = deviceStatusChangeDTO.DeviceID
		rollerStatus.DeviceType = deviceStatusChangeDTO.DeviceType
		//根据DeviceID查询当前记录是否存在，存在及更新，不存在即新增
		if err := svc.rollerStatusRepo.ExistRollerStatusByDeviceID(rollerStatus.DeviceID); err != nil {
			// 不存在需新增
			var oldStatus basemodel.RollerStatus
			if err := svc.recordRollerAlarmChanges(oldStatus, rollerStatus); err != nil {
				log.Logger.Errorf("record roller alarm changes failed: %v", err)
				httpresp.Failure(c, http.StatusInternalServerError, err.Error())
				return
			}
			if err := svc.rollerStatusRepo.CreateRollerStatus(rollerStatus); err != nil {
				log.Logger.Errorf("Failed to add a new RollerStatus : %v", err)
			}
			log.Logger.Infof("======== Successfully added a new RollerStatus! ======== ")
		} else { // 存在就更新
			// 先agv移动超时的报警场景中，解锁agv
			rollerStatusObj, _ := svc.rollerStatusRepo.GetByDeviceID(rollerStatus.DeviceID)
			if err := svc.recordRollerAlarmChanges(rollerStatusObj, rollerStatus); err != nil {
				log.Logger.Errorf("record roller alarm changes failed: %v", err)
				httpresp.Failure(c, http.StatusInternalServerError, err.Error())
				return
			}
			if rollerStatusObj.WriteWarningCode1 == "0000000000000010" && rollerStatus.WriteWarningCode1 == "0000000000000000" {
				roller, _ := svc.rollerRepo.GetRollerByRollerID(rollerStatus.DeviceID)
				agvObj, _ := svc.agvRepo.GetAgvByAgvID(roller.BindAgvID)
				agvObj.Lock = global.UNLOCK
				_ = svc.agvRepo.UpdateAgvStatus(agvObj)
			}

			if err := svc.rollerStatusRepo.UpdateRollerStatusToDB(rollerStatus); err != nil {
				log.Logger.Errorf("Failed to update the RollerStatus. %v", err)
			}
			log.Logger.Infof("======== Successfully updated the RollerTaskStatus! ======== ")
		}

		//更新Roller表中的状态
		roller, _ := svc.rollerRepo.GetRollerByRollerID(rollerStatus.DeviceID)

		usableStatus, _ := strconv.Atoi(rollerStatus.ReadUsableStatus)

		upperFloorInt64, _ := strconv.Atoi(rollerStatus.ReadProductStatus.UpperFloor)
		upperFloorInt32 := int32(upperFloorInt64)

		lowerFloorInt64, _ := strconv.Atoi(rollerStatus.ReadProductStatus.LowerFloor)
		lowerFloorInt32 := int32(lowerFloorInt64)

		// 如果roller上没有产品，则更新对应Floor为None
		if rollerStatus.ReadProductStatus.UpperFloor == "2" {
			for index := range roller.Floors {
				if roller.Floors[index].Floor == "2" {
					roller.Floors[index].TaskCall = global.TestNone
					roller.Floors[index].MaterialType = global.MaterialNone
				}
			}
		}
		if rollerStatus.ReadProductStatus.LowerFloor == "2" {
			for index := range roller.Floors {
				if roller.Floors[index].Floor == "1" {
					roller.Floors[index].TaskCall = global.TestNone
					roller.Floors[index].MaterialType = global.MaterialNone
				}
			}
		}

		roller.UpperFloor = &upperFloorInt32
		roller.LowerFloor = &lowerFloorInt32
		roller.UsableStatus = int8(usableStatus)

		if err := svc.rollerRepo.UpdateRollerTODB(roller); err != nil {
			log.Logger.Errorf("Failed to update the RollerStatus : %v", err)
		}
		log.Logger.Infof("======== Successfully updated the RollerTaskStatus! ======== ")
	case "02": // buffer
		param, err := json.Marshal(deviceStatusChangeDTO.Param)
		if err != nil {
			log.Logger.Errorf("json.Marshal(deviceStatusChangeDTO.Info) Error : %v", err)
		}

		var bufferStatus basemodel.BufferStatus
		if err := json.Unmarshal(param, &bufferStatus); err != nil {
			log.Logger.Errorf("json.Unmarshal(info, &bufferStatus) Error : %v", err)
		}
		log.Logger.Infof("bufferStatus parse = %v \n", bufferStatus)

		bufferStatus.DeviceID = deviceStatusChangeDTO.DeviceID
		bufferStatus.DeviceType = deviceStatusChangeDTO.DeviceType

		//根据DeviceID查询当前记录是否存在，存在及更新，不存在即新增
		if err := svc.bufferStatusRepo.ExistBufferStatusByDeviceID(bufferStatus.DeviceID); err != nil {
			// 不存在需新增
			var oldStatus basemodel.BufferStatus
			if err := svc.recordBufferAlarmChanges(oldStatus, bufferStatus); err != nil {
				log.Logger.Errorf("record buffer alarm changes failed: %v", err)
				httpresp.Failure(c, http.StatusInternalServerError, err.Error())
				return
			}
			if err := svc.bufferStatusRepo.CreateBufferStatus(bufferStatus); err != nil {
				log.Logger.Errorf("add BufferStatus table err : %v", err)
			}
			log.Logger.Infof("add BufferStatus table successful \n")
		} else {
			bufferStatusObj, _ := svc.bufferStatusRepo.GetByDeviceID(bufferStatus.DeviceID)
			if err := svc.recordBufferAlarmChanges(bufferStatusObj, bufferStatus); err != nil {
				log.Logger.Errorf("record buffer alarm changes failed: %v", err)
				httpresp.Failure(c, http.StatusInternalServerError, err.Error())
				return
			}

			// 存在就更新
			if err := svc.bufferStatusRepo.UpdateBufferStatusToDB(bufferStatus); err != nil {
				log.Logger.Errorf("update BufferStatus err : %v", err)
			}
			log.Logger.Infof("=update BufferStatus successful=")
		}

		buffer, _ := svc.bufferRepo.GetBufferByBufferID(deviceStatusChangeDTO.DeviceID)
		log.Logger.Infof("get Buffer table successful ：%v \n", buffer)
		bufferUsableStatus, _ := strconv.Atoi(bufferStatus.ReadUsableStatus)
		buffer.UsableStatus = int8(bufferUsableStatus)
		_ = svc.bufferRepo.UpdateBufferStatus(buffer)
		log.Logger.Infof("update Buffer table for UsableStatus = %v successful \n", buffer.UsableStatus)
	case "03": // lifter
		param, err := json.Marshal(deviceStatusChangeDTO.Param)
		if err != nil {
			log.Logger.Errorf("json.Marshal(deviceStatusChangeDTO.Info) Error : %v", err)
		}

		var lifterStatus basemodel.LifterStatus
		if err = json.Unmarshal(param, &lifterStatus); err != nil {
			log.Logger.Errorf("json.Unmarshal(info, &lifterStatus) Error : %v", err)
		}

		lifterStatus.DeviceID = deviceStatusChangeDTO.DeviceID
		lifterStatus.DeviceType = deviceStatusChangeDTO.DeviceType
		if lifterStatus.WriteTaskCode == "" { // gorm的updates更新不了nil值
			lifterStatus.WriteTaskCode = "0"
		}
		//根据DeviceID查询当前记录是否存在，存在及更新，不存在即新增
		if err = svc.lifterStatusRepo.ExistLifterStatusByDeviceID(lifterStatus.DeviceID); err != nil {
			// 不存在需新增
			var oldStatus basemodel.LifterStatus
			if err := svc.recordLifterAlarmChanges(oldStatus, lifterStatus); err != nil {
				log.Logger.Errorf("record lifter alarm changes failed: %v", err)
				httpresp.Failure(c, http.StatusInternalServerError, err.Error())
				return
			}
			if err = svc.lifterStatusRepo.CreateLifterStatus(lifterStatus); err != nil {
				log.Logger.Errorf("Failed to add a new LifterStatus.: %v", err)
			}
			log.Logger.Infof("======== Successfully added a new LifterStatus! ======== ")
		} else {
			lifterStatusObj, _ := svc.lifterStatusRepo.GetByLifterID(lifterStatus.DeviceID)
			if err := svc.recordLifterAlarmChanges(lifterStatusObj, lifterStatus); err != nil {
				log.Logger.Errorf("record lifter alarm changes failed: %v", err)
				httpresp.Failure(c, http.StatusInternalServerError, err.Error())
				return
			}

			// 存在就更新
			if err = svc.lifterStatusRepo.UpdateLifterStatusToDB(lifterStatus); err != nil {
				log.Logger.Errorf("Failed to update the LifterStatus. : %v", err)
			}
			log.Logger.Infof("======== Successfully updated the LifterStatus! ======== ")
		}

		lifter, _ := svc.lifterRepo.GetLifterByLifterID(deviceStatusChangeDTO.DeviceID)
		lifterUsableStatus, _ := strconv.Atoi(lifterStatus.ReadUsableStatus)
		lifter.UsableStatus = int8(lifterUsableStatus)
		log.Logger.Infof("update LifterStatus.UsableStatus = %v", lifter.UsableStatus)
		if err = svc.lifterRepo.UpdateLifterStatusByLifterID(lifter); err != nil {
			log.Logger.Errorf("update LifterStatus.UsableStatus failed : %v", err)
		}

	}

	httpresp.Success(c, nil)
}
