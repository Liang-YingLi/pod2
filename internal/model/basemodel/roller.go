package basemodel

import (
	"time"

	"pod2/internal/model/commonmodel"

	"gorm.io/gorm"
)

type Roller struct {
	ID                            uint               `json:"id" gorm:"primaryKey"`
	RollerID                      string             `json:"rollerId"`                      // 滚筒ID
	RollerIP                      string             `json:"rollerIp"`                      // 滚筒IP
	BindAgvID                     string             `json:"bindAgvId"`                     // 绑定的agvID
	UpperFloor                    *int32             `json:"upperFloor"`                    // 上层滚筒 -1:无料 1:有料
	LowerFloor                    *int32             `json:"lowerFloor"`                    // 下层滚筒  -1: 无料 1:有料
	Floors                        commonmodel.Floors `json:"floors"`                        // []FloorStatus 那一层是什么物料类型 FloorId StuffType
	EnableStatus                  int32              `json:"enableStatus"`                  // 前端页面控制，是否可用。可用：1、禁用：-1。禁用后，不会再接任务，但进行中的任务，会做完
	MidWareNetStatus              int8               `json:"midWareNetStatus"`              // 1:正常 2: 不正常 = OnlineStatus(PI的心跳) mid_ware_net_status
	PlcNetStatus                  int8               `json:"plcNetStatus"`                  //PLC掉线 1:正常 2:不正常 = UsableStatus
	UsableStatus                  int8               `json:"usableStatus"`                  // 1：可用 2：不可用 = Enable(PLC不可用) == PlcNetStatus
	BufferDownVulcanTaskLimitNum  int8               `json:"bufferDownVulcanTaskLimitNum"`  // buffer下料，testOk+testNg的Vulcan
	BufferDownUmbrielTaskLimitNum int8               `json:"bufferDownUmbrielTaskLimitNum"` // buffer下料，testOk+testNg的Umbriel
	LifterDownVulcanTaskLimitNum  int8               `json:"lifterDownVulcanTaskLimitNum"`  // lifter下料，waitTest的Vulcan
	LifterDownUmbrielTaskLimitNum int8               `json:"lifterDownUmbrielTaskLimitNum"` // lifter下料，waitTest的Umbriel
	MaterialTypeLimit             int8               `json:"materialTypeLimit"`             // 1：只做Vulcan 2：只做Umbriel
	CreateTime                    time.Time          `json:"createTime" gorm:"not null"`
	UpdateTime                    time.Time          `json:"updateTime"`
	DeletedTime                   gorm.DeletedAt     `json:"deletedTime"`
}
