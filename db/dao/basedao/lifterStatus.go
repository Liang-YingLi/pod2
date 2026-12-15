package basedao

import (
	"errors"
	"pod2/db"
	"pod2/db/model/basemodel"
	"pod2/log"
	"time"

	"gorm.io/gorm"
)

type LifterStatusDao struct {
	*gorm.DB
}

func NewLifterStatusDao() *LifterStatusDao {
	return &LifterStatusDao{db.NewDB()}
}

func (lifterStatusDao *LifterStatusDao) CreateLifterStatus(lifterStatus basemodel.LifterStatus) error {
	lifterStatus.CreateTime = time.Now()
	lifterStatus.UpdateTime = time.Now()
	result := lifterStatusDao.DB.Model(&lifterStatus).Create(&lifterStatus)
	// 检查是否有错误发生
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (lifterStatusDao *LifterStatusDao) ExistLifterStatusByDeviceID(DeviceID string) error {
	var lifterStatus basemodel.LifterStatus
	result := lifterStatusDao.DB.Model(new(basemodel.LifterStatus)).Where("device_id = ?", DeviceID).First(&lifterStatus)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		log.Logger.Errorf("The record does not exist.")
		return result.Error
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
	result := lifterStatusDao.DB.Model(&lifterStatus).Where("device_id = ?", lifterID).First(&lifterStatus)
	if result.Error != nil {
		return lifterStatus, result.Error
	}
	return lifterStatus, nil
}
