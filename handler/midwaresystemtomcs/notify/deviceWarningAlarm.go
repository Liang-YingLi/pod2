package notify

import (
	"encoding/json"
	"gorm.io/gorm"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/db/model/basemodel"
	"pod2/log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type DeviceWarningAlarmDTO struct {
	ReqCode    string                 `json:"reqCode"`
	ReqTime    string                 `json:"reqTime"`
	DeviceType string                 `json:"deviceType"`
	DeviceID   string                 `json:"deviceId"`
	Param      map[string]interface{} `json:"param"`
}

func DeviceWarningAlarm(c *gin.Context) {
	var deviceWarningAlarmDTO DeviceWarningAlarmDTO
	if err := c.ShouldBindJSON(&deviceWarningAlarmDTO); err != nil {
		log.Logger.Errorf("Failed to parse the request parameters : %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"reqCode": deviceWarningAlarmDTO.ReqCode,
			"code":    "-1",
			"message": "失败:" + err.Error(),
		})
		return
	}

	// 这里不用根据设备类别来区分了。因为目前仅三个设备的报警字段都是差不多的
	param, err := json.Marshal(deviceWarningAlarmDTO.Param)
	if err != nil {
		log.Logger.Errorf("json.Marshal(deviceWarningAlarmDTO.Param) Error : %v", err)
	}

	var deviceWarningAlarm basemodel.DeviceWarningAlarm
	if err = json.Unmarshal(param, &deviceWarningAlarm); err != nil {
		log.Logger.Errorf("json.Unmarshal(param, &deviceWarningAlarm) Error : %v", err)
		return
	}

	deviceWarningAlarm.DeviceID = deviceWarningAlarmDTO.DeviceID
	deviceWarningAlarm.DeviceType = deviceWarningAlarmDTO.DeviceType
	if deviceWarningAlarm.DeviceType == "01" || deviceWarningAlarm.DeviceType == "02" {
		deviceWarningAlarm.ReadAlarmCode3 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode4 = "0000000000000000"
		deviceWarningAlarm.ReadAlarmCode5 = "0000000000000000"
	}
	log.Logger.Infof("deviceWarningAlarm = %+v", deviceWarningAlarm)

	if deviceWarningAlarm.WriteWarningCode1 == "0000000000000000" &&
		deviceWarningAlarm.WriteAlarmCode1 == "0000000000000000" &&
		deviceWarningAlarm.ReadWarningCode1 == "0000000000000000" &&
		deviceWarningAlarm.ReadWarningCode2 == "0000000000000000" &&
		deviceWarningAlarm.ReadAlarmCode1 == "0000000000000000" &&
		deviceWarningAlarm.ReadAlarmCode2 == "0000000000000000" &&
		deviceWarningAlarm.ReadAlarmCode3 == "0000000000000000" &&
		deviceWarningAlarm.ReadAlarmCode4 == "0000000000000000" &&
		deviceWarningAlarm.ReadAlarmCode5 == "0000000000000000" {
		log.Logger.Errorf("device have not WarningAlarm")
		return
	}

	useAlarm := basemodel.DeviceWarningAlarm{
		DeviceType: deviceWarningAlarm.DeviceType, // 示例设备类型
		DeviceID:   deviceWarningAlarm.DeviceID,   // 示例设备ID

		WriteWarningCode1: "0000000000000000",
		WriteAlarmCode1:   "0000000000000000",

		ReadWarningCode1: "0000000000000000",
		ReadWarningCode2: "0000000000000000",
		ReadAlarmCode1:   "0000000000000000",
		ReadAlarmCode2:   "0000000000000000",
		ReadAlarmCode3:   "0000000000000000",
		ReadAlarmCode4:   "0000000000000000",
		ReadAlarmCode5:   "0000000000000000",
	}

	if deviceWarningAlarm.WriteAlarmCode1 != "0000000000000000" {
		changes := findSetBits(deviceWarningAlarm.WriteAlarmCode1)
		if len(changes) > 1 {
			changeAlarms := generateBinaryStrings(changes)
			for _, pos := range changeAlarms {
				useAlarm.WriteAlarmCode1 = pos
				err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
				if err != nil {
					log.Logger.Errorf("Failed to update alarm: %v", err)
				} else {
					log.Logger.Infof("Alarm updated successfully")
				}
				useAlarm.WriteAlarmCode1 = "0000000000000000"
			}
		} else {
			useAlarm.WriteAlarmCode1 = deviceWarningAlarm.WriteAlarmCode1
			err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
			if err != nil {
				log.Logger.Errorf("Failed to update alarm: %v", err)
			} else {
				log.Logger.Infof("Alarm updated successfully")
			}
			useAlarm.WriteAlarmCode1 = "0000000000000000"
		}
	}
	if deviceWarningAlarm.WriteWarningCode1 != "0000000000000000" {
		changes := findSetBits(deviceWarningAlarm.WriteWarningCode1)
		if len(changes) > 1 {
			changeAlarms := generateBinaryStrings(changes)
			for _, pos := range changeAlarms {
				useAlarm.WriteWarningCode1 = pos
				err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
				if err != nil {
					log.Logger.Errorf("Failed to update alarm: %v", err)
				} else {
					log.Logger.Infof("Alarm updated successfully")
				}
				useAlarm.WriteWarningCode1 = "0000000000000000"
			}
		} else {
			useAlarm.WriteWarningCode1 = deviceWarningAlarm.WriteWarningCode1
			err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
			if err != nil {
				log.Logger.Errorf("Failed to update alarm: %v", err)
			} else {
				log.Logger.Infof("Alarm updated successfully")
			}
			useAlarm.WriteWarningCode1 = "0000000000000000"
		}
	}
	if deviceWarningAlarm.ReadWarningCode1 != "0000000000000000" {
		changes := findSetBits(deviceWarningAlarm.ReadWarningCode1)
		if len(changes) > 1 {
			changeAlarms := generateBinaryStrings(changes)
			for _, pos := range changeAlarms {
				useAlarm.ReadWarningCode1 = pos
				err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
				if err != nil {
					log.Logger.Errorf("Failed to update alarm: %v", err)
				} else {
					log.Logger.Infof("Alarm updated successfully")
				}
				useAlarm.ReadWarningCode1 = "0000000000000000"
			}
		} else {
			useAlarm.ReadWarningCode1 = deviceWarningAlarm.ReadWarningCode1
			err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
			if err != nil {
				log.Logger.Errorf("Failed to update alarm: %v", err)
			} else {
				log.Logger.Infof("Alarm updated successfully")
			}
			useAlarm.ReadWarningCode1 = "0000000000000000"
		}
	}
	if deviceWarningAlarm.ReadWarningCode2 != "0000000000000000" {
		changes := findSetBits(deviceWarningAlarm.ReadWarningCode2)
		if len(changes) > 1 {
			changeAlarms := generateBinaryStrings(changes)
			for _, pos := range changeAlarms {
				useAlarm.ReadWarningCode2 = pos
				err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
				if err != nil {
					log.Logger.Errorf("Failed to update alarm: %v", err)
				} else {
					log.Logger.Infof("Alarm updated successfully")
				}
				useAlarm.ReadWarningCode2 = "0000000000000000"
			}
		} else {
			useAlarm.ReadWarningCode2 = deviceWarningAlarm.ReadWarningCode2
			err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
			if err != nil {
				log.Logger.Errorf("Failed to update alarm: %v", err)
			} else {
				log.Logger.Infof("Alarm updated successfully")
			}
			useAlarm.ReadWarningCode2 = "0000000000000000"
		}
	}
	if deviceWarningAlarm.ReadAlarmCode1 != "0000000000000000" {
		changes := findSetBits(deviceWarningAlarm.ReadAlarmCode1)
		if len(changes) > 1 {
			changeAlarms := generateBinaryStrings(changes)
			for _, pos := range changeAlarms {
				useAlarm.ReadAlarmCode1 = pos
				err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
				if err != nil {
					log.Logger.Errorf("Failed to update alarm: %v", err)
				} else {
					log.Logger.Infof("Alarm updated successfully")
				}
				useAlarm.ReadAlarmCode1 = "0000000000000000"
			}
		} else {
			useAlarm.ReadAlarmCode1 = deviceWarningAlarm.ReadAlarmCode1
			err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
			if err != nil {
				log.Logger.Errorf("Failed to update alarm: %v", err)
			} else {
				log.Logger.Infof("Alarm updated successfully")
			}
			useAlarm.ReadAlarmCode1 = "0000000000000000"
		}
	}
	if deviceWarningAlarm.ReadAlarmCode2 != "0000000000000000" {
		changes := findSetBits(deviceWarningAlarm.ReadAlarmCode2)
		if len(changes) > 1 {
			changeAlarms := generateBinaryStrings(changes)
			for _, pos := range changeAlarms {
				useAlarm.ReadAlarmCode2 = pos
				err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
				if err != nil {
					log.Logger.Errorf("Failed to update alarm: %v", err)
				} else {
					log.Logger.Infof("Alarm updated successfully")
				}
				useAlarm.ReadAlarmCode2 = "0000000000000000"
			}
		} else {
			useAlarm.ReadAlarmCode2 = deviceWarningAlarm.ReadAlarmCode2
			err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
			if err != nil {
				log.Logger.Errorf("Failed to update alarm: %v", err)
			} else {
				log.Logger.Infof("Alarm updated successfully")
			}
			useAlarm.ReadAlarmCode2 = "0000000000000000"
		}
	}
	if deviceWarningAlarm.ReadAlarmCode3 != "0000000000000000" {
		changes := findSetBits(deviceWarningAlarm.ReadAlarmCode3)
		if len(changes) > 1 {
			changeAlarms := generateBinaryStrings(changes)
			for _, pos := range changeAlarms {
				useAlarm.ReadAlarmCode3 = pos
				err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
				if err != nil {
					log.Logger.Errorf("Failed to update alarm: %v", err)
				} else {
					log.Logger.Infof("Alarm updated successfully")
				}
				useAlarm.ReadAlarmCode3 = "0000000000000000"
			}
		} else {
			useAlarm.ReadAlarmCode3 = deviceWarningAlarm.ReadAlarmCode3
			err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
			if err != nil {
				log.Logger.Errorf("Failed to update alarm: %v", err)
			} else {
				log.Logger.Infof("Alarm updated successfully")
			}
			useAlarm.ReadAlarmCode3 = "0000000000000000"
		}
	}
	if deviceWarningAlarm.ReadAlarmCode4 != "0000000000000000" {
		changes := findSetBits(deviceWarningAlarm.ReadAlarmCode4)
		if len(changes) > 1 {
			changeAlarms := generateBinaryStrings(changes)
			for _, pos := range changeAlarms {
				useAlarm.ReadAlarmCode4 = pos
				err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
				if err != nil {
					log.Logger.Errorf("Failed to update alarm: %v", err)
				} else {
					log.Logger.Infof("Alarm updated successfully")
				}
				useAlarm.ReadAlarmCode4 = "0000000000000000"
			}
		} else {
			useAlarm.ReadAlarmCode4 = deviceWarningAlarm.ReadAlarmCode4
			err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
			if err != nil {
				log.Logger.Errorf("Failed to update alarm: %v", err)
			} else {
				log.Logger.Infof("Alarm updated successfully")
			}
			useAlarm.ReadAlarmCode4 = "0000000000000000"
		}
	}
	if deviceWarningAlarm.ReadAlarmCode5 != "0000000000000000" {
		changes := findSetBits(deviceWarningAlarm.ReadAlarmCode5)
		if len(changes) > 1 {
			changeAlarms := generateBinaryStrings(changes)
			for _, pos := range changeAlarms {
				useAlarm.ReadAlarmCode5 = pos
				err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
				if err != nil {
					log.Logger.Errorf("Failed to update alarm: %v", err)
				} else {
					log.Logger.Infof("Alarm updated successfully")
				}
				useAlarm.ReadAlarmCode5 = "0000000000000000"
			}
		} else {
			useAlarm.ReadAlarmCode5 = deviceWarningAlarm.ReadAlarmCode5
			err = basedao.NewDeviceWarningAlarmDao().AddOrNot(useAlarm)
			if err != nil {
				log.Logger.Errorf("Failed to update alarm: %v", err)
			} else {
				log.Logger.Infof("Alarm updated successfully")
			}
			useAlarm.ReadAlarmCode5 = "0000000000000000"
		}
	}

	//err = basedao.NewDeviceWarningAlarmDao().AddOrNot(deviceWarningAlarm)
	//if err != nil {
	//	log.Logger.Errorf("Failed to update alarm: %v", err)
	//} else {
	//	log.Logger.Infof("Alarm updated successfully")
	//}

	//alarm, err := basedao.NewDeviceWarningAlarmDao().GetByDeviceTypeAndID(deviceWarningAlarm.DeviceType, deviceWarningAlarm.DeviceID)
	//log.Logger.Infof("查询的报警信息：%v", alarm)
	//if err != nil {
	//	// 处理查询时发生的错误
	//	log.Logger.Errorf("查询失败: %v", err)
	//	return
	//}
	//
	//if alarm != nil {
	//	if deviceWarningAlarm.WriteWarningCode1 != "0000000000000000" {
	//		alarm.WriteWarningCode1 = deviceWarningAlarm.WriteWarningCode1
	//	}
	//	if deviceWarningAlarm.WriteAlarmCode1 != "0000000000000000" {
	//		alarm.WriteAlarmCode1 = deviceWarningAlarm.WriteAlarmCode1
	//	}
	//	if deviceWarningAlarm.ReadWarningCode1 != "0000000000000000" {
	//		alarm.ReadWarningCode1 = deviceWarningAlarm.ReadWarningCode1
	//	}
	//	if deviceWarningAlarm.ReadWarningCode2 != "0000000000000000" {
	//		alarm.ReadWarningCode2 = deviceWarningAlarm.ReadWarningCode2
	//	}
	//	if deviceWarningAlarm.ReadAlarmCode1 != "0000000000000000" {
	//		alarm.ReadAlarmCode1 = deviceWarningAlarm.ReadAlarmCode1
	//	}
	//	if deviceWarningAlarm.ReadAlarmCode2 != "0000000000000000" {
	//		alarm.ReadAlarmCode2 = deviceWarningAlarm.ReadAlarmCode2
	//	}
	//	if deviceWarningAlarm.ReadAlarmCode3 != "0000000000000000" {
	//		alarm.ReadAlarmCode3 = deviceWarningAlarm.ReadAlarmCode3
	//	}
	//	if deviceWarningAlarm.ReadAlarmCode4 != "0000000000000000" {
	//		alarm.ReadAlarmCode4 = deviceWarningAlarm.ReadAlarmCode4
	//	}
	//	if deviceWarningAlarm.ReadAlarmCode5 != "0000000000000000" {
	//		alarm.ReadAlarmCode5 = deviceWarningAlarm.ReadAlarmCode5
	//	}
	//	if deviceWarningAlarm.DeviceType == "01" || deviceWarningAlarm.DeviceType == "02" {
	//		log.Logger.Infof("yhb120:%v  |||| 2：%v", alarm, deviceWarningAlarm)
	//		alarm.ReadAlarmCode3 = "0000000000000000"
	//		alarm.ReadAlarmCode4 = "0000000000000000"
	//		alarm.ReadAlarmCode5 = "0000000000000000"
	//	}
	//	err := basedao.NewDeviceWarningAlarmDao().AddOrNot(*alarm)
	//	if err != nil {
	//		log.Logger.Errorf("Failed to update alarm: %v", err)
	//	} else {
	//		log.Logger.Infof("Alarm updated successfully")
	//	}
	//} else {
	//	if err = basedao.NewDeviceWarningAlarmDao().Create(deviceWarningAlarm); err != nil {
	//		log.Logger.Errorf("DeviceWarningAndAlarm插入数据库失败 : %v", err)
	//		return
	//	}
	//}

	//alarmNew, err := basedao.NewDeviceWarningAlarmDao().GetByDeviceTypeAndID(deviceWarningAlarm.DeviceType, deviceWarningAlarm.DeviceID)
	//log.Logger.Infof("查询的报警信息：%v", alarmNew)
	//if err != nil {
	//	// 处理查询时发生的错误
	//	log.Logger.Errorf("查询失败: %v", err)
	//	return
	//}

	// 更新设备状态
	switch deviceWarningAlarm.DeviceType {
	case "01":
		updateRollerStatus(deviceWarningAlarm.DeviceID, deviceWarningAlarm)
	case "02":
		updateBufferStatus(deviceWarningAlarm.DeviceID, deviceWarningAlarm)
	case "03":
		updateLifterStatus(deviceWarningAlarm.DeviceID, deviceWarningAlarm)
	default:
		log.Logger.Errorf("Unknown device type: %v", deviceWarningAlarm.DeviceType)
		c.JSON(http.StatusBadRequest, gin.H{
			"reqCode": deviceWarningAlarmDTO.ReqCode,
			"code":    "-1",
			"message": "未知设备类型",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reqCode": deviceWarningAlarmDTO.ReqCode,
		"code":    "0",
		"message": "success",
	})
}

