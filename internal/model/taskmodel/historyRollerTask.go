package taskmodel

import (
	"time"

	"pod2/internal/model/commonmodel"

	"gorm.io/gorm"
)

type HistoryRollerTask struct {
	ID               uint               `json:"id" gorm:"primaryKey"`
	RollerTaskID     string             `json:"rollerTaskId"`     //滚筒任务ID
	RollerTaskStatus string             `json:"rollerTaskStatus"` //滚筒任务状态 Docking DockingCompleted
	RollerTaskType   string             `json:"rollerTaskType"`   //滚筒任务类型  // 1 上料 2 下料
	RollerID         string             `json:"RollerId"`         //滚筒IDSubTaskId  string `json:"subTaskId" gorm:"column:subTaskId"`                      //子任务模版ID
	MainTaskID       string             `json:"mainTaskId"`       //对应主任务ID
	FinishFloors     FinishFloors       `json:"finishFloors"`     //哪一层。none、docking、finish
	ExecuteFloors    commonmodel.Floors `json:"executeFloors"`    //分配Roller可以执行的Floor
	CreateTime       time.Time          `json:"createTime" gorm:"not null"`
	UpdateTime       time.Time          `json:"updateTime"`
	DeletedTime      gorm.DeletedAt     `json:"deletedTime"`
}
