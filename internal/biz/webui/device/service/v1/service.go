package v1

import (
	"pod2/internal/biz/webui/device/dto"
	"pod2/internal/model/basemodel"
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

	GetAgvByID(agvID string) (basemodel.Agv, error)
	GetPortByID(portID string) (basemodel.Port, error)
	UpdateBufferEnableStatus(buffer *basemodel.Buffer) error
	UpdateLifterEnableStatus(lifter *basemodel.Lifter) error
	UpdateBufferLocation(machineName, addressType, location string) error
	UpdateLifterLocation(machineName, location string) error
	GetRepairAreas() ([]basemodel.RepairArea, error)
	UpdateRepairLocation(faType, location string) error
	UpdateRollerLimit(bufferVulcan, bufferUmbriel, lifterVulcan, lifterUmbriel string) error
	UpdateRollerProductType(rollerID, materialType string) error
}
