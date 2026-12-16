package notify

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"pod2/internal/server/http/callback/midwaresystemtomcs/notify/dto"

	"github.com/gin-gonic/gin"

	"pod2/global"
	"pod2/internal/model/basemodel"
	"pod2/log"
)

func (svc *Handler) hasFieldChanged(oldValue, newValue string) bool {
	return oldValue != newValue
}

//	func updateRollerAlarm(rollerStatus basemodel.RollerStatus, sqlString string, newString string) {
//		// 查询设备告警记录
//		alarm, err := basedao.NewDeviceWarningAlarmDao().GetByDeviceTypeAndID("01", rollerStatus.DeviceID)
//		if err != nil {
//			// 处理查询失败的错误
//			log.Logger.Errorf("Query failed. %v", err)
//			return
//		}
//		if alarm != nil {
//			// 构造动态 SQL 查询
//			sqlQuery := fmt.Sprintf("UPDATE device_warning_alarm SET %s = ? WHERE primaryKey = ?", sqlString)
//			// 执行动态 SQL 更新
//			err := basedao.NewDeviceWarningAlarmDao().UpdateAlarm(sqlQuery, newString, alarm.ID)
//			if err != nil {
//				log.Logger.Errorf("The update failed: %v", err)
//			}
//		} else {
//			log.Logger.Errorf("未找到设备告警记录")
//		}
//	}

func (svc *Handler) updateRollerAlarm(rollerStatus basemodel.RollerStatus, sqlString string, newString string) {

	//查询所有符合条件的设备告警记录
	alarms, err := svc.deviceWarningAlarmRepo.GetAllByDeviceTypeAndIDAndOther("01", rollerStatus.DeviceID, sqlString, newString)
	if err != nil {
		// 处理查询失败的错误
		log.Logger.Errorf("Query failed. %v", err)
		return
	}
	// 如果没有找到记录
	if len(alarms) == 0 {
		// 创建一个全零的告警记录
		var deviceWarningAlarm basemodel.DeviceWarningAlarm
		deviceWarningAlarm.DeviceType = rollerStatus.DeviceType
		deviceWarningAlarm.DeviceID = rollerStatus.DeviceID
		// 将所有字符串类型的字段填充为 "0000000000000000"
		deviceWarningAlarm.WriteWarningCode1 = "0000000000000000"
		deviceWarningAlarm.WriteAlarmCode1 = "0000000000000000"
		deviceWarningAlarm.ReadWarningCode1 = "0000000000000000"
		deviceWarningAlarm.ReadWarningCode2 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode1 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode2 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode3 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode4 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode5 = "0000000000000000"
		deviceWarningAlarm.CreateTime = time.Now()
		switch sqlString {
		case "write_warning_code1":
			deviceWarningAlarm.WriteWarningCode1 = newString
		case "write_alarm_code1":
			deviceWarningAlarm.WriteAlarmCode1 = newString
		case "read_warning_code1":
			deviceWarningAlarm.ReadWarningCode1 = newString
		case "read_warning_code2":
			deviceWarningAlarm.ReadWarningCode2 = newString
		case "read_alarm_code1":
			deviceWarningAlarm.ReadAlarmCode1 = newString
		case "read_alarm_code2":
			deviceWarningAlarm.ReadAlarmCode2 = newString
		default:
			log.Logger.Errorf("error")
		}

		// 插入该记录
		err = svc.deviceWarningAlarmRepo.Create(deviceWarningAlarm)
		if err != nil {
			log.Logger.Errorf("Error inserting alarm:%v", err)
		} else {
			log.Logger.Infof("Alarm inserted successfully.")
		}

		return
	}

	//// 遍历所有查询到的告警记录，执行更新操作
	for _, alarm := range alarms {
		sqlQuery := fmt.Sprintf("UPDATE device_warning_alarm SET %s = ? WHERE primaryKey = ?", sqlString)
		// 执行动态 SQL 更新
		err = svc.deviceWarningAlarmRepo.UpdateAlarm(sqlQuery, "0000000000000000", alarm.ID)
		if err != nil {
			log.Logger.Errorf("The update failed. primaryKey: %d, error: %v", alarm.ID, err)
		}
	}
}