func updateRollerStatus(deviceID string, alarm basemodel.DeviceWarningAlarm) {
	rollerStatus, err := basedao.NewRollerStatusDao().GetByDeviceID(deviceID)
	if err != nil && err != gorm.ErrRecordNotFound {
		// 查询过程中出现错误
		log.Logger.Errorf("Error querying RollerStatus: %v", err)
	}
	// 如果没有找到记录，直接返回
	if rollerStatus.DeviceID == "" {
		rollerStatus.DeviceType = "01"
		rollerStatus.DeviceID = deviceID
		rollerStatus.CreateTime = time.Now()
		err = basedao.NewRollerStatusDao().CreateRollerStatus(rollerStatus)
		if err != nil {
			log.Logger.Errorf("Error creating RollerStatus: %v", err)
		}
	}

	// 更新读取的警告码和报警码
	if alarm.WriteAlarmCode1 != "0000000000000000" {
		changes := findSetBits(alarm.WriteAlarmCode1)
		rollerStatus.WriteAlarmCode1 = modifyString(rollerStatus.WriteAlarmCode1, changes)
		//rollerStatus.WriteAlarmCode1 = alarm.WriteAlarmCode1
	}
	if alarm.WriteWarningCode1 != "0000000000000000" {
		changes := findSetBits(alarm.WriteWarningCode1)
		rollerStatus.WriteWarningCode1 = modifyString(rollerStatus.WriteWarningCode1, changes)
		//rollerStatus.WriteWarningCode1 = alarm.WriteWarningCode1
	}
	if alarm.ReadWarningCode1 != "0000000000000000" {
		changes := findSetBits(alarm.ReadWarningCode1)
		rollerStatus.ReadWarningCode1 = modifyString(rollerStatus.ReadWarningCode1, changes)
		//rollerStatus.ReadWarningCode1 = alarm.ReadWarningCode1
	}
	if alarm.ReadWarningCode2 != "0000000000000000" {
		changes := findSetBits(alarm.ReadWarningCode2)
		rollerStatus.ReadWarningCode2 = modifyString(rollerStatus.ReadWarningCode2, changes)
		//rollerStatus.ReadWarningCode2 = alarm.ReadWarningCode2
	}
	if alarm.ReadAlarmCode1 != "0000000000000000" {
		changes := findSetBits(alarm.ReadAlarmCode1)
		rollerStatus.ReadAlarmCode1 = modifyString(rollerStatus.ReadAlarmCode1, changes)
		//rollerStatus.ReadAlarmCode1 = alarm.ReadAlarmCode1
	}
	if alarm.ReadAlarmCode2 != "0000000000000000" {
		changes := findSetBits(alarm.ReadAlarmCode2)
		rollerStatus.ReadAlarmCode2 = modifyString(rollerStatus.ReadAlarmCode2, changes)
		//rollerStatus.ReadAlarmCode2 = alarm.ReadAlarmCode2
	}

	// 设置更新时间
	rollerStatus.UpdateTime = time.Now()

	if err := basedao.NewRollerStatusDao().UpdateRollerStatusToDB(rollerStatus); err != nil {
		log.Logger.Errorf("Failed to update RollerStatus: %v", err)
	}

}

