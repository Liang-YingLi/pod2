package taskmodel

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type AgvTask struct {
	ID                   uint             `json:"id" bson:"id" gorm:"primaryKey"`
	AgvTaskID            string           `json:"agvTaskId" bson:"agvTaskId" `
	AgvCode              string           `json:"agvCode" bson:"agvCode" `
	Priority             int8             `json:"priority" bson:"priority" `                                           // 优先级
	TaskStatus           string           `json:"taskStatus" bson:"taskStatus" `                                       //自定义agv任务状态
	TaskType             string           `json:"taskType" bson:"taskType" `                                           // MoveToPort、LeavePort(待定:考虑到情景中子任务的使用时) 普通就直接上料、下料任务
	StartTime            time.Time        `json:"startTime" bson:"startTime" `                                         // 开始时间
	ManualRepairPosition PositionCodePath `json:"manualRepairPosition"`                                                // sn码扫描位置
	FromPosition         PositionCodePath `json:"fromPosition" bson:"fromPosition" `                                   // 当前Agv任务分配AGV的位置   type:00
	ToPosition           PositionCodePath `json:"toPosition" bson:"toPosition" `                                       // AGV任务要抵达的位置（即去料口的位置）  type：04
	Path                 Path             `json:"path" bson:"path" `                                                   // 从FromPosition到ToPosition的路径，对应到生成AGV任务的PositionCodePath字段的值
	MainTaskID           string           `json:"mainTaskId" bson:"mainTaskId" gorm:"index:idx_agv_task_main_task_id"` //对应主任务ID
	CreateTime           time.Time        `json:"createTime" bson:"createTime" gorm:"not null"`
	ArrivalTime          *time.Time       `json:"arrivalTime"`
	UpdateTime           time.Time        `json:"updateTime" bson:"updateTime" `
	DeletedTime          gorm.DeletedAt   `json:"deletedTime" bson:"deletedTime" `
}

type PositionCodePath struct {
	PositionCode string `json:"positionCode" bson:"positionCode"`
	Type         string `json:"type" bson:"type"`
}

// Scan 是将数据库中拿出来的数据解析成自定义的数据类型
func (positionCodePath *PositionCodePath) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal PositionCodePath value:", value))
	}
	err := json.Unmarshal(bytes, positionCodePath)
	return err
}

// Value 将自定义的数据类型存入数据库时进行处理
func (positionCodePath PositionCodePath) Value() (driver.Value, error) {
	str, err := json.Marshal(positionCodePath)
	if err != nil {
		return nil, err
	}
	return string(str), nil
}

type Path []map[string]string

func (path *Path) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal []map[string]string value:", value))
	}
	err := json.Unmarshal(bytes, path)
	return err
}

// Value 将自定义的数据类型存入数据库时进行处理
func (path Path) Value() (driver.Value, error) {
	str, err := json.Marshal(path) //将p序列化为json格式
	if err != nil {
		return nil, err
	}
	return string(str), nil
}
