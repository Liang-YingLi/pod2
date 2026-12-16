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
	if err := bufferDao.DB.Find(&buffers).Error; err != nil {
		return buffers, err
	}

	return buffers, nil
}

func (bufferDao *BufferDao) GetAllBufferID() ([]string, error) {
	var BufferID []string
	if err := bufferDao.DB.Model(&basemodel.Buffer{}).Select("buffer_id").Where("deleted_time is NULL ").Find(&BufferID).Error; err != nil {
		return BufferID, err
	}

	return BufferID, nil
}

func (bufferDao *BufferDao) GetBufferByBufferID(bufferID string) (basemodel.Buffer, error) {
	var buffer basemodel.Buffer
	if err := bufferDao.DB.Where("buffer_id = ?", bufferID).Find(&buffer).Error; err != nil {
		return buffer, err
	}

	return buffer, nil
}

func (bufferDao *BufferDao) UpdateBufferStatus(b basemodel.Buffer) error {
	b.UpdateTime = time.Now()
	if err := bufferDao.DB.Model(&basemodel.Buffer{}).Where("buffer_id = ?", b.BufferID).Updates(&b).Error; err != nil {
		return err
	}

	return nil
}

func (bufferDao *BufferDao) GetBufferIPByBufferID(BufferID string) (string, error) {
	var BufferIP string
	if err := bufferDao.DB.Model(&basemodel.Buffer{}).Select("buffer_ip").Where("buffer_id = ? AND deleted_time is NULL ", BufferID).Find(&BufferIP).Error; err != nil {
		return BufferIP, err
	}

	return BufferIP, nil
}
