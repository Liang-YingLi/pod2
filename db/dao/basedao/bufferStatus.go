package basedao

import (
	"errors"
	"pod2/db"
	"pod2/db/model/basemodel"
	"pod2/log"
	"time"

	"gorm.io/gorm"
)

type BufferStatusDao struct {
	*gorm.DB
}

func NewBufferStatusDao() *BufferStatusDao {
	return &BufferStatusDao{db.NewDB()}
}

func (bufferStatusDao *BufferStatusDao) CreateBufferStatus(bufferStatus basemodel.BufferStatus) error {
	bufferStatus.CreateTime = time.Now()
	bufferStatus.UpdateTime = time.Now()
	result := bufferStatusDao.DB.Model(&bufferStatus).Create(&bufferStatus)
	// 检查是否有错误发生
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (bufferStatusDao *BufferStatusDao) ExistBufferStatusByDeviceID(DeviceID string) error {
	var bufferStatus basemodel.BufferStatus
	result := bufferStatusDao.DB.Model(new(basemodel.BufferStatus)).Where("device_id = ?", DeviceID).First(&bufferStatus)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		log.Logger.Errorf("The record does not exist.")
		return result.Error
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
	result := bufferStatusDao.DB.Model(&bufferStatus).Where("device_id = ?", DeviceID).First(&bufferStatus)
	if result.Error != nil {
		return bufferStatus, result.Error
	}
	return bufferStatus, nil
}
