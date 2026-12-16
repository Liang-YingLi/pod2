package v1

import (
	"pod2/internal/model/basemodel"
)

type Dao interface {
	GetRollerList() (*[]*basemodel.Roller, error)
	UpdateRollerList(roller *basemodel.Roller) error
	UpdateRollerIP(roller *basemodel.Roller) error
	UpdateRollerLocation(agv *basemodel.Agv) error

	GetBufferList() (*[]*basemodel.Buffer, error)
	UpdateBufferList(buffer *basemodel.Buffer) error
	IsIPAlreadyUsed(ip string) (bool, error)
	IsLocationAlreadyUsed(location string) (bool, error)

	GetLiferList() (*[]*basemodel.Lifter, error)
	UpdateLifterList(lifter *basemodel.Lifter) error
}
