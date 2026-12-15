package basedao

import (
	"errors"
	"pod2/db"
	"pod2/db/model/basemodel"
	"pod2/log"
	"time"

	"gorm.io/gorm"
)

type RollerStatusDao struct {
	*gorm.DB
}

func NewRollerStatusDao() *RollerStatusDao {
	return &RollerStatusDao{db.NewDB()}
}

func (rollerStatusDao *RollerStatusDao) GetByDeviceID(deviceID string) (basemodel.RollerStatus, error) {
	var rollerStatus basemodel.RollerStatus
	result := rollerStatusDao.DB.Model(&rollerStatus).Where("device_id = ?", deviceID).Find(&rollerStatus)
	if result.Error != nil {
		return rollerStatus, result.Error
	}
	return rollerStatus, nil
}

func (rollerStatusDao *RollerStatusDao) CreateRollerStatus(rollerStatus basemodel.RollerStatus) error {
	rollerStatus.CreateTime = time.Now()
	rollerStatus.UpdateTime = time.Now()
	result := rollerStatusDao.DB.Model(&rollerStatus).Create(&rollerStatus)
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
	result := rollerStatusDao.DB.Model(new(basemodel.RollerStatus)).Where("device_id = ?", DeviceID).First(&rollerStatus)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		log.Logger.Errorf("The record does not exist.")
		return result.Error
	}

	log.Logger.Infof("The number of rows affected：%v", result.RowsAffected)
	return nil
}
