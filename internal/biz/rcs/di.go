package rcs

import (
	"pod2/internal/biz/repo"
)

type Service struct {
	agvRepo                 repo.AgvRepo
	agvIdleScheduleTaskRepo repo.AgvIdleScheduleTaskRepo
	mainTaskRepo            repo.MainTaskRepo
	agvTaskRepo             repo.AgvTaskRepo
}

func NewService(agvRepo repo.AgvRepo, agvIdleScheduleTaskRepo repo.AgvIdleScheduleTaskRepo, mainTaskRepo repo.MainTaskRepo, agvTaskRepo repo.AgvTaskRepo) *Service {
	return &Service{
		agvRepo:                 agvRepo,
		agvIdleScheduleTaskRepo: agvIdleScheduleTaskRepo,
		mainTaskRepo:            mainTaskRepo,
		agvTaskRepo:             agvTaskRepo,
	}
}
