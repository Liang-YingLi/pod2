package basedao

import (
	"errors"
	"time"

	"pod2/internal/biz/repo"
	"pod2/internal/model/basemodel"
	"pod2/log"

	"gorm.io/gorm"
)

type BufferStatusDao struct {
	*gorm.DB
}

func NewBufferStatusDao(database *gorm.DB) *BufferStatusDao {
	return &BufferStatusDao{database}
}

func (bufferStatusDao *BufferStatusDao) CreateBufferStatus(bufferStatus basemodel.BufferStatus) error {
	bufferStatus.CreateTime = time.Now()
	bufferStatus.UpdateTime = time.Now()
	if err := bufferStatusDao.DB.Create(&bufferStatus).Error; err != nil {
		return err
	}

	return nil
}

func (bufferStatusDao *BufferStatusDao) ExistBufferStatusByDeviceID(DeviceID string) error {
	var bufferStatus basemodel.BufferStatus
	result := bufferStatusDao.DB.Where("device_id = ?", DeviceID).First(&bufferStatus)
	if err := result.Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repo.ErrNotFound
		}
		return err
	}

	log.Logger.Infof("ExistBufferStatusByDeviceID for the number of rows affected：%v", result.RowsAffected)
	return nil
}

func (bufferStatusDao *BufferStatusDao) UpdateBufferStatusToDB(bufferStatus basemodel.BufferStatus) error {
	bufferStatus.UpdateTime = time.Now()
	if err := bufferStatusDao.DB.Model(&bufferStatus).Where("device_id = ?", bufferStatus.DeviceID).Updates(bufferStatus).Error; err != nil {
		return err
	}

	return nil
}

func (bufferStatusDao *BufferStatusDao) GetByDeviceID(DeviceID string) (basemodel.BufferStatus, error) {
	var bufferStatus basemodel.BufferStatus
	if err := bufferStatusDao.DB.Where("device_id = ?", DeviceID).First(&bufferStatus).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return bufferStatus, repo.ErrNotFound
		}
		return bufferStatus, err
	}

	return bufferStatus, nil
}

func (bufferStatusDao *BufferStatusDao) GetAllBufferStatus() ([]basemodel.BufferStatus, error) {
	var rows []basemodel.BufferStatus
	if err := bufferStatusDao.DB.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