func (svc *Handler) updateRollerChangedFields(rollerStatusObj, rollerStatus basemodel.RollerStatus) {
	// 使用字段名和新值对组成一个切片
	updates := []struct {
		fieldName string
		oldValue  string
		newValue  string
	}{
		{"write_warning_code1", rollerStatusObj.WriteWarningCode1, rollerStatus.WriteWarningCode1},
		{"write_alarm_code1", rollerStatusObj.WriteAlarmCode1, rollerStatus.WriteAlarmCode1},
		{"read_warning_code1", rollerStatusObj.ReadWarningCode1, rollerStatus.ReadWarningCode1},
		{"read_warning_code2", rollerStatusObj.ReadWarningCode2, rollerStatus.ReadWarningCode2},
		{"read_alarm_code1", rollerStatusObj.ReadAlarmCode1, rollerStatus.ReadAlarmCode1},
		{"read_alarm_code2", rollerStatusObj.ReadAlarmCode2, rollerStatus.ReadAlarmCode2},
	}

	// 遍历每个字段，检查是否有变化
	for _, update := range updates {
		if svc.hasFieldChanged(update.oldValue, update.newValue) {
			result, err := svc.findDifferingBits(update.oldValue, update.newValue)
			if err != nil {
				log.Logger.Errorf("Error: %v", err)
				return
			}
			log.Logger.Errorf("result:%v", result)
			for _, changeAlarm := range result {
				svc.updateRollerAlarm(rollerStatus, update.fieldName, changeAlarm)
			}
			//updateRollerAlarm(rollerStatus, update.fieldName, update.newValue)
		}
	}
}

func (svc *Handler) updateBufferAlarm(bufferStatus basemodel.BufferStatus, sqlString string, newString string) {
	//查询所有符合条件的设备告警记录
	alarms, err := svc.deviceWarningAlarmRepo.GetAllByDeviceTypeAndIDAndOther("02", bufferStatus.DeviceID, sqlString, newString)
	if err != nil {
		// 处理查询失败的错误
		log.Logger.Errorf("Query failed. %v", err)
		return
	}
	// 如果没有找到记录
	if len(alarms) == 0 {
		// 创建一个全零的告警记录
		var deviceWarningAlarm basemodel.DeviceWarningAlarm
		deviceWarningAlarm.DeviceType = bufferStatus.DeviceType
		deviceWarningAlarm.DeviceID = bufferStatus.DeviceID
		// 将所有字符串类型的字段填充为 "0000000000000000"
		deviceWarningAlarm.WriteWarningCode1 = "0000000000000000"
		deviceWarningAlarm.WriteAlarmCode1 = "0000000000000000"
		deviceWarningAlarm.ReadWarningCode1 = "0000000000000000"
		deviceWarningAlarm.ReadWarningCode2 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode1 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode2 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode3 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode4 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode5 = "0000000000000000"
		deviceWarningAlarm.CreateTime = time.Now()
		switch sqlString {
		case "write_warning_code1":
			deviceWarningAlarm.WriteWarningCode1 = newString
		case "write_alarm_code1":
			deviceWarningAlarm.WriteAlarmCode1 = newString
		case "read_warning_code1":
			deviceWarningAlarm.ReadWarningCode1 = newString
		case "read_warning_code2":
			deviceWarningAlarm.ReadWarningCode2 = newString
		case "read_alarm_code1":
			deviceWarningAlarm.ReadAlarmCode1 = newString
		case "read_alarm_code2":
			deviceWarningAlarm.ReadAlarmCode2 = newString
		default:
			log.Logger.Errorf("error")
		}

		// 插入该记录
		err = svc.deviceWarningAlarmRepo.Create(deviceWarningAlarm)
		if err != nil {
			log.Logger.Errorf("Error inserting alarm:%v", err)
		} else {
			log.Logger.Infof("Alarm inserted successfully.")
		}

		return
	}

	//// 遍历所有查询到的告警记录，执行更新操作
	for _, alarm := range alarms {
		sqlQuery := fmt.Sprintf("UPDATE device_warning_alarm SET %s = ? WHERE primaryKey = ?", sqlString)
		// 执行动态 SQL 更新
		err = svc.deviceWarningAlarmRepo.UpdateAlarm(sqlQuery, "0000000000000000", alarm.ID)
		if err != nil {
			log.Logger.Errorf("The update has failed, primaryKey: %d, error: %v", alarm.ID, err)
		}
	}

	//// 查询设备告警记录
	//alarm, err := basedao.NewDeviceWarningAlarmDao().GetByDeviceTypeAndID("02", bufferStatus.DeviceID)
	//if err != nil {
	//	// 处理查询失败的错误
	//	log.Logger.Errorf("查询失败: %v", err)
	//	return
	//}
	//if alarm != nil {
	//	// 构造动态 SQL 查询
	//	sqlQuery := fmt.Sprintf("UPDATE device_warning_alarm SET %s = ? WHERE primaryKey = ?", sqlString)
	//	// 执行动态 SQL 更新
	//	err := basedao.NewDeviceWarningAlarmDao().UpdateAlarm(sqlQuery, newString, alarm.ID)
	//	if err != nil {
	//		log.Logger.Errorf("更新失败: %v", err)
	//	}
	//} else {
	//	log.Logger.Errorf("未找到设备告警记录")
	//}
}

