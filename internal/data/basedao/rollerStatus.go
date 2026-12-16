package basedao

import (
	"time"

	"pod2/internal/model/basemodel"
	"pod2/log"

	"gorm.io/gorm"
)

type RollerStatusDao struct {
	*gorm.DB
}

func NewRollerStatusDao(database *gorm.DB) *RollerStatusDao {
	return &RollerStatusDao{database}
}

func (rollerStatusDao *RollerStatusDao) GetByDeviceID(deviceID string) (basemodel.RollerStatus, error) {
	var rollerStatus basemodel.RollerStatus
	result := rollerStatusDao.DB.Where("device_id = ?", deviceID).Find(&rollerStatus)
	if result.Error != nil {
		return rollerStatus, result.Error
	}
	return rollerStatus, nil
}

func (rollerStatusDao *RollerStatusDao) CreateRollerStatus(rollerStatus basemodel.RollerStatus) error {
	rollerStatus.CreateTime = time.Now()
	rollerStatus.UpdateTime = time.Now()
	result := rollerStatusDao.DB.Create(&rollerStatus)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (rollerStatusDao *RollerStatusDao) UpdateRollerStatusToDB(rollerStatus basemodel.RollerStatus) error {
	rollerStatus.UpdateTime = time.Now()
	result := rollerStatusDao.DB.Model(&rollerStatus).Where("device_id = ?", rollerStatus.DeviceID).Updates(rollerStatus)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (rollerStatusDao *RollerStatusDao) ExistRollerStatusByDeviceID(DeviceID string) error {
	var rollerStatus basemodel.RollerStatus
	result := rollerStatusDao.DB.Where("device_id = ?", DeviceID).First(&rollerStatus)
	if result.Error != nil {
		return translateError(result.Error)
	}

	log.Logger.Infof("The number of rows affected：%v", result.RowsAffected)
	return nil
}
