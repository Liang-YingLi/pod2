package sharebountypool

import (
	"pod2/internal/biz/repo"
	"pod2/internal/biz/taskfsm"
)

type Service struct {
	agvRepo      repo.AgvRepo
	rollerRepo   repo.RollerRepo
	portRepo     repo.PortRepo
	mainTaskRepo repo.MainTaskRepo
	workerRepo   repo.WorkerRepo
	taskFSM      taskfsm.StateMachine
	bountyRepo   repo.BountyMissionRepo
}

func NewService(agvRepo repo.AgvRepo, rollerRepo repo.RollerRepo, portRepo repo.PortRepo, mainTaskRepo repo.MainTaskRepo, workerRepo repo.WorkerRepo, taskFSM taskfsm.StateMachine, bountyRepo repo.BountyMissionRepo) *Service {
	return &Service{
		agvRepo:      agvRepo,
		rollerRepo:   rollerRepo,
		portRepo:     portRepo,
		mainTaskRepo: mainTaskRepo,
		workerRepo:   workerRepo,
		taskFSM:      taskFSM,
		bountyRepo:   bountyRepo,
	}
}
