package taskmodel

import (
	"time"

	"gorm.io/gorm"

	"pod2/internal/model/commonmodel"
)

type MainTask struct {
	ID               uint               `json:"id" gorm:"primaryKey"`
	MainTaskID       string             `json:"mainTaskId" gorm:"index:idx_main_task_main_task_id"`              //主任务ID
	Status           string             `json:"status" gorm:"index:idx_main_task_status_update_time,priority:1"` //主任务状态 --任务执行状态 Raw、Dispatched、AgvMoving、AgvArrived、Docking、DockingCompleted、AgvContinue、Finished
	CancelReason     string             `json:"cancelReason" gorm:"type:longtext"`                               //取消原因(可为空)
	TaskType         string             `json:"taskType"`                                                        //任务类型 Give_OK, Down_OK（待定：他也决定了AGV任务的PositionCodePath设定）
	DeviceID         string             `json:"deviceId"`                                                        //设备ID
	PortID           string             `json:"portId"`                                                          //buffer机料口ID
	AgvID            string             `json:"agvId"`                                                           //AGV车辆ID
	RollerID         string             `json:"RollerId"`                                                        //滚筒ID
	Floors           commonmodel.Floors `json:"floors"`                                                          // 当前任务是需要那几层的什么类型的物料
	Caller           string             `json:"caller"`                                                          //呼叫者:人工、Buffer、lifter类型
	PortFloor        int8               `json:"portFloor"`                                                       // 料口的那一层 1下 2上 3全部
	ExecuteFloors    commonmodel.Floors `json:"executeFloors"`                                                   //分配Roller可以执行的Floor
	AgvTaskID        string             `json:"agvTaskId"`                                                       //AGV任务ID
	RcsUUID          string             `json:"rcsUuid"`                                                         //RCS任务UUID
	RollerTaskID     string             `json:"rollerTaskId"`
	RollerTaskFrom   string             `json:"rollerTaskFrom"` //RollerTaskFrom  roller返回的
	TcsTaskID        string             `json:"tcsTaskId"`
	TcsTaskFrom      string             `json:"tcsTaskFrom"` //Tcs返回的
	TaskCancelStatus int                `json:"taskCancelStatus"`
	RepeatCount      int                `json:"repeatCount"` //重发次数
	Priority         int8               `json:"priority"`
	BountyCount      float64            `json:"bountyCount"`  //赏金值
	RcsStartTime     time.Time          `json:"rcsStartTime"` //RCS开始时间
	DockingStart     time.Time          `json:"dockingStart"` //对接开始时间

	CreateTime  time.Time      `json:"createTime" gorm:"not null"`
	UpdateTime  time.Time      `json:"updateTime" gorm:"index:idx_main_task_status_update_time,priority:2"`
	DeletedTime gorm.DeletedAt `json:"deletedTime"`
}
