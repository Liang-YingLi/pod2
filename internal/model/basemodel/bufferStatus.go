package basemodel

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type BufferStatus struct {
	ID         uint   `json:"id" gorm:"primaryKey"`
	DeviceID   string `json:"deviceId"`   // 设备ID
	DeviceType string `json:"deviceType"` // 设备类型

	WriteAliveCount   string `json:"writeAliveCount"`
	WriteWarningCode1 string `json:"writeWarningCode1"`
	WriteAlarmCode1   string `json:"writeAlarmCode1"`

	WriteTaskStatus    BufferPortStatus `json:"writeTaskStatus"`
	WriteTaskCode      BufferPortStatus `json:"writeTaskCode"`
	WriteAgvCode       BufferPortStatus `json:"writeAgvCode"`
	WriteAgvArrived    BufferPortStatus `json:"writeAgvArrived"`
	WriteMcsTaskCancel string           `json:"writeMcsTaskCancel"`

	ReadAliveCount   string `json:"readAliveCount"`   // 读取plc的心跳，然后发MCS。在线的值=1，离线=0
	ReadUsableStatus string `json:"readUsableStatus"` // 1：可用 2：不可用 == PlcNetStatus与 MidWareNetStatus 均不可用
	ReadWarningCode1 string `json:"readWarningCode1"`
	ReadWarningCode2 string `json:"readWarningCode2"`
	ReadAlarmCode1   string `json:"readAlarmCode1"`
	ReadAlarmCode2   string `json:"readAlarmCode2"`

	ReadTaskCall      BufferPortStatus `json:"readTaskCall"`      // 任务需要的物料类型
	ReadLoadType      BufferPortStatus `json:"readLoadType"`      // 任务类型
	ReadMaterialType  BufferPortStatus `json:"readMaterialType"`  // 物料类型
	ReadTaskStatus    BufferPortStatus `json:"readTaskStatus"`    // 任务状态
	ReadMcsTaskCancel string           `json:"readMcsTaskCancel"` // 任务取消需求 0:无、1:取消

	CreateTime  time.Time      `json:"createTime" gorm:"not null"`
	UpdateTime  time.Time      `json:"updateTime"`
	DeletedTime gorm.DeletedAt `json:"deletedTime"`
}

type BufferPortStatus struct {
	FG11 string `json:"FG11"`
	FG12 string `json:"FG12"`
	FD21 string `json:"FD21"`
	FD22 string `json:"FD22"`
}

// Scan 是将数据库中拿出来的数据解析成自定义的数据类型
func (bufferPortStatus *BufferPortStatus) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal BufferPortStatus value:", value))
	}
	err := json.Unmarshal(bytes, bufferPortStatus)
	return err
}

// Value 将自定义的数据类型存入数据库时进行处理
func (bufferPortStatus BufferPortStatus) Value() (driver.Value, error) {
	str, err := json.Marshal(bufferPortStatus)
	if err != nil {
		return nil, err
	}
	return string(str), nil
}
