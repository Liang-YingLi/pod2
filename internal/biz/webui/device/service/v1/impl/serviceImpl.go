package impl

import (
	"strconv"

	"pod2/global"
	"pod2/internal/biz/repo"
	"pod2/internal/biz/taskhandler"
	"pod2/internal/biz/webui/device/dto"
	v12 "pod2/internal/biz/webui/device/service/v1"
	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/log"
)

func (d *ServiceImpl) GetRollerList() (*dto.RollerDTO, error) {
	rollers, err := d.rollerRepo.GetAllRoller()
	if err != nil {
		return nil, err
	}

	rollerList := make([]*basemodel.Roller, 0, len(rollers))
	for i := range rollers {
		rollerList = append(rollerList, &rollers[i])
	}
	var rollerDTO = dto.RollerDTO{
		RollerList: rollerList,
	}

	return &rollerDTO, nil
}

func (d *ServiceImpl) UpdateRollerLocation(location *dto.LocationDTO) error {
	roller, _ := d.rollerRepo.GetRollerByRollerID(location.MachineName)
	agv, _ := d.agvRepo.GetAgvByAgvID(roller.BindAgvID)
	switch location.StressType {
	case "1":
		agv.StayPointA = location.Location
	case "2":
		agv.StayPointB = location.Location
	case "3":
		agv.StayPointC = location.Location
	}
	if err := d.agvRepo.UpdateAgvStatus(agv); err != nil {
		return err
	}

	return nil
}

func (d *ServiceImpl) UpdateRollerIP(roller *basemodel.Roller) error {
	if err := d.rollerRepo.UpdateRollerTODB(*roller); err != nil {
		return err
	}

	return nil
}

func (d *ServiceImpl) UpdateRollerList(roller *basemodel.Roller) error {
	if err := d.rollerRepo.UpdateRollerTODB(*roller); err != nil {
		return err
	}

	rollers, _ := d.rollerRepo.GetRollerByRollerID(roller.RollerID)
	if roller.EnableStatus == 1 {
		agv, _ := d.agvRepo.GetAgvByAgvID(rollers.BindAgvID)
		agv.CurrentPosition = "123456DD654321"
		if err := d.agvRepo.UpdateAgvStatus(agv); err != nil {
			log.Logger.Errorf(" reset the current position of the AGV error!")
		}
	}

	return nil
}

func (d *ServiceImpl) GetBufferList() (*dto.BufferDTO, error) {
	buffers, err := d.bufferRepo.GetAllBuffer()
	if err != nil {
		return nil, err
	}

	bufferList := make([]*basemodel.Buffer, 0, len(buffers))
	for i := range buffers {
		bufferList = append(bufferList, &buffers[i])
	}
	var bufferDTO = dto.BufferDTO{
		BufferList: bufferList,
	}

	return &bufferDTO, nil
}

func (d *ServiceImpl) UpdateBufferList(buffer *basemodel.Buffer) error {
	if err := d.bufferRepo.UpdateBufferStatus(*buffer); err != nil {
		return err
	}

	return nil
}

// IsIPAlreadyUsed 检查指定的 IP 是否已经被其他设备占用
func (d *ServiceImpl) IsIPAlreadyUsed(ip string) (bool, error) {
	isUsed, err := d.deviceRepo.IsIPAlreadyUsed(ip)
	if err != nil {
		// 如果查询出错，返回错误
		return false, err
	}

	// 返回 IP 是否被使用
	return isUsed, nil
}

// IsLocationAlreadyUsed 检查指定的 location 是否已经被其他设备占用
func (d *ServiceImpl) IsLocationAlreadyUsed(location string) (bool, error) {
	isUsed, err := d.deviceRepo.IsLocationAlreadyUsed(location)
	if err != nil {
		// 如果查询出错，返回错误
		return false, err
	}

	// 返回 IP 是否被使用
	return isUsed, nil
}

func (d *ServiceImpl) GetLiferList() (*dto.LifterDTO, error) {
	lifters, err := d.lifterRepo.GetAllLifter()
	if err != nil {
		return nil, err
	}

	lifterList := make([]*basemodel.Lifter, 0, len(lifters))
	for i := range lifters {
		lifterList = append(lifterList, &lifters[i])
	}
	var lifterDTO = dto.LifterDTO{
		LifterList: lifterList,
	}

	return &lifterDTO, nil
}

