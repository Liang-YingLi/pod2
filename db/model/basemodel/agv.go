package basemodel

import (
	"time"

	"gorm.io/gorm"
)

type Agv struct {
	ID              uint           `json:"id" gorm:"primaryKey"` //主键ID
	AgvID           string         `json:"agvId"`                //小车ID
	Lock            int8           `json:"lock"`                 //小车是否锁定 1 锁 -1 无锁
	IsIdleSchedule  int8           `json:"isIdleSchedule"`
	StayPointA      string         `json:"stayPointA"`
	StayPointB      string         `json:"stayPointB"`
	StayPointC      string         `json:"stayPointC"`
	CurrentPosition string         `json:"currentPosition"`
	CreateTime      time.Time      `json:"createTime" gorm:"not null"`
	UpdateTime      time.Time      `json:"updateTime"`
	DeletedTime     gorm.DeletedAt `json:"deletedTime"`
}
