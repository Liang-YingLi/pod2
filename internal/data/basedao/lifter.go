package basedao

import (
	"gorm.io/gorm"

	"pod2/internal/model/basemodel"
)

type LifterDao struct {
	*gorm.DB
}

func NewLifterDao(database *gorm.DB) *LifterDao {
	return &LifterDao{database}
}

// GetAllLifter 获取所有设备
func (lifterDao *LifterDao) GetAllLifter() ([]basemodel.Lifter, error) {
	var lifters []basemodel.Lifter
	if err := lifterDao.DB.Find(&lifters).Error; err != nil {
		return lifters, err
	}

	return lifters, nil
}

func (lifterDao *LifterDao) GetAllLifterID() ([]string, error) {
	var LifterID []string
	if err := lifterDao.DB.Model(&basemodel.Lifter{}).Select("lifter_id").Where("deleted_time is NULL ").Find(&LifterID).Error; err != nil {
		return LifterID, err
	}

	return LifterID, nil
}

func (lifterDao *LifterDao) GetLifterByLifterID(lifterID string) (basemodel.Lifter, error) {
	var lifter basemodel.Lifter
	if err := lifterDao.DB.Where("lifter_id = ?", lifterID).Find(&lifter).Error; err != nil {
		return lifter, err
	}

	return lifter, nil
}

func (lifterDao *LifterDao) UpdateLifterStatusByLifterID(lifter basemodel.Lifter) error {
	if err := lifterDao.DB.Model(&basemodel.Lifter{}).Where("lifter_id = ?", lifter.LifterID).Updates(&lifter).Error; err != nil {
		return err
	}

	return nil
}

func (lifterDao *LifterDao) GetLifterIPByLifterID(LifterID string) (string, error) {
	var LifterIP string
	if err := lifterDao.DB.Model(&basemodel.Lifter{}).Select("lifter_ip").Where("lifter_id = ? AND deleted_time is NULL ", LifterID).Find(&LifterIP).Error; err != nil {
		return LifterIP, err
	}

	return LifterIP, nil
}
