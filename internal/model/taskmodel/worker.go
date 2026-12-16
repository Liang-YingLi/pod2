package taskmodel

import (
	"time"

	"pod2/internal/model/commonmodel"

	"gorm.io/gorm"
)

type Worker struct {
	ID           uint               `json:"id" gorm:"primaryKey"`
	WorkerID     string             `json:"workerId" gorm:"not null"`     //Worker的id
	AgvID        string             `json:"agvId" gorm:"not null"`        //AGV的ID
	VehiclesID   string             `json:"vehiclesId" gorm:"not null"`   //载具ID
	VehiclesType string             `json:"vehiclesType" gorm:"not null"` //载具类型:roller、双层Roller、货架等
	Status       string             `json:"status"`                       //Worker状态：waiting,working,abnormal(异常), LowBattery(电量不足),disconnect(掉线)等
	Floors       commonmodel.Floors `json:"floors" gorm:"not null"`       //那一层？是什么物料类型？复制Roller中的Floors,开始建数据的时候
	CreateTime   time.Time          `json:"createTime" gorm:"not null"`
	UpdateTime   time.Time          `json:"updateTime"`
	DeletedTime  gorm.DeletedAt     `json:"deletedTime"`
}
