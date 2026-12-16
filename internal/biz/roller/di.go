package roller

import (
	"pod2/internal/biz/repo"
)

type Service struct {
	rollerRepo     repo.RollerRepo
	mainTaskRepo   repo.MainTaskRepo
	rollerTaskRepo repo.RollerTaskRepo
	workerRepo     repo.WorkerRepo
}

func NewService(rollerRepo repo.RollerRepo, mainTaskRepo repo.MainTaskRepo, rollerTaskRepo repo.RollerTaskRepo, workerRepo repo.WorkerRepo) *Service {
	return &Service{
		rollerRepo:     rollerRepo,
		mainTaskRepo:   mainTaskRepo,
		rollerTaskRepo: rollerTaskRepo,
		workerRepo:     workerRepo,
	}
}
