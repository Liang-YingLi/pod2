package repo

import (
	"context"
	"fmt"
	"time"

	"pod2/internal/model/commonmodel"
	"pod2/internal/model/taskmodel"
)

type SubtaskAgvInput struct {
	AgvCode              string
	RcsStartTime         time.Time
	AgvTaskID            string
	TaskType             string
	Priority             int8
	ManualRepairPosition taskmodel.PositionCodePath
	FromPosition         taskmodel.PositionCodePath
	ToPosition           taskmodel.PositionCodePath
	Path                 taskmodel.Path
	MainTaskID           string
}

type SubtaskRollerInput struct {
	MainTaskID    string
	RollerID      string
	RollerTaskID  string
	TaskType      string
	ExecuteFloors commonmodel.Floors
	FinishFloors  taskmodel.FinishFloors
}

type SubtaskTcsInput struct {
	MainTaskID    string
	DeviceID      string
	DeviceType    string
	PortID        string
	TcsTaskID     string
	TaskType      string
	ExecuteFloors commonmodel.Floors
	FinishFloors  taskmodel.FinishFloors
}

type SubtaskCommitInput struct {
	MainTaskID     string
	RcsUUID        string
	RollerTaskFrom string
	TcsTaskFrom    string
	Agv            SubtaskAgvInput
	Roller         SubtaskRollerInput
	Tcs            SubtaskTcsInput
}

type SubtaskCommitStage string

const (
	SubtaskStageAgv        SubtaskCommitStage = "agv_task"
	SubtaskStageRoller     SubtaskCommitStage = "roller_task"
	SubtaskStageTcs        SubtaskCommitStage = "tcs_task"
	SubtaskStageTransition SubtaskCommitStage = "main_task"
)

type SubtaskPersistError struct {
	Stage  SubtaskCommitStage
	TaskID string
	Err    error
}

func (e *SubtaskPersistError) Error() string {
	return fmt.Sprintf("persist %s %s: %v", e.Stage, e.TaskID, e.Err)
}

func (e *SubtaskPersistError) Unwrap() error {
	return e.Err
}

type SubtaskCommitRepo interface {
	CommitGeneratedSubtasks(ctx context.Context, input SubtaskCommitInput) error
}
