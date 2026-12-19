package taskmodel

import "time"

const (
	TaskCommandStatusPending        = "pending"
	TaskCommandStatusProcessing     = "processing"
	TaskCommandStatusRetry          = "retry"
	TaskCommandStatusSucceeded      = "succeeded"
	TaskCommandStatusFailed         = "failed"
	TaskCommandStatusManualRequired = "manual_required"
	TaskCommandStatusCancelled      = "cancelled"

	TaskCommandStageGenerate = "generate"
	TaskCommandStageDock     = "dock"
	TaskCommandStageCancel   = "cancel"

	TaskCommandActionCreateRoller = "create_roller"
	TaskCommandActionCreateTcs    = "create_tcs"
	TaskCommandActionCreateAgv    = "create_agv"
	TaskCommandActionDockRoller   = "dock_roller"
	TaskCommandActionDockTcs      = "dock_tcs"
	TaskCommandActionCancelRoller = "cancel_roller"
	TaskCommandActionCancelTcs    = "cancel_tcs"
	TaskCommandActionCancelAgv    = "cancel_agv"

	TaskCommandDefaultMaxAttempts = 3
)

type TaskCommand struct {
	ID              uint       `json:"id" gorm:"primaryKey"`
	CommandKey      string     `json:"commandKey" gorm:"size:191;uniqueIndex:uniq_task_command_key"`
	MainTaskID      string     `json:"mainTaskId" gorm:"size:64;index:idx_task_command_main_task"`
	Stage           string     `json:"stage" gorm:"size:32;index:idx_task_command_stage"`
	Action          string     `json:"action" gorm:"size:32"`
	TargetType      string     `json:"targetType" gorm:"size:32"`
	TargetID        string     `json:"targetId" gorm:"size:64"`
	IdempotencyCode string     `json:"idempotencyCode" gorm:"size:128"`
	Payload         string     `json:"payload" gorm:"type:longtext"`
	Result          string     `json:"result" gorm:"type:longtext"`
	Status          string     `json:"status" gorm:"size:32;index:idx_task_command_status_next,priority:1"`
	Attempts        int        `json:"attempts"`
	NextRetryAt     time.Time  `json:"nextRetryAt" gorm:"index:idx_task_command_status_next,priority:2"`
	LastError       string     `json:"lastError" gorm:"type:text"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	FinishedAt      *time.Time `json:"finishedAt"`
}
