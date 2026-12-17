package basedao

import (
	"errors"
	"time"

	"pod2/internal/biz/repo"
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
	if err := rollerStatusDao.DB.Where("device_id = ?", deviceID).Find(&rollerStatus).Error; err != nil {
		return rollerStatus, err
	}

	return rollerStatus, nil
}

func (rollerStatusDao *RollerStatusDao) CreateRollerStatus(rollerStatus basemodel.RollerStatus) error {
	rollerStatus.CreateTime = time.Now()
	rollerStatus.UpdateTime = time.Now()
	if err := rollerStatusDao.DB.Create(&rollerStatus).Error; err != nil {
		return err
	}

	return nil
}

func (rollerStatusDao *RollerStatusDao) UpdateRollerStatusToDB(rollerStatus basemodel.RollerStatus) error {
	rollerStatus.UpdateTime = time.Now()
	if err := rollerStatusDao.DB.Model(&rollerStatus).Where("device_id = ?", rollerStatus.DeviceID).Updates(rollerStatus).Error; err != nil {
		return err
	}

	return nil
}

func (rollerStatusDao *RollerStatusDao) ExistRollerStatusByDeviceID(DeviceID string) error {
	var rollerStatus basemodel.RollerStatus
	result := rollerStatusDao.DB.Where("device_id = ?", DeviceID).First(&rollerStatus)
	if err := result.Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repo.ErrNotFound
		}
		return err
	}

	log.Logger.Infof("The number of rows affected：%v", result.RowsAffected)
	return nil
}

func (rollerStatusDao *RollerStatusDao) GetAllRollerStatus() ([]basemodel.RollerStatus, error) {
	var rows []basemodel.RollerStatus
	if err := rollerStatusDao.DB.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
