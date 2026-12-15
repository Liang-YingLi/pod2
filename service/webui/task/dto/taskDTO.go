package dto

import (
	"pod2/db/model/taskmodel"
)

type MainTaskDTO struct {
	MainTaskList []*taskmodel.MainTask `json:"rollerList"`
}