func updateBufferStatus(deviceID string, alarm basemodel.DeviceWarningAlarm) {
	// 查询 BufferStatus
	bufferStatus, err := basedao.NewBufferStatusDao().GetByDeviceID(deviceID)
	if err != nil && err != gorm.ErrRecordNotFound {
		// 查询过程中出现错误
		log.Logger.Errorf("Error querying BufferStatus: %v", err)
	}
	// 如果没有找到记录，直接返回
	if bufferStatus.DeviceID == "" {
		bufferStatus.DeviceType = "02"
		bufferStatus.DeviceID = deviceID
		bufferStatus.CreateTime = time.Now()
		err = basedao.NewBufferStatusDao().CreateBufferStatus(bufferStatus)
		if err != nil {
			log.Logger.Errorf("Error occurred while creating BufferStatus: %v", err)
		}
	}

	// 更新读取的警告码和报警码
	if alarm.WriteAlarmCode1 != "0000000000000000" {
		changes := findSetBits(alarm.WriteAlarmCode1)
		bufferStatus.WriteAlarmCode1 = modifyString(bufferStatus.WriteAlarmCode1, changes)
		//bufferStatus.WriteAlarmCode1 = alarm.WriteAlarmCode1
	}
	if alarm.WriteWarningCode1 != "0000000000000000" {
		changes := findSetBits(alarm.WriteWarningCode1)
		bufferStatus.WriteWarningCode1 = modifyString(bufferStatus.WriteWarningCode1, changes)
		//bufferStatus.WriteWarningCode1 = alarm.WriteWarningCode1
	}
	if alarm.ReadWarningCode1 != "0000000000000000" {
		changes := findSetBits(alarm.ReadWarningCode1)
		bufferStatus.ReadWarningCode1 = modifyString(bufferStatus.ReadWarningCode1, changes)
		//bufferStatus.ReadWarningCode1 = alarm.ReadWarningCode1
	}
	if alarm.ReadWarningCode2 != "0000000000000000" {
		changes := findSetBits(alarm.ReadWarningCode2)
		bufferStatus.ReadWarningCode2 = modifyString(bufferStatus.ReadWarningCode2, changes)
		//bufferStatus.ReadWarningCode2 = alarm.ReadWarningCode2
	}
	if alarm.ReadAlarmCode1 != "0000000000000000" {
		changes := findSetBits(alarm.ReadAlarmCode1)
		bufferStatus.ReadAlarmCode1 = modifyString(bufferStatus.ReadAlarmCode1, changes)
		//bufferStatus.ReadAlarmCode1 = alarm.ReadAlarmCode1
	}
	if alarm.ReadAlarmCode2 != "0000000000000000" {
		changes := findSetBits(alarm.ReadAlarmCode2)
		bufferStatus.ReadAlarmCode2 = modifyString(bufferStatus.ReadAlarmCode2, changes)
		//bufferStatus.ReadAlarmCode2 = alarm.ReadAlarmCode2
	}

	// 设置更新时间
	bufferStatus.UpdateTime = time.Now()

	// 更新到数据库
	if err := basedao.NewBufferStatusDao().UpdateBufferStatusToDB(bufferStatus); err != nil {
		log.Logger.Errorf("Failed to update BufferStatus: %v", err)
	}

}