func (d *ServiceImpl) UpdateLifterList(lifter *basemodel.Lifter) error {
	if err := d.lifterRepo.UpdateLifterStatusByLifterID(*lifter); err != nil {
		return err
	}

	return nil
}

func (d *ServiceImpl) GetAgvByID(agvID string) (basemodel.Agv, error) {
	return d.agvRepo.GetAgvByAgvID(agvID)
}

func (d *ServiceImpl) GetPortByID(portID string) (basemodel.Port, error) {
	return d.portRepo.GetPortByPortID(portID)
}

func (d *ServiceImpl) UpdateBufferEnableStatus(buffer *basemodel.Buffer) error {
	if err := d.bufferRepo.UpdateBufferStatus(*buffer); err != nil {
		return err
	}
	if buffer.EnableStatus != -1 {
		return nil
	}

	buffera, err := d.bufferRepo.GetBufferByBufferID(buffer.BufferID)
	if err != nil {
		log.Logger.Errorf("GetBufferByBufferID err: %v", err)
		return nil
	}
	for _, portID := range buffera.PortList {
		mainTasks, _ := d.mainTaskRepo.GetMainTasksByPortID(portID)
		for _, mainTask := range mainTasks {
			if mainTask.Status != global.Raw {
				continue
			}
			err := d.mainTaskRepo.Delete(mainTask)
			if !d.taskHandler.ReleaseLock(mainTask) {
				continue
			}
			if err != nil {
				log.Logger.Errorf("Error deleting main task: %v\n", err)
			}
		}
	}
	return nil
}

func (d *ServiceImpl) UpdateLifterEnableStatus(lifter *basemodel.Lifter) error {
	if err := d.lifterRepo.UpdateLifterStatusByLifterID(*lifter); err != nil {
		return err
	}
	if lifter.EnableStatus != -1 {
		return nil
	}

	lifterData, err := d.lifterRepo.GetLifterByLifterID(lifter.LifterID)
	if err != nil {
		log.Logger.Errorf("GetlifterBylifterID err: %v", err)
		return nil
	}
	for _, portID := range lifterData.PortList {
		mainTasks, _ := d.mainTaskRepo.GetMainTasksByPortID(portID)
		for _, mainTask := range mainTasks {
			if mainTask.Status != global.Raw {
				continue
			}
			err := d.mainTaskRepo.Delete(mainTask)
			if !d.taskHandler.ReleaseLock(mainTask) {
				continue
			}
			if err != nil {
				log.Logger.Errorf("Error deleting main task: %v\n", err)
			}
		}
	}
	return nil
}

func (d *ServiceImpl) UpdateBufferLocation(machineName, addressType, location string) error {
	buffer, err := d.bufferRepo.GetBufferByBufferID(machineName)
	if err != nil {
		return apperr.Internal(err)
	}

	switch addressType {
	case "fa":
		for _, portID := range buffer.LoadPortList {
			if err := d.portRepo.UpdateFALocationTODB(portID, location); err != nil {
				log.Logger.Errorf("Failed to update the port location.: %v", err)
			}
		}
		for _, portID := range buffer.UnloadPortList {
			if err := d.portRepo.UpdateFALocationTODB(portID, location); err != nil {
				log.Logger.Errorf("Failed to update the port location.: %v", err)
			}
		}
	case "load":
		for _, portID := range buffer.LoadPortList {
			if err := d.portRepo.UpdatePortLocationTODB(portID, location); err != nil {
				log.Logger.Errorf("Failed to update the port location.: %v", err)
			}
		}
	case "unload":
		for _, portID := range buffer.UnloadPortList {
			if err := d.portRepo.UpdatePortLocationTODB(portID, location); err != nil {
				log.Logger.Errorf("Failed to update the port location.: %v", err)
			}
		}
	default:
		return apperr.New(apperr.InvalidParams, "addressType wrong")
	}
	return nil
}

