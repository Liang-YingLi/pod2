package basedao

import (
	"time"

	"pod2/internal/model/basemodel"

	"gorm.io/gorm"
)

type LifterStatusDao struct {
	*gorm.DB
}

func NewLifterStatusDao(database *gorm.DB) *LifterStatusDao {
	return &LifterStatusDao{database}
}

func (lifterStatusDao *LifterStatusDao) CreateLifterStatus(lifterStatus basemodel.LifterStatus) error {
	lifterStatus.CreateTime = time.Now()
	lifterStatus.UpdateTime = time.Now()
	result := lifterStatusDao.DB.Create(&lifterStatus)
	// 检查是否有错误发生
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (lifterStatusDao *LifterStatusDao) ExistLifterStatusByDeviceID(DeviceID string) error {
	var lifterStatus basemodel.LifterStatus
	result := lifterStatusDao.DB.Where("device_id = ?", DeviceID).First(&lifterStatus)
	if result.Error != nil {
		return translateError(result.Error)
	}
	return nil
}

func (lifterStatusDao *LifterStatusDao) UpdateLifterStatusToDB(lifterStatus basemodel.LifterStatus) error {
	lifterStatus.UpdateTime = time.Now()
	result := lifterStatusDao.DB.Model(&lifterStatus).Where("device_id = ?", lifterStatus.DeviceID).Updates(lifterStatus)
	//.Select("*")
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (lifterStatusDao *LifterStatusDao) GetByLifterID(lifterID string) (basemodel.LifterStatus, error) {
	var lifterStatus basemodel.LifterStatus
	result := lifterStatusDao.DB.Where("device_id = ?", lifterID).First(&lifterStatus)
	if result.Error != nil {
		return lifterStatus, translateError(result.Error)
	}
	return lifterStatus, nil
}
