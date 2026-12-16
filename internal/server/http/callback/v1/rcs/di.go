package rcs

import (
	"pod2/internal/biz/repair"
	"pod2/internal/biz/repo"
	"pod2/internal/biz/taskfsm"
)

type Handler struct {
	agvRepo                 repo.AgvRepo
	portRepo                repo.PortRepo
	mainTaskRepo            repo.MainTaskRepo
	agvTaskRepo             repo.AgvTaskRepo
	agvIdleScheduleTaskRepo repo.AgvIdleScheduleTaskRepo
	repair                  *repair.Service
	taskFSM                 taskfsm.StateMachine
}

func NewHandler(agvRepo repo.AgvRepo, portRepo repo.PortRepo, mainTaskRepo repo.MainTaskRepo, agvTaskRepo repo.AgvTaskRepo, agvIdleScheduleTaskRepo repo.AgvIdleScheduleTaskRepo, repair *repair.Service, taskFSM taskfsm.StateMachine) *Handler {
	return &Handler{
		agvRepo:                 agvRepo,
		portRepo:                portRepo,
		mainTaskRepo:            mainTaskRepo,
		agvTaskRepo:             agvTaskRepo,
		agvIdleScheduleTaskRepo: agvIdleScheduleTaskRepo,
		repair:                  repair,
		taskFSM:                 taskFSM,
	}
}
