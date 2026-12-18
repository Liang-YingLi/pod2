package taskmodel

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/pkg/errors"

	"pod2/internal/model/commonmodel"

	"gorm.io/gorm"
)

type RollerTask struct {
	ID               uint               `json:"id" gorm:"primaryKey"`
	RollerTaskID     string             `json:"rollerTaskId"`                                         //滚筒任务ID
	RollerTaskStatus string             `json:"rollerTaskStatus"`                                     //滚筒任务状态 Docking DockingCompleted
	RollerTaskType   string             `json:"rollerTaskType"`                                       //滚筒任务类型  // 1 上料 2 下料
	RollerID         string             `json:"RollerId"`                                             //滚筒IDSubTaskId  string `json:"subTaskId" gorm:"column:subTaskId"`                      //子任务模版ID
	MainTaskID       string             `json:"mainTaskId" gorm:"index:idx_roller_task_main_task_id"` //对应主任务ID
	FinishFloors     FinishFloors       `json:"finishFloors"`                                         //哪一层。none、docking、finish
	ExecuteFloors    commonmodel.Floors `json:"executeFloors"`                                        //分配Roller可以执行的Floor
	CreateTime       time.Time          `json:"createTime" gorm:"not null"`
	UpdateTime       time.Time          `json:"updateTime"`
	DeletedTime      gorm.DeletedAt     `json:"deletedTime"`
}

type FinishFloors []FinishFloor

type FinishFloor struct {
	Floor        string `json:"floor"`        // 哪一层
	FinishStatus string `json:"finishStatus"` // 完成的状态。完成：Ok、没完成：None
}

// Scan 反序列化：从数据库读取
func (ffs *FinishFloors) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal Floors value:", value))
	}
	err := json.Unmarshal(bytes, ffs)
	return err
}

// Value 序列化：写入数据库
func (ffs FinishFloors) Value() (driver.Value, error) {
	str, err := json.Marshal(ffs)
	if err != nil {
		return nil, err
	}
	return string(str), nil
}
