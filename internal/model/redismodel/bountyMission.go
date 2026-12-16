package redismodel

import (
	"time"

	"pod2/internal/model/commonmodel"
)

type BountyMission struct {
	MainTaskID string             `json:"mainTaskId"` //任务Id
	TaskType   string             `json:"taskType"`   // 任务类型
	Priority   int8               `json:"priority"`   // 任务优先级
	PortID     string             `json:"portId"`     // 料口Id
	Caller     string             `json:"caller"`
	InitBounty float64            `json:"initBounty"` // 初始赏金值（优先级 * 时间）
	Floors     commonmodel.Floors `json:"floors"`     //任务的Floors状态
	CreateTime time.Time          `json:"createTime"` // 任务创建时间
}
