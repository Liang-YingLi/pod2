package taskmodel

import (
	"time"

	"gorm.io/gorm"
)

type AgvIdleScheduleTask struct {
	ID          uint           `json:"id" bson:"id" gorm:"primaryKey"`
	AgvTaskID   string         `json:"agvTaskId" bson:"agvTaskId" `
	AgvCode     string         `json:"agvCode" bson:"agvCode" `
	TaskStatus  string         `json:"taskStatus" bson:"taskStatus" ` //自定义agv任务状态
	TaskType    string         `json:"taskType" bson:"taskType" `
	ToPosition  string         `json:"toPosition" bson:"toPosition" ` // AGV任务要抵达的位置
	ArrivalTime *time.Time     `json:"arrivalTime"`
	CreateTime  time.Time      `json:"createTime" bson:"createTime" gorm:"not null"`
	UpdateTime  time.Time      `json:"updateTime" bson:"updateTime" `
	DeletedTime gorm.DeletedAt `json:"deletedTime" bson:"deletedTime" `
}
