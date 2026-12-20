package taskhandler

import (
	"pod2/internal/biz/rcs"
	"pod2/internal/biz/repair"
	"pod2/internal/biz/repo"
	"pod2/internal/biz/roller"
	"pod2/internal/biz/sharebountypool"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/biz/tcs"
)

const taskStageConcurrency = 4

type Service struct {
	portRepo         repo.PortRepo
	rollerRepo       repo.RollerRepo
	bufferRepo       repo.BufferRepo
	lifterRepo       repo.LifterRepo
	lifterStatusRepo repo.LifterStatusRepo
	mainTaskRepo     repo.MainTaskRepo
	tcsTaskRepo      repo.TcsTaskRepo
	workerRepo       repo.WorkerRepo
	rollerTaskRepo   repo.RollerTaskRepo
	repairAreaRepo   repo.RepairAreaRepo
	agvTaskRepo      repo.AgvTaskRepo
	timeLimitRepo    repo.TimeLimitRepo
	agvRepo          repo.AgvRepo
	bufferStatusRepo repo.BufferStatusRepo
	rollerStatusRepo repo.RollerStatusRepo
	roller           *roller.Service
	tcs              *tcs.Service
	rcs              *rcs.Service
	taskFSM          taskfsm.StateMachine
	repair           *repair.Service
	bountyPool       *sharebountypool.Service
	taskCommitRepo   repo.SubtaskCommitRepo
	taskCommandRepo  repo.TaskCommandRepo
}

func NewService(portRepo repo.PortRepo, rollerRepo repo.RollerRepo, bufferRepo repo.BufferRepo, lifterRepo repo.LifterRepo, lifterStatusRepo repo.LifterStatusRepo, mainTaskRepo repo.MainTaskRepo, tcsTaskRepo repo.TcsTaskRepo, workerRepo repo.WorkerRepo, rollerTaskRepo repo.RollerTaskRepo, repairAreaRepo repo.RepairAreaRepo, agvTaskRepo repo.AgvTaskRepo, timeLimitRepo repo.TimeLimitRepo, agvRepo repo.AgvRepo, bufferStatusRepo repo.BufferStatusRepo, rollerStatusRepo repo.RollerStatusRepo, roller *roller.Service, tcs *tcs.Service, rcs *rcs.Service, taskFSM taskfsm.StateMachine, repair *repair.Service, bountyPool *sharebountypool.Service, taskCommitRepo repo.SubtaskCommitRepo, taskCommandRepo repo.TaskCommandRepo) *Service {
	return &Service{
		portRepo:         portRepo,
		rollerRepo:       rollerRepo,
		bufferRepo:       bufferRepo,
		lifterRepo:       lifterRepo,
		lifterStatusRepo: lifterStatusRepo,
		mainTaskRepo:     mainTaskRepo,
		tcsTaskRepo:      tcsTaskRepo,
		workerRepo:       workerRepo,
		rollerTaskRepo:   rollerTaskRepo,
		repairAreaRepo:   repairAreaRepo,
		agvTaskRepo:      agvTaskRepo,
		timeLimitRepo:    timeLimitRepo,
		agvRepo:          agvRepo,
		bufferStatusRepo: bufferStatusRepo,
		rollerStatusRepo: rollerStatusRepo,
		roller:           roller,
		tcs:              tcs,
		rcs:              rcs,
		taskFSM:          taskFSM,
		repair:           repair,
		bountyPool:       bountyPool,
		taskCommitRepo:   taskCommitRepo,
		taskCommandRepo:  taskCommandRepo,
	}
}
