package dto

import "pod2/db/model/basemodel"

type LifterDTO struct {
	LifterList []*basemodel.Lifter `json:"lifterList"`
}