func (svc *Handler) updateBufferChangedFields(bufferStatusObj, bufferStatus basemodel.BufferStatus) {
	// 使用字段名和新值对组成一个切片
	updates := []struct {
		fieldName string
		oldValue  string
		newValue  string
	}{
		{"write_warning_code1", bufferStatusObj.WriteWarningCode1, bufferStatus.WriteWarningCode1},
		{"write_alarm_code1", bufferStatusObj.WriteAlarmCode1, bufferStatus.WriteAlarmCode1},
		{"read_warning_code1", bufferStatusObj.ReadWarningCode1, bufferStatus.ReadWarningCode1},
		{"read_warning_code2", bufferStatusObj.ReadWarningCode2, bufferStatus.ReadWarningCode2},
		{"read_alarm_code1", bufferStatusObj.ReadAlarmCode1, bufferStatus.ReadAlarmCode1},
		{"read_alarm_code2", bufferStatusObj.ReadAlarmCode2, bufferStatus.ReadAlarmCode2},
	}

	// 遍历每个字段，检查是否有变化
	for _, update := range updates {
		if svc.hasFieldChanged(update.oldValue, update.newValue) {
			result, err := svc.findDifferingBits(update.oldValue, update.newValue)
			if err != nil {
				log.Logger.Errorf("Error: %v", err)
				return
			}
			log.Logger.Errorf("result:%v", result)
			for _, changeAlarm := range result {
				svc.updateBufferAlarm(bufferStatus, update.fieldName, changeAlarm)
			}
			//updateBufferAlarm(bufferStatus, update.fieldName, update.newValue)
		}
	}
}