func updateLifterStatus(deviceID string, alarm basemodel.DeviceWarningAlarm) {
	// 查询 LifterStatus
	lifterStatus, err := basedao.NewLifterStatusDao().GetByLifterID(deviceID)
	if err != nil && err != gorm.ErrRecordNotFound {
		// 查询过程中出现错误
		log.Logger.Errorf("Error querying LifterStatus: %v", err)

	}
	// 如果没有找到记录，直接返回
	if lifterStatus.DeviceID == "" {
		lifterStatus.DeviceType = "03"
		lifterStatus.DeviceID = deviceID
		lifterStatus.CreateTime = time.Now()
		err = basedao.NewLifterStatusDao().CreateLifterStatus(lifterStatus)
		if err != nil {
			log.Logger.Errorf("Error creating LifterStatus: %v", err)
		}
	}

	// 更新读取的警告码和报警码
	if alarm.WriteAlarmCode1 != "0000000000000000" {
		changes := findSetBits(alarm.WriteAlarmCode1)
		lifterStatus.WriteAlarmCode1 = modifyString(lifterStatus.WriteAlarmCode1, changes)
		//lifterStatus.WriteAlarmCode1 = alarm.WriteAlarmCode1
	}
	if alarm.WriteWarningCode1 != "0000000000000000" {
		changes := findSetBits(alarm.WriteWarningCode1)
		lifterStatus.WriteWarningCode1 = modifyString(lifterStatus.WriteWarningCode1, changes)
		//lifterStatus.WriteWarningCode1 = alarm.WriteWarningCode1
	}
	if alarm.ReadWarningCode1 != "0000000000000000" {
		changes := findSetBits(alarm.ReadWarningCode1)
		lifterStatus.ReadWarningCode1 = modifyString(lifterStatus.ReadWarningCode1, changes)
		//lifterStatus.ReadWarningCode1 = alarm.ReadWarningCode1
	}
	if alarm.ReadWarningCode2 != "0000000000000000" {
		changes := findSetBits(alarm.ReadWarningCode2)
		lifterStatus.ReadWarningCode2 = modifyString(lifterStatus.ReadWarningCode2, changes)
		//lifterStatus.ReadWarningCode2 = alarm.ReadWarningCode2
	}
	if alarm.ReadAlarmCode1 != "0000000000000000" {
		changes := findSetBits(alarm.ReadAlarmCode1)
		lifterStatus.ReadAlarmCode1 = modifyString(lifterStatus.ReadAlarmCode1, changes)
		//lifterStatus.ReadAlarmCode1 = alarm.ReadAlarmCode1
	}
	if alarm.ReadAlarmCode2 != "0000000000000000" {
		changes := findSetBits(alarm.ReadAlarmCode2)
		lifterStatus.ReadAlarmCode2 = modifyString(lifterStatus.ReadAlarmCode2, changes)
		//lifterStatus.ReadAlarmCode2 = alarm.ReadAlarmCode2
	}
	if alarm.ReadAlarmCode3 != "0000000000000000" {
		changes := findSetBits(alarm.ReadAlarmCode3)
		lifterStatus.ReadAlarmCode3 = modifyString(lifterStatus.ReadAlarmCode3, changes)
		//lifterStatus.ReadAlarmCode3 = alarm.ReadAlarmCode3
	}
	if alarm.ReadAlarmCode4 != "0000000000000000" {
		changes := findSetBits(alarm.ReadAlarmCode4)
		lifterStatus.ReadAlarmCode4 = modifyString(lifterStatus.ReadAlarmCode4, changes)
		//lifterStatus.ReadAlarmCode4 = alarm.ReadAlarmCode4
	}
	if alarm.ReadAlarmCode5 != "0000000000000000" {
		changes := findSetBits(alarm.ReadAlarmCode5)
		lifterStatus.ReadAlarmCode5 = modifyString(lifterStatus.ReadAlarmCode5, changes)
		//lifterStatus.ReadAlarmCode5 = alarm.ReadAlarmCode5
	}

	// 设置更新时间
	lifterStatus.UpdateTime = time.Now()

	// 更新到数据库
	if err := basedao.NewLifterStatusDao().UpdateLifterStatusToDB(lifterStatus); err != nil {
		log.Logger.Errorf("Failed to update LifterStatus: %v", err)
	}
}

