package v1

import (
	"pod2/db/model/basemodel"
	"pod2/service/webui/device/dto"
)

type Service interface {
	GetRollerList() (*dto.RollerDTO, error)
	UpdateRollerList(roller *basemodel.Roller) error
	UpdateRollerIP(roller *basemodel.Roller) error
	UpdateRollerLocation(location *dto.LocationDTO) error

	GetBufferList() (*dto.BufferDTO, error)
	UpdateBufferList(buffer *basemodel.Buffer) error

	IsIPAlreadyUsed(ip string) (bool, error)
	IsLocationAlreadyUsed(location string) (bool, error)

	GetLiferList() (*dto.LifterDTO, error)
	UpdateLifterList(lifter *basemodel.Lifter) error
}