func (svc *Handler) updateLifterAlarm(lifterStatus basemodel.LifterStatus, sqlString string, newString string) {
	//查询所有符合条件的设备告警记录
	alarms, err := svc.deviceWarningAlarmRepo.GetAllByDeviceTypeAndIDAndOther("03", lifterStatus.DeviceID, sqlString, newString)
	if err != nil {
		// 处理查询失败的错误
		log.Logger.Errorf("Query failed: %v", err)
		return
	}
	// 如果没有找到记录
	if len(alarms) == 0 {
		// 创建一个全零的告警记录
		var deviceWarningAlarm basemodel.DeviceWarningAlarm
		deviceWarningAlarm.DeviceType = lifterStatus.DeviceType
		deviceWarningAlarm.DeviceID = lifterStatus.DeviceID
		// 将所有字符串类型的字段填充为 "0000000000000000"
		deviceWarningAlarm.WriteWarningCode1 = "0000000000000000"
		deviceWarningAlarm.WriteAlarmCode1 = "0000000000000000"
		deviceWarningAlarm.ReadWarningCode1 = "0000000000000000"
		deviceWarningAlarm.ReadWarningCode2 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode1 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode2 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode3 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode4 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode5 = "0000000000000000"
		deviceWarningAlarm.CreateTime = time.Now()
		switch sqlString {
		case "write_warning_code1":
			deviceWarningAlarm.WriteWarningCode1 = newString
		case "write_alarm_code1":
			deviceWarningAlarm.WriteAlarmCode1 = newString
		case "read_warning_code1":
			deviceWarningAlarm.ReadWarningCode1 = newString
		case "read_warning_code2":
			deviceWarningAlarm.ReadWarningCode2 = newString
		case "read_alarm_code1":
			deviceWarningAlarm.ReadAlarmCode1 = newString
		case "read_alarm_code2":
			deviceWarningAlarm.ReadAlarmCode2 = newString
		case "read_alarm_code3":
			deviceWarningAlarm.ReadAlarmCode3 = newString
		case "read_alarm_code4":
			deviceWarningAlarm.ReadAlarmCode4 = newString
		case "read_alarm_code5":
			deviceWarningAlarm.ReadAlarmCode5 = newString
		default:
			log.Logger.Errorf("error")
		}

		// 插入该记录
		err = svc.deviceWarningAlarmRepo.Create(deviceWarningAlarm)
		if err != nil {
			log.Logger.Errorf("Error inserting alarm:%v", err)
		} else {
			log.Logger.Infof("Alarm inserted successfully.")
		}
		return
	}

	//// 遍历所有查询到的告警记录，执行更新操作
	for _, alarm := range alarms {
		sqlQuery := fmt.Sprintf("UPDATE device_warning_alarm SET %s = ? WHERE primaryKey = ?", sqlString)
		// 执行动态 SQL 更新
		err = svc.deviceWarningAlarmRepo.UpdateAlarm(sqlQuery, "0000000000000000", alarm.ID)
		if err != nil {
			log.Logger.Errorf("The update has failed, primaryKey: %d, error: %v", alarm.ID, err)
		}
	}
	//// 查询设备告警记录
	//alarm, err := basedao.NewDeviceWarningAlarmDao().GetByDeviceTypeAndID("03", lifterStatus.DeviceID)
	//if err != nil {
	//	// 处理查询失败的错误
	//	log.Logger.Errorf("查询失败: %v", err)
	//	return
	//}
	//if alarm != nil {
	//	// 构造动态 SQL 查询
	//	sqlQuery := fmt.Sprintf("UPDATE device_warning_alarm SET %s = ? WHERE primaryKey = ?", sqlString)
	//	// 执行动态 SQL 更新
	//	err := basedao.NewDeviceWarningAlarmDao().UpdateAlarm(sqlQuery, newString, alarm.ID)
	//	if err != nil {
	//		log.Logger.Errorf("更新失败: %v", err)
	//	}
	//} else {
	//	log.Logger.Errorf("未找到设备告警记录")
	//}
}

func (svc *Handler) updateLifterChangedFields(lifterStatusObj, lifterStatus basemodel.LifterStatus) {
	// 使用字段名和新值对组成一个切片
	updates := []struct {
		fieldName string
		oldValue  string
		newValue  string
	}{
		{"write_warning_code1", lifterStatusObj.WriteWarningCode1, lifterStatus.WriteWarningCode1},
		{"write_alarm_code1", lifterStatusObj.WriteAlarmCode1, lifterStatus.WriteAlarmCode1},
		{"read_warning_code1", lifterStatusObj.ReadWarningCode1, lifterStatus.ReadWarningCode1},
		{"read_warning_code2", lifterStatusObj.ReadWarningCode2, lifterStatus.ReadWarningCode2},
		{"read_alarm_code1", lifterStatusObj.ReadAlarmCode1, lifterStatus.ReadAlarmCode1},
		{"read_alarm_code2", lifterStatusObj.ReadAlarmCode2, lifterStatus.ReadAlarmCode2},
		{"read_alarm_code3", lifterStatusObj.ReadAlarmCode3, lifterStatus.ReadAlarmCode3},
		{"read_alarm_code4", lifterStatusObj.ReadAlarmCode4, lifterStatus.ReadAlarmCode4},
		{"read_alarm_code5", lifterStatusObj.ReadAlarmCode5, lifterStatus.ReadAlarmCode5},
	}
	// 遍历每个字段，检查是否有变化
	for _, update := range updates {
		if svc.hasFieldChanged(update.oldValue, update.newValue) {
			result, err := svc.findDifferingBits(update.oldValue, update.newValue)
			if err != nil {
				log.Logger.Errorf("Error: %v", err)
				return
			}
			log.Logger.Errorf("result:%v", result)
			for _, changeAlarm := range result {
				svc.updateLifterAlarm(lifterStatus, update.fieldName, changeAlarm)
			}
			//updateLifterAlarm(lifterStatus, update.fieldName, update.newValue)
		}
	}
}

