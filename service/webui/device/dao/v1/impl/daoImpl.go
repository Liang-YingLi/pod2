package impl

import (
	"gorm.io/gorm"
	"pod2/db/model/basemodel"
	"pod2/service/webui/device/dao/v1"
)

type DaoImpl struct {
	db *gorm.DB
}

func NewDaoImpl(db *gorm.DB) v1.Dao {
	return &DaoImpl{db: db}
}

func (d *DaoImpl) GetRollerList() (*[]*basemodel.Roller, error) {
	var rollerList []*basemodel.Roller

	db := d.db.Model(&basemodel.Roller{}).Find(&rollerList)
	if db.Error != nil {
		return nil, db.Error
	}

	return &rollerList, nil
}

func (d *DaoImpl) UpdateRollerList(roller *basemodel.Roller) error {
	db := d.db.Model(roller).Where("roller_id = ?", roller.RollerID).Updates(roller)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (d *DaoImpl) UpdateRollerIP(roller *basemodel.Roller) error {
	db := d.db.Model(roller).Where("roller_id = ?", roller.RollerID).Updates(roller)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (d *DaoImpl) UpdateRollerLocation(agv *basemodel.Agv) error {
	db := d.db.Model(agv).Where("agv_id = ?", agv.AgvID).Updates(agv)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

// IsIPAlreadyUsed 检查指定的 IP 是否已经被其他设备占用
func (d *DaoImpl) IsIPAlreadyUsed(ip string) (bool, error) {
	var count int64
	var rollerCount int64
	var bufferCount int64
	var lifterCount int64
	// 执行查询，检查指定 IP 是否已被占用
	bufferDb := d.db.Model(&basemodel.Buffer{}).Where("buffer_ip = ?", ip).Count(&bufferCount)
	if bufferDb.Error != nil {
		return false, bufferDb.Error // 如果查询出错，返回错误
	}
	rollerDb := d.db.Model(&basemodel.Roller{}).Where("roller_ip = ?", ip).Count(&rollerCount)
	if rollerDb.Error != nil {
		return false, rollerDb.Error // 如果查询出错，返回错误
	}
	lifterDb := d.db.Model(&basemodel.Lifter{}).Where("lifter_ip = ?", ip).Count(&lifterCount)
	if lifterDb.Error != nil {
		return false, lifterDb.Error // 如果查询出错，返回错误
	}
	count = bufferCount + rollerCount + lifterCount
	// 如果 count 大于 0，说明该 IP 已经被占用
	return count > 0, nil
}

// IsLocationAlreadyUsed 查找Port表中portLocation或repairLocation是否和传入的location相等
func (d *DaoImpl) IsLocationAlreadyUsed(location string) (bool, error) {
	var count int64
	// 查询Port表，判断portLocation或repairLocation是否和传入的location匹配
	portDb := d.db.Model(&basemodel.Port{}).Where("port_location = ? OR repair_location = ?", location, location).Count(&count)
	if portDb.Error != nil {
		return false, portDb.Error // 如果查询出错，返回错误
	}
	// 如果count大于0，表示存在匹配的记录
	if count > 0 {
		return true, nil
	}
	// 没有找到匹配的记录
	return false, nil
}

func (d *DaoImpl) GetBufferList() (*[]*basemodel.Buffer, error) {
	var bufferList []*basemodel.Buffer

	db := d.db.Model(&basemodel.Buffer{}).Find(&bufferList)
	if db.Error != nil {
		return nil, db.Error
	}

	return &bufferList, nil
}

func (d *DaoImpl) UpdateBufferList(buffer *basemodel.Buffer) error {
	db := d.db.Model(buffer).Where("buffer_id = ?", buffer.BufferID).Updates(buffer)
	if db.Error != nil {
		return db.Error
	}

	return nil
}

func (d *DaoImpl) GetLiferList() (*[]*basemodel.Lifter, error) {
	var lifterList []*basemodel.Lifter

	db := d.db.Model(&basemodel.Lifter{}).Find(&lifterList)
	if db.Error != nil {
		return nil, db.Error
	}

	return &lifterList, nil
}

func (d *DaoImpl) UpdateLifterList(lifter *basemodel.Lifter) error {
	db := d.db.Model(lifter).Where("lifter_id = ?", lifter.LifterID).Updates(lifter)
	if db.Error != nil {
		return db.Error
	}

	return nil
}
