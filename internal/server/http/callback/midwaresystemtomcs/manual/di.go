package manual

import (
	"pod2/internal/biz/rcs"
	"pod2/internal/biz/repair"
	"pod2/internal/biz/repo"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/biz/taskhandler"
)

type Handler struct {
	rollerRepo     repo.RollerRepo
	mainTaskRepo   repo.MainTaskRepo
	tcsTaskRepo    repo.TcsTaskRepo
	rollerTaskRepo repo.RollerTaskRepo
	agvTaskRepo    repo.AgvTaskRepo
	taskHandler    *taskhandler.Service
	taskFSM        taskfsm.StateMachine
	repair         *repair.Service
	rcs            *rcs.Service
}

func NewHandler(rollerRepo repo.RollerRepo, mainTaskRepo repo.MainTaskRepo, tcsTaskRepo repo.TcsTaskRepo, rollerTaskRepo repo.RollerTaskRepo, agvTaskRepo repo.AgvTaskRepo, taskHandler *taskhandler.Service, taskFSM taskfsm.StateMachine, repair *repair.Service, rcs *rcs.Service) *Handler {
	return &Handler{
		rollerRepo:     rollerRepo,
		mainTaskRepo:   mainTaskRepo,
		tcsTaskRepo:    tcsTaskRepo,
		rollerTaskRepo: rollerTaskRepo,
		agvTaskRepo:    agvTaskRepo,
		taskHandler:    taskHandler,
		taskFSM:        taskFSM,
		repair:         repair,
		rcs:            rcs,
	}
}
