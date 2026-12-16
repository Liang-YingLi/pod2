package basemodel

import (
	"time"

	"pod2/internal/model/commonmodel"

	"gorm.io/gorm"
)

// Port 料口信息,不管这个料口有几层
type Port struct {
	ID             uint               `json:"id" gorm:"primaryKey"`
	PortID         string             `json:"portId"`       //料口名称 ex:FULP001
	LOCK           int8               `json:"lock"`         //料口锁定 ex: -1/1 -> -1:未锁定 1:锁定
	Status         int8               `json:"status"`       //料口状态  决定是否有任务需求，TCS告知MCS有任务需求，更新其值  -1:无 1:有
	PortLocation   string             `json:"portLocation"` //位置 ex: 123000AA564013
	LoadType       string             `json:"loadType"`     // 当前料口执行上料还是下料任务 1:下料 2:上料
	Floors         commonmodel.Floors `json:"floors"`       //哪一层？是什么类型的料？
	RepairLocation string             `json:"repairLocation"`
	CreateTime     time.Time          `json:"createTime" gorm:"not null"`
	UpdateTime     time.Time          `json:"updateTime"`
	DeletedTime    gorm.DeletedAt     `json:"deletedTime"`
}
