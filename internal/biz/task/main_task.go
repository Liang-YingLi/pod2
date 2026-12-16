// Package task contains task use cases.
package task

import (
	"context"
	"time"

	taskrepo "pod2/internal/biz/repo"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/biz/taskhandler"
)

type Floor struct {
	Floor string
}

type MainTask struct {
	MainTaskID     string
	Status         string
	CancelReason   string
	TaskType       string
	DeviceID       string
	PortID         string
	AgvID          string
	RollerID       string
	Caller         string
	ExecuteFloors  []Floor
	RcsUUID        string
	RollerTaskFrom string
	TcsTaskFrom    string
	RcsStartTime   time.Time
}

type MainTaskRepo interface {
	ListMainTasks(ctx context.Context, taskID string, agvID string) ([]*MainTask, error)
}

type Usecase struct {
	queryRepo     MainTaskRepo
	mainTaskRepo  taskrepo.MainTaskRepo
	agvTaskRepo   taskrepo.AgvTaskRepo
	timeLimitRepo taskrepo.TimeLimitRepo
	taskFSM       taskfsm.StateMachine
	taskHandler   *taskhandler.Service
}

func NewUsecase(
	queryRepo MainTaskRepo,
	mainTaskRepo taskrepo.MainTaskRepo,
	agvTaskRepo taskrepo.AgvTaskRepo,
	timeLimitRepo taskrepo.TimeLimitRepo,
	taskFSM taskfsm.StateMachine,
	taskHandler *taskhandler.Service,
) *Usecase {
	return &Usecase{
		queryRepo:     queryRepo,
		mainTaskRepo:  mainTaskRepo,
		agvTaskRepo:   agvTaskRepo,
		timeLimitRepo: timeLimitRepo,
		taskFSM:       taskFSM,
		taskHandler:   taskHandler,
	}
}

func (u *Usecase) ListMainTasks(ctx context.Context, taskID string, agvID string) ([]*MainTask, error) {
	return u.queryRepo.ListMainTasks(ctx, taskID, agvID)
}
