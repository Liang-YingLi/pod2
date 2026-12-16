package vo

import (
	"pod2/internal/model/commonmodel"
	"pod2/internal/model/taskmodel"
)

type AgvModelBody struct {
	AgvCode              string                     `json:"agvCode"`              //AGV 编号，填写表示指定某一编号的 AGV 执行该任务
	MainTaskID           string                     `json:"mainTaskId"`           //主任务ID
	TaskType             string                     `json:"taskTyp"`              // RCS任务类型 = 主任务类型
	Priority             int8                       `json:"priority"`             // 优先级
	FromPosition         taskmodel.PositionCodePath `json:"fromPosition"`         // 设备位置
	ManualRepairPosition taskmodel.PositionCodePath `json:"manualRepairPosition"` // sn码扫描位置
	ToPosition           taskmodel.PositionCodePath `json:"toPosition"`           // 暂驻点位置
	ExecuteFloors        commonmodel.Floors         `json:"executeFloors"`
}

type RollerModelBody struct {
	MainTaskID    string                 `json:"mainTaskId"` //主任务ID
	RollerID      string                 `json:"RollerId"`
	Floor         int8                   `json:"floor"`
	TaskType      string                 `json:"taskType"`
	ExecuteFloors commonmodel.Floors     `json:"executeFloors"` //分配Roller可以执行的Floor
	FinishFloors  taskmodel.FinishFloors `json:"finishFloors"`  //哪一层。Ok还是None
}

// TcsModelBody tcs：buffer和RGV交互系统。只用管buffer的API
type TcsModelBody struct {
	MainTaskID    string                 `json:"mainTaskId"` //主任务ID
	DeviceID      string                 `json:"deviceId"`
	DeviceType    string                 `json:"deviceType"`
	PortID        string                 `json:"portId"` // 指定那个料口Id
	Floor         int8                   `json:"floor"`
	TaskType      string                 `json:"taskType"`      // 任务类型
	ExecuteFloors commonmodel.Floors     `json:"executeFloors"` //分配Roller可以执行的Floor
	FinishFloors  taskmodel.FinishFloors `json:"finishFloors"`  //哪一层。finish还是None
}

type GenTaskErrInfo struct {
	ObjectType string `json:"objectType"`
	ObjectID   string `json:"objectID"`
	ErrInfo    error  `json:"errInfo"`
}
