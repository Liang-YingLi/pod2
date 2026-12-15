package basedao

import (
	"gorm.io/gorm"
	"pod2/db"
	"pod2/db/model/basemodel"
)

type LifterDao struct {
	*gorm.DB
}

func NewLifterDao() *LifterDao {
	return &LifterDao{db.NewDB()}
}

// GetAllLifter 获取所有设备
func (lifterDao *LifterDao) GetAllLifter() ([]basemodel.Lifter, error) {
	var lifters []basemodel.Lifter
	result := lifterDao.DB.Model(new(basemodel.Lifter)).Find(&lifters)
	if result.Error != nil {
		return lifters, result.Error
	}
	return lifters, nil
}

func (lifterDao *LifterDao) GetAllLifterID() ([]string, error) {
	var LifterID []string
	result := lifterDao.DB.Model(new(basemodel.Lifter)).Select("lifter_id").Where("deleted_time is NULL ").Find(&LifterID)
	if result.Error != nil {
		return LifterID, result.Error
	}
	return LifterID, nil
}

func (lifterDao *LifterDao) GetLifterByLifterID(lifterID string) (basemodel.Lifter, error) {
	var lifter basemodel.Lifter
	result := lifterDao.DB.Model(new(basemodel.Lifter)).Where("lifter_id = ?", lifterID).Find(&lifter)
	if result.Error != nil {
		return lifter, result.Error
	}
	return lifter, nil
}

func (lifterDao *LifterDao) UpdateLifterStatusByLifterID(lifter basemodel.Lifter) error {
	update := lifterDao.DB.Model(new(basemodel.Lifter)).Where("lifter_id = ?", lifter.LifterID).Updates(&lifter)
	if update.Error != nil {
		return update.Error
	}
	return nil
}

func (lifterDao *LifterDao) GetLifterIPByLifterID(LifterID string) (string, error) {
	var LifterIP string
	result := lifterDao.DB.Model(new(basemodel.Lifter)).Select("lifter_ip").Where("lifter_id = ? AND deleted_time is NULL ", LifterID).Find(&LifterIP)
	if result.Error != nil {
		return LifterIP, result.Error
	}
	return LifterIP, nil
}
