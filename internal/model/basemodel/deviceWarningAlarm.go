package basemodel

import (
	"time"

	"gorm.io/gorm"
)

type DeviceWarningAlarm struct {
	ID         uint   `json:"id" gorm:"column:primaryKey"`
	DeviceType string `json:"deviceType"`
	DeviceID   string `json:"deviceId" `

	WriteWarningCode1 string `json:"writeWarningCode1"`
	WriteAlarmCode1   string `json:"writeAlarmCode1"`

	ReadWarningCode1 string `json:"readWarningCode1"`
	ReadWarningCode2 string `json:"readWarningCode2"`
	ReadAlarmCode1   string `json:"readAlarmCode1"`
	ReadAlarmCode2   string `json:"readAlarmCode2"`
	ReadAlarmCode3   string `json:"readAlarmCode3"`
	ReadAlarmCode4   string `json:"readAlarmCode4"`
	ReadAlarmCode5   string `json:"readAlarmCode5"`

	CreateTime  time.Time      `json:"createTime" bson:"createTime" gorm:"not null"`
	UpdateTime  *time.Time     `json:"updateTime"`
	DeletedTime gorm.DeletedAt `json:"deletedTime" bson:"deletedTime"`
}
