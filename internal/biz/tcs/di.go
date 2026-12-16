package tcs

import (
	"pod2/internal/biz/repo"
)

type Service struct {
	lifterRepo   repo.LifterRepo
	bufferRepo   repo.BufferRepo
	mainTaskRepo repo.MainTaskRepo
	tcsTaskRepo  repo.TcsTaskRepo
}

func NewService(lifterRepo repo.LifterRepo, bufferRepo repo.BufferRepo, mainTaskRepo repo.MainTaskRepo, tcsTaskRepo repo.TcsTaskRepo) *Service {
	return &Service{
		lifterRepo:   lifterRepo,
		bufferRepo:   bufferRepo,
		mainTaskRepo: mainTaskRepo,
		tcsTaskRepo:  tcsTaskRepo,
	}
}