// 判断字段是否为十六位的0的字符串或为空字符串
func (svc *Handler) isAllZeroFields(alarm *basemodel.DeviceWarningAlarm) bool {
	zeroString := "0000000000000000"
	// 检查字段是否为十六位零字符串或为空字符串
	return (alarm.WriteWarningCode1 == zeroString || alarm.WriteWarningCode1 == "") &&
		(alarm.WriteAlarmCode1 == zeroString || alarm.WriteAlarmCode1 == "") &&
		(alarm.ReadWarningCode1 == zeroString || alarm.ReadWarningCode1 == "") &&
		(alarm.ReadWarningCode2 == zeroString || alarm.ReadWarningCode2 == "") &&
		(alarm.ReadAlarmCode1 == zeroString || alarm.ReadAlarmCode1 == "") &&
		(alarm.ReadAlarmCode2 == zeroString || alarm.ReadAlarmCode2 == "") &&
		(alarm.ReadAlarmCode3 == zeroString || alarm.ReadAlarmCode3 == "") &&
		(alarm.ReadAlarmCode4 == zeroString || alarm.ReadAlarmCode4 == "") &&
		(alarm.ReadAlarmCode5 == zeroString || alarm.ReadAlarmCode5 == "")
}

func (svc *Handler) DeviceStatusChange(c *gin.Context) {
	var deviceStatusChangeDTO dto.DeviceStatusChangeDTO
	if err := c.ShouldBindJSON(&deviceStatusChangeDTO); err != nil {
		log.Logger.Errorf("Failed to parse the request parameters. %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"reqCode": deviceStatusChangeDTO.ReqCode,
			"code":    "-1",
			"message": "失败:" + err.Error(),
		})
		log.Logger.Errorf("Failed to parse the request parameters. %v", err)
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
			if err := svc.rollerStatusRepo.CreateRollerStatus(rollerStatus); err != nil {
				log.Logger.Errorf("Failed to add a new RollerStatus : %v", err)
			}
			log.Logger.Infof("======== Successfully added a new RollerStatus! ======== ")
		} else { // 存在就更新
			// 先agv移动超时的报警场景中，解锁agv
			rollerStatusObj, _ := svc.rollerStatusRepo.GetByDeviceID(rollerStatus.DeviceID)
			if rollerStatusObj.WriteWarningCode1 == "0000000000000010" && rollerStatus.WriteWarningCode1 == "0000000000000000" {
				roller, _ := svc.rollerRepo.GetRollerByRollerID(rollerStatus.DeviceID)
				agvObj, _ := svc.agvRepo.GetAgvByAgvID(roller.BindAgvID)
				agvObj.Lock = global.UNLOCK
				_ = svc.agvRepo.UpdateAgvStatus(agvObj)
			}

			svc.updateRollerChangedFields(rollerStatusObj, rollerStatus)

			alarms, err := svc.deviceWarningAlarmRepo.GetAllByDeviceTypeAndID("01", rollerStatus.DeviceID)
			if err != nil {
				// 处理查询失败的错误
				log.Logger.Errorf("Query failed.: %v", err)
				return
			}
			for _, alarm := range alarms {
				if svc.isAllZeroFields(&alarm) {
					// 使用 Unscoped() 强制执行物理删除
					err := svc.deviceWarningAlarmRepo.ForceDelete(alarm)
					if err != nil {
						log.Logger.Errorf("Failed to force delete the device alarm records. %v", err)
					} else {
						log.Logger.Infof("Failed to force delete the device alarm records. %v", alarm)
					}
				}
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
			if err := svc.bufferStatusRepo.CreateBufferStatus(bufferStatus); err != nil {
				log.Logger.Errorf("add BufferStatus table err : %v", err)
			}
			log.Logger.Infof("add BufferStatus table successful \n")
		} else {
			bufferStatusObj, _ := svc.bufferStatusRepo.GetByDeviceID(bufferStatus.DeviceID)
			svc.updateBufferChangedFields(bufferStatusObj, bufferStatus)

			alarms, err := svc.deviceWarningAlarmRepo.GetAllByDeviceTypeAndID("02", bufferStatus.DeviceID)
			if err != nil {
				// 处理查询失败的错误
				log.Logger.Errorf("Query failed: %v", err)
				return
			}
			for _, alarm := range alarms {
				if svc.isAllZeroFields(&alarm) {
					// 使用 Unscoped() 强制执行物理删除
					err := svc.deviceWarningAlarmRepo.ForceDelete(alarm)
					if err != nil {
						log.Logger.Errorf("Failed to force delete the device alarm records. %v", err)
					} else {
						log.Logger.Infof("Failed to force delete the device alarm records. %v", alarm)
					}
				}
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
			if err = svc.lifterStatusRepo.CreateLifterStatus(lifterStatus); err != nil {
				log.Logger.Errorf("Failed to add a new LifterStatus.: %v", err)
			}
			log.Logger.Infof("======== Successfully added a new LifterStatus! ======== ")
		} else {
			lifterStatusObj, _ := svc.lifterStatusRepo.GetByLifterID(lifterStatus.DeviceID)
			svc.updateLifterChangedFields(lifterStatusObj, lifterStatus)

			alarms, errAlarm := svc.deviceWarningAlarmRepo.GetAllByDeviceTypeAndID("03", lifterStatus.DeviceID)
			if errAlarm != nil {
				// 处理查询失败的错误
				log.Logger.Errorf("Query failed: %v", err)
				return
			}
			for _, alarm := range alarms {
				if svc.isAllZeroFields(&alarm) {
					// 使用 Unscoped() 强制执行物理删除
					err = svc.deviceWarningAlarmRepo.ForceDelete(alarm)
					if err != nil {
						log.Logger.Errorf("Failed to force delete the device alarm records: %v", err)
					} else {
						log.Logger.Infof("Failed to force delete the device alarm records: %v", alarm)
					}
				}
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

	c.JSON(http.StatusOK, gin.H{
		"reqCode": deviceStatusChangeDTO.ReqCode,
		"code":    "0",
		"message": "success",
	})
}

// Function to find the differing bits between two binary strings
func (svc *Handler) findDifferingBits(bin1, bin2 string) ([]string, error) {
	// Ensure both strings have 16 bits
	if len(bin1) != 16 || len(bin2) != 16 {
		return nil, fmt.Errorf("both input strings must be 16 bits long")
	}

	// Convert the binary strings to integers
	num1, err1 := strconv.ParseInt(bin1, 2, 64)
	num2, err2 := strconv.ParseInt(bin2, 2, 64)
	if err1 != nil || err2 != nil {
		return nil, fmt.Errorf("invalid binary string")
	}

	// XOR the two numbers to find the differing bits
	diff := num1 ^ num2

	// Iterate over all 16 bits and find the positions of differences
	var result []string
	for i := 0; i < 16; i++ {
		// Check if the i-th bit is set (different)
		if (diff>>i)&1 == 1 {
			// Generate the binary string for the differing bit position
			bitStr := fmt.Sprintf("%016b", 1<<i)
			result = append(result, bitStr)
		}
	}

	return result, nil
}