func findSetBits(binaryStr string) []int {
	// 用于存储置为1的位的位置
	positions := []int{}

	// 从右到左遍历二进制字符串
	for i := len(binaryStr) - 1; i >= 0; i-- {
		if binaryStr[i] == '1' {
			// 计算位的位置（从右到左，从0开始）
			position := len(binaryStr) - 1 - i
			positions = append(positions, position)
		}
	}

	return positions
}

// 修改字符串倒数第 n 位为 '1'
func modifyString(s string, positions []int) string {
	runes := []rune(s)   // 将字符串转换为 rune 切片
	length := len(runes) // 获取字符串长度

	for _, pos := range positions {
		pos++
		if pos > 0 && pos <= length { // 检查索引有效性，pos=1表示倒数第一位
			runes[length-pos] = '1' // 修改倒数第 pos 位
		}
	}

	return string(runes)
}

func generateBinaryStrings(positions []int) []string {
	const length = 16 // 定义字符串长度为16位
	result := make([]string, len(positions))

	for i, pos := range positions {
		binaryStr := strings.Repeat("0", length) // 初始化16位全零字符串
		pos++
		if pos > 0 && pos <= length { // 确保位置合法
			runes := []rune(binaryStr)
			runes[length-pos] = '1' // 将倒数第 pos 位设为 '1'
			result[i] = string(runes)
		} else {
			result[i] = binaryStr // 如果位置非法，返回全零字符串
		}
	}

	return result
}
