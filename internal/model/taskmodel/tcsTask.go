package taskmodel

import (
	"time"

	"pod2/internal/model/commonmodel"

	"gorm.io/gorm"
)

// Buffer设备任务模型
type TcsTask struct {
	ID             uint               `json:"id" gorm:"primaryKey"`
	TcsTaskID      string             `json:"tcsTaskId"`                                         //料口任务ID
	DeviceID       string             `json:"deviceId"`                                          //BufferID、BindID
	DeviceType     string             `json:"deviceType"`                                        //设备类型
	PortID         string             `json:"portId"`                                            //料口ID
	PortTaskStatus string             `json:"portTaskStatus"`                                    //料口任务状态
	PortTaskType   string             `json:"portTaskType"`                                      //料口任务类型
	TaskStatus     string             `json:"taskStatus"`                                        //任务状态，和通讯表对应。还是应该把buffer、lifter的任务表分开比较好
	ExecuteFloors  commonmodel.Floors `json:"executeFloors"`                                     //分配执行任务的层数
	FinishFloors   FinishFloors       `json:"finishFloors"`                                      //哪一层。finish还是None
	MainTaskID     string             `json:"mainTaskId" gorm:"index:idx_tcs_task_main_task_id"` //对应主任务ID

	CreateTime  time.Time      `json:"createTime" gorm:"not null"`
	UpdateTime  time.Time      `json:"updateTime"`
	DeletedTime gorm.DeletedAt `json:"deletedTime"`
}
