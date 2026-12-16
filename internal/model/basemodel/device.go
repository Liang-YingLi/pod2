package basemodel

import (
	"time"

	"gorm.io/gorm"
)

// 机台、自动门、电梯等设备  (全都只需要查找这个表就可以进行)
type Device struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Type        string         `json:"type"`   //设备类型 ex: "Buffer","Roller"
	BindID      string         `json:"bindId"` //绑定设备id
	CreateTime  time.Time      `json:"createTime" gorm:"not null"`
	UpdateTime  time.Time      `json:"updateTime"`
	DeletedTime gorm.DeletedAt `json:"deletedTime"`
}
