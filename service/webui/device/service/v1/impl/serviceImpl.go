package impl

import (
	"pod2/db/dao/basedao"
	"pod2/db/model/basemodel"
	v1 "pod2/service/webui/device/dao/v1"
	"pod2/service/webui/device/dto"
	v12 "pod2/service/webui/device/service/v1"
)

func (d *ServiceImpl) GetRollerList() (*dto.RollerDTO, error) {
	rollerList, err := d.dao.GetRollerList()
	if err != nil {
		return nil, err
	}

	var rollerDTO = dto.RollerDTO{
		RollerList: *rollerList,
	}

	return &rollerDTO, nil
}
func (d *ServiceImpl) UpdateRollerLocation(location *dto.LocationDTO) error {
	roller, _ := basedao.NewRollerDao().GetRollerByRollerID(location.MachineName)
	agv, _ := basedao.NewAgvDao().GetAgvByAgvID(roller.BindAgvID)
	switch location.StressType {
	case "1":
		agv.StayPointA = location.Location
	case "2":
		agv.StayPointB = location.Location
	case "3":
		agv.StayPointC = location.Location
	}
	if err := d.dao.UpdateRollerLocation(&agv); err != nil {
		return err
	}

	return nil
}

func (d *ServiceImpl) UpdateRollerIP(roller *basemodel.Roller) error {
	if err := d.dao.UpdateRollerList(roller); err != nil {
		return err
	}

	return nil
}

func (d *ServiceImpl) UpdateRollerList(roller *basemodel.Roller) error {
	if err := d.dao.UpdateRollerList(roller); err != nil {
		return err
	}

	return nil
}

func (d *ServiceImpl) GetBufferList() (*dto.BufferDTO, error) {
	bufferList, err := d.dao.GetBufferList()
	if err != nil {
		return nil, err
	}

	var bufferDTO = dto.BufferDTO{
		BufferList: *bufferList,
	}

	return &bufferDTO, nil
}

func (d *ServiceImpl) UpdateBufferList(buffer *basemodel.Buffer) error {
	if err := d.dao.UpdateBufferList(buffer); err != nil {
		return err
	}

	return nil
}

// IsIPAlreadyUsed 检查指定的 IP 是否已经被其他设备占用
func (d *ServiceImpl) IsIPAlreadyUsed(ip string) (bool, error) {
	// 调用 dao 层的相关方法检查 IP 是否已被使用
	isUsed, err := d.dao.IsIPAlreadyUsed(ip)
	if err != nil {
		// 如果查询出错，返回错误
		return false, err
	}

	// 返回 IP 是否被使用
	return isUsed, nil
}

// IsLocationAlreadyUsed 检查指定的 location 是否已经被其他设备占用
func (d *ServiceImpl) IsLocationAlreadyUsed(location string) (bool, error) {
	// 调用 dao 层的相关方法检查 IP 是否已被使用
	isUsed, err := d.dao.IsLocationAlreadyUsed(location)
	if err != nil {
		// 如果查询出错，返回错误
		return false, err
	}

	// 返回 IP 是否被使用
	return isUsed, nil
}

func (d *ServiceImpl) GetLiferList() (*dto.LifterDTO, error) {
	lifterList, err := d.dao.GetLiferList()
	if err != nil {
		return nil, err
	}

	var lifterDTO = dto.LifterDTO{
		LifterList: *lifterList,
	}

	return &lifterDTO, nil
}

func (d *ServiceImpl) UpdateLifterList(lifter *basemodel.Lifter) error {
	if err := d.dao.UpdateLifterList(lifter); err != nil {
		return err
	}

	return nil
}

// /////////////////////////////////
type ServiceImpl struct {
	dao v1.Dao
}

func NewDeviceServiceImpl(dao v1.Dao) *ServiceImpl {
	return &ServiceImpl{dao}
}

var _ v12.Service = &ServiceImpl{}
