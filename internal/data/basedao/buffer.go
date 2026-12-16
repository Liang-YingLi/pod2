package basedao

import (
	"time"

	"gorm.io/gorm"

	"pod2/internal/model/basemodel"
)

type BufferDao struct {
	*gorm.DB
}

func NewBufferDao(database *gorm.DB) *BufferDao {
	return &BufferDao{database}
}

// GetAllBuffer 获取所有设备
func (bufferDao *BufferDao) GetAllBuffer() ([]basemodel.Buffer, error) {
	var buffers []basemodel.Buffer
	result := bufferDao.DB.Find(&buffers)
	if result.Error != nil {
		return buffers, result.Error
	}
	return buffers, nil
}

func (bufferDao *BufferDao) GetAllBufferID() ([]string, error) {
	var BufferID []string
	result := bufferDao.DB.Model(&basemodel.Buffer{}).Select("buffer_id").Where("deleted_time is NULL ").Find(&BufferID)
	if result.Error != nil {
		return BufferID, result.Error
	}
	return BufferID, nil
}

func (bufferDao *BufferDao) GetBufferByBufferID(bufferID string) (basemodel.Buffer, error) {
	var buffer basemodel.Buffer
	result := bufferDao.DB.Where("buffer_id = ?", bufferID).Find(&buffer)
	if result.Error != nil {
		return buffer, result.Error
	}
	return buffer, nil
}

func (bufferDao *BufferDao) UpdateBufferStatus(b basemodel.Buffer) error {
	b.UpdateTime = time.Now()
	update := bufferDao.DB.Model(&basemodel.Buffer{}).Where("buffer_id = ?", b.BufferID).Updates(&b)
	if update.Error != nil {
		return update.Error
	}
	return nil
}

func (bufferDao *BufferDao) GetBufferIPByBufferID(BufferID string) (string, error) {
	var BufferIP string
	result := bufferDao.DB.Model(&basemodel.Buffer{}).Select("buffer_ip").Where("buffer_id = ? AND deleted_time is NULL ", BufferID).Find(&BufferIP)
	if result.Error != nil {
		return BufferIP, result.Error
	}
	return BufferIP, nil
}
