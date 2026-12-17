package basedao

import (
	"errors"
	"time"

	"pod2/internal/biz/repo"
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
	if err := lifterStatusDao.DB.Create(&lifterStatus).Error; err != nil {
		return err
	}

	return nil
}

func (lifterStatusDao *LifterStatusDao) ExistLifterStatusByDeviceID(DeviceID string) error {
	var lifterStatus basemodel.LifterStatus
	if err := lifterStatusDao.DB.Where("device_id = ?", DeviceID).First(&lifterStatus).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repo.ErrNotFound
		}
		return err
	}

	return nil
}

func (lifterStatusDao *LifterStatusDao) UpdateLifterStatusToDB(lifterStatus basemodel.LifterStatus) error {
	lifterStatus.UpdateTime = time.Now()
	if err := lifterStatusDao.DB.Model(&lifterStatus).Where("device_id = ?", lifterStatus.DeviceID).Updates(lifterStatus).Error; err != nil {
		return err
	}

	return nil
}

func (lifterStatusDao *LifterStatusDao) GetByLifterID(lifterID string) (basemodel.LifterStatus, error) {
	var lifterStatus basemodel.LifterStatus
	if err := lifterStatusDao.DB.Where("device_id = ?", lifterID).First(&lifterStatus).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return lifterStatus, repo.ErrNotFound
		}
		return lifterStatus, err
	}

	return lifterStatus, nil
}

func (lifterStatusDao *LifterStatusDao) GetAllLifterStatus() ([]basemodel.LifterStatus, error) {
	var rows []basemodel.LifterStatus
	if err := lifterStatusDao.DB.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
