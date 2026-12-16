package taskmodel

import (
	"time"

	"gorm.io/gorm"
)

type HistoryAgvTask struct {
	ID                   uint             `json:"id" bson:"id" gorm:"primaryKey"`
	AgvTaskID            string           `json:"agvTaskId" bson:"agvTaskId" `
	AgvCode              string           `json:"agvCode" bson:"agvCode" `
	Priority             int8             `json:"priority" bson:"priority" `         // 优先级
	TaskStatus           string           `json:"taskStatus" bson:"taskStatus" `     //自定义agv任务状态
	TaskType             string           `json:"taskType" bson:"taskType" `         // MoveToPort、LeavePort(待定:考虑到情景中子任务的使用时) 普通就直接上料、下料任务
	StartTime            time.Time        `json:"startTime" bson:"startTime" `       // 开始时间
	ManualRepairPosition PositionCodePath `json:"manualRepairPosition"`              // sn码扫描位置
	FromPosition         PositionCodePath `json:"fromPosition" bson:"fromPosition" ` // 当前Agv任务分配AGV的位置   type:00
	ToPosition           PositionCodePath `json:"toPosition" bson:"toPosition" `     // AGV任务要抵达的位置（即去料口的位置）  type：04
	Path                 Path             `json:"path" bson:"path" `                 // 从FromPosition到ToPosition的路径，对应到生成AGV任务的PositionCodePath字段的值
	MainTaskID           string           `json:"mainTaskId" bson:"mainTaskId"`      //对应主任务ID
	CreateTime           time.Time        `json:"createTime" bson:"createTime" gorm:"not null"`
	ArrivalTime          *time.Time       `json:"arrivalTime"`
	UpdateTime           time.Time        `json:"updateTime" bson:"updateTime" `
	DeletedTime          gorm.DeletedAt   `json:"deletedTime" bson:"deletedTime" `
}