func (d *ServiceImpl) UpdateLifterLocation(machineName, location string) error {
	var lifterID string
	if len(machineName) >= 2 {
		lifterID = machineName[len(machineName)-2:]
	}

	lifter, err := d.lifterRepo.GetLifterByLifterID(lifterID)
	if err != nil {
		return apperr.Internal(err)
	}
	if len(lifter.LoadPortList) != 0 {
		for _, portID := range lifter.LoadPortList {
			if err := d.portRepo.UpdatePortLocationTODB(portID, location); err != nil {
				log.Logger.Errorf("Failed to update the port location.: %v", err)
			}
		}
	} else if len(lifter.UnloadPortList) != 0 {
		for _, portID := range lifter.UnloadPortList {
			if err := d.portRepo.UpdatePortLocationTODB(portID, location); err != nil {
				log.Logger.Errorf("Failed to update the port location.: %v", err)
			}
		}
	}

	if err := d.UpdateLifterList(&lifter); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func (d *ServiceImpl) GetRepairAreas() ([]basemodel.RepairArea, error) {
	return d.repairAreaRepo.GetAllRepairAreas()
}

func (d *ServiceImpl) UpdateRepairLocation(faType, location string) error {
	var id uint
	switch faType {
	case "FALocation1":
		id = 1
	case "FALocation2":
		id = 2
	default:
		return apperr.New(apperr.InvalidParams, "LimitType Error")
	}

	if err := d.repairAreaRepo.UpdateRepairLocationByID(id, location); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func (d *ServiceImpl) UpdateRollerLimit(bufferVulcan, bufferUmbriel, lifterVulcan, lifterUmbriel string) error {
	if bufferVulcan != "" {
		value, err := strconv.Atoi(bufferVulcan)
		if err != nil {
			return apperr.New(apperr.InvalidParams, "BufferVulcan must be a number")
		}
		if err := d.rollerRepo.UpdateBufferVulcanTaskLimitNum(value); err != nil {
			return apperr.Internal(err)
		}
	}
	if bufferUmbriel != "" {
		value, err := strconv.Atoi(bufferUmbriel)
		if err != nil {
			return apperr.New(apperr.InvalidParams, "BufferUmbriel must be a number")
		}
		if err := d.rollerRepo.UpdateBufferUmbrielTaskLimitNum(value); err != nil {
			return apperr.Internal(err)
		}
	}
	if lifterVulcan != "" {
		value, err := strconv.Atoi(lifterVulcan)
		if err != nil {
			return apperr.New(apperr.InvalidParams, "LifterVulcan must be a number")
		}
		if err := d.rollerRepo.UpdateLifterVulcanTaskLimitNum(value); err != nil {
			return apperr.Internal(err)
		}
	}
	if lifterUmbriel != "" {
		value, err := strconv.Atoi(lifterUmbriel)
		if err != nil {
			return apperr.New(apperr.InvalidParams, "LifterUmbriel must be a number")
		}
		if err := d.rollerRepo.UpdateLifterUmbrielTaskLimitNum(value); err != nil {
			return apperr.Internal(err)
		}
	}
	return nil
}

func (d *ServiceImpl) UpdateRollerProductType(rollerID, materialType string) error {
	var value int8
	if materialType == "Vulcan" {
		value = 1
	} else if materialType == "Umbriel" {
		value = 2
	}
	if err := d.rollerRepo.UpdateMaterialTypeByID(rollerID, value); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

type ServiceImpl struct {
	deviceRepo     repo.DeviceRepo
	agvRepo        repo.AgvRepo
	rollerRepo     repo.RollerRepo
	bufferRepo     repo.BufferRepo
	lifterRepo     repo.LifterRepo
	portRepo       repo.PortRepo
	repairAreaRepo repo.RepairAreaRepo
	mainTaskRepo   repo.MainTaskRepo
	taskHandler    *taskhandler.Service
}

func NewDeviceServiceImpl(
	deviceRepo repo.DeviceRepo,
	agvRepo repo.AgvRepo,
	rollerRepo repo.RollerRepo,
	bufferRepo repo.BufferRepo,
	lifterRepo repo.LifterRepo,
	portRepo repo.PortRepo,
	repairAreaRepo repo.RepairAreaRepo,
	mainTaskRepo repo.MainTaskRepo,
	taskHandler *taskhandler.Service,
) *ServiceImpl {
	return &ServiceImpl{
		deviceRepo:     deviceRepo,
		agvRepo:        agvRepo,
		rollerRepo:     rollerRepo,
		bufferRepo:     bufferRepo,
		lifterRepo:     lifterRepo,
		portRepo:       portRepo,
		repairAreaRepo: repairAreaRepo,
		mainTaskRepo:   mainTaskRepo,
		taskHandler:    taskHandler,
	}
}

var _ v12.Service = &ServiceImpl{}
