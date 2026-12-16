package dto

import "pod2/internal/model/basemodel"

type RollerDTO struct {
	RollerList []*basemodel.Roller `json:"rollerList"`
}
