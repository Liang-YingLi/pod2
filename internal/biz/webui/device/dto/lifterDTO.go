package dto

import "pod2/internal/model/basemodel"

type LifterDTO struct {
	LifterList []*basemodel.Lifter `json:"lifterList"`
}
