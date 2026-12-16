package cronjob

import (
	"pod2/internal/biz/rcs"
	"pod2/internal/biz/repo"
	"pod2/internal/biz/sharebountypool"
	"pod2/internal/biz/taskhandler"
)

type Service struct {
	rollerRepo              repo.RollerRepo
	agvRepo                 repo.AgvRepo
	workerRepo              repo.WorkerRepo
	agvIdleScheduleTaskRepo repo.AgvIdleScheduleTaskRepo
	deviceRepo              repo.DeviceRepo
	taskHandler             *taskhandler.Service
	rcs                     *rcs.Service
	bountyPool              *sharebountypool.Service
	taskMigrationRepo       repo.TaskMigrationRepo
}

func NewService(rollerRepo repo.RollerRepo, agvRepo repo.AgvRepo, workerRepo repo.WorkerRepo, agvIdleScheduleTaskRepo repo.AgvIdleScheduleTaskRepo, deviceRepo repo.DeviceRepo, taskHandler *taskhandler.Service, rcs *rcs.Service, bountyPool *sharebountypool.Service, taskMigrationRepo repo.TaskMigrationRepo) *Service {
	return &Service{
		rollerRepo:              rollerRepo,
		agvRepo:                 agvRepo,
		workerRepo:              workerRepo,
		agvIdleScheduleTaskRepo: agvIdleScheduleTaskRepo,
		deviceRepo:              deviceRepo,
		taskHandler:             taskHandler,
		rcs:                     rcs,
		bountyPool:              bountyPool,
		taskMigrationRepo:       taskMigrationRepo,
	}
}
