package notify

import (
	"pod2/internal/biz/rcs"
	"pod2/internal/biz/repair"
	"pod2/internal/biz/repo"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/biz/taskhandler"
)

type Handler struct {
	portRepo               repo.PortRepo
	workerRepo             repo.WorkerRepo
	mainTaskRepo           repo.MainTaskRepo
	portDemandRepo         repo.PortDemandRepo
	rollerRepo             repo.RollerRepo
	bufferRepo             repo.BufferRepo
	lifterRepo             repo.LifterRepo
	deviceWarningAlarmRepo repo.DeviceWarningAlarmRepo
	rollerStatusRepo       repo.RollerStatusRepo
	agvRepo                repo.AgvRepo
	bufferStatusRepo       repo.BufferStatusRepo
	lifterStatusRepo       repo.LifterStatusRepo
	rollerTaskRepo         repo.RollerTaskRepo
	tcsTaskRepo            repo.TcsTaskRepo
	agvTaskRepo            repo.AgvTaskRepo
	taskHandler            *taskhandler.Service
	taskFSM                taskfsm.StateMachine
	rcs                    *rcs.Service
	repair                 *repair.Service
	bountyRepo             repo.BountyMissionRepo
}

func NewHandler(portRepo repo.PortRepo, workerRepo repo.WorkerRepo, mainTaskRepo repo.MainTaskRepo, portDemandRepo repo.PortDemandRepo, rollerRepo repo.RollerRepo, bufferRepo repo.BufferRepo, lifterRepo repo.LifterRepo, deviceWarningAlarmRepo repo.DeviceWarningAlarmRepo, rollerStatusRepo repo.RollerStatusRepo, agvRepo repo.AgvRepo, bufferStatusRepo repo.BufferStatusRepo, lifterStatusRepo repo.LifterStatusRepo, rollerTaskRepo repo.RollerTaskRepo, tcsTaskRepo repo.TcsTaskRepo, agvTaskRepo repo.AgvTaskRepo, taskHandler *taskhandler.Service, taskFSM taskfsm.StateMachine, rcs *rcs.Service, repair *repair.Service, bountyRepo repo.BountyMissionRepo) *Handler {
	return &Handler{
		portRepo:               portRepo,
		workerRepo:             workerRepo,
		mainTaskRepo:           mainTaskRepo,
		portDemandRepo:         portDemandRepo,
		rollerRepo:             rollerRepo,
		bufferRepo:             bufferRepo,
		lifterRepo:             lifterRepo,
		deviceWarningAlarmRepo: deviceWarningAlarmRepo,
		rollerStatusRepo:       rollerStatusRepo,
		agvRepo:                agvRepo,
		bufferStatusRepo:       bufferStatusRepo,
		lifterStatusRepo:       lifterStatusRepo,
		rollerTaskRepo:         rollerTaskRepo,
		tcsTaskRepo:            tcsTaskRepo,
		agvTaskRepo:            agvTaskRepo,
		taskHandler:            taskHandler,
		taskFSM:                taskFSM,
		rcs:                    rcs,
		repair:                 repair,
		bountyRepo:             bountyRepo,
	}
}
