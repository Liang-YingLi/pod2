package dto

import "pod2/db/model/basemodel"

type RollerDTO struct {
	RollerList []*basemodel.Roller `json:"rollerList"`
}
