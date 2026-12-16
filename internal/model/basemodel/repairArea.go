package basemodel

import (
	"time"

	"gorm.io/gorm"
)

// RepairArea 维修区位置
type RepairArea struct {
	ID uint `json:"id" gorm:"primaryKey"`
	//LocationName   string         `json:"location_name"`
	RepairLocation string         `json:"repairLocation"`
	TaskNum        int8           `json:"TaskNum"`
	CreateTime     time.Time      `json:"createTime" gorm:"not null"`
	UpdateTime     time.Time      `json:"updateTime"`
	DeletedTime    gorm.DeletedAt `json:"deletedTime"`
}
