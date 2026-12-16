package basedao

import (
	"time"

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
	result := bufferStatusDao.DB.Create(&bufferStatus)
	// 检查是否有错误发生
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (bufferStatusDao *BufferStatusDao) ExistBufferStatusByDeviceID(DeviceID string) error {
	var bufferStatus basemodel.BufferStatus
	result := bufferStatusDao.DB.Where("device_id = ?", DeviceID).First(&bufferStatus)
	if result.Error != nil {
		return translateError(result.Error)
	}

	log.Logger.Infof("ExistBufferStatusByDeviceID for the number of rows affected：%v", result.RowsAffected)
	return nil
}

func (bufferStatusDao *BufferStatusDao) UpdateBufferStatusToDB(bufferStatus basemodel.BufferStatus) error {
	bufferStatus.UpdateTime = time.Now()
	result := bufferStatusDao.DB.Model(&bufferStatus).Where("device_id = ?", bufferStatus.DeviceID).Updates(bufferStatus)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (bufferStatusDao *BufferStatusDao) GetByDeviceID(DeviceID string) (basemodel.BufferStatus, error) {
	var bufferStatus basemodel.BufferStatus
	result := bufferStatusDao.DB.Where("device_id = ?", DeviceID).First(&bufferStatus)
	if result.Error != nil {
		return bufferStatus, translateError(result.Error)
	}
	return bufferStatus, nil
}
