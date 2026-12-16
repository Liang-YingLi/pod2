package basemodel

import (
	"time"

	"gorm.io/gorm"
)

type LifterStatus struct {
	ID         uint   `json:"id" gorm:"primaryKey"`
	DeviceID   string `json:"deviceId"`
	DeviceType string `json:"deviceType"`

	WriteAliveCount   string `json:"writeAliveCount"`
	WriteWarningCode1 string `json:"writeWarningCode1"`
	WriteAlarmCode1   string `json:"writeAlarmCode1"`

	WriteTaskStatus       string `json:"writeTaskStatus"`
	WriteTaskCode         string `json:"writeTaskCode"`
	WriteAgvWorkFloor     string `json:"writeAgvWorkFloor"`
	WriteAgvCode          string `json:"writeAgvCode"`
	WriteAgvArrived       string `json:"writeAgvArrived"`
	WriteMcsTaskCancel    string `json:"writeMcsTaskCancel"`
	WritePlcAutoTaskAbort string `json:"writePlcAutoTaskAbort"`

	ReadAliveCount   string `json:"readAliveCount"`   // 读取plc的心跳，然后发MCS。在线的值=1，离线=0
	ReadUsableStatus string `json:"readUsableStatus"` // 1:可用、2:不可用  == PlcNetStatus与 MidWareNetStatus 均不可用
	ReadWarningCode1 string `json:"readWarningCode1"`
	ReadWarningCode2 string `json:"readWarningCode2"`
	ReadAlarmCode1   string `json:"readAlarmCode1"`
	ReadAlarmCode2   string `json:"readAlarmCode2"`
	ReadAlarmCode3   string `json:"readAlarmCode3"`
	ReadAlarmCode4   string `json:"readAlarmCode4"`
	ReadAlarmCode5   string `json:"readAlarmCode5"`

	ReadCallFloor        string `json:"readCallFloor"`     // 任务呼叫的层数
	ReadLoadType         string `json:"readLoadType"`      // 任务类型
	ReadMaterialType     string `json:"readMaterialType"`  // 物料类型
	ReadTaskStatus       string `json:"readTaskStatus"`    // 任务状态
	ReadMcsTaskCancel    string `json:"readMcsTaskCancel"` // 任务取消需求 0:无、1:取消
	ReadPlcAutoTaskAbort string `json:"readPlcAutoTaskAbort"`

	CreateTime  time.Time      `json:"createTime" gorm:"not null"`
	UpdateTime  time.Time      `json:"updateTime"`
	DeletedTime gorm.DeletedAt `json:"deletedTime"`
}
