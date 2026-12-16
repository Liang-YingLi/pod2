package plc

import (
	"pod2/internal/biz/repo"
)

type Handler struct {
	mainTaskRepo repo.MainTaskRepo
}

func NewHandler(mainTaskRepo repo.MainTaskRepo) *Handler {
	return &Handler{
		mainTaskRepo: mainTaskRepo,
	}
}
