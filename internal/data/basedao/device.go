package basedao

import (
	"gorm.io/gorm"

	"pod2/internal/model/basemodel"
)

type DeviceDao struct {
	*gorm.DB
}

func NewDeviceDao(database *gorm.DB) *DeviceDao {
	return &DeviceDao{database}
}

// GetAllDevice 获取所有设备
func (deviceDao *DeviceDao) GetAllDevice() ([]basemodel.Device, error) {
	var devices []basemodel.Device
	result := deviceDao.DB.Find(&devices)
	if result.Error != nil {
		return devices, result.Error
	}
	return devices, nil
}

func (deviceDao *DeviceDao) GetDeviceByDeviceID(DeviceID string) (basemodel.Device, error) {
	var device basemodel.Device
	result := deviceDao.DB.Where("device_id = ?", DeviceID).Find(&device)
	if result.Error != nil {
		return device, result.Error
	}
	return device, nil
}

func (deviceDao *DeviceDao) GetDeviceByBindIP(BindIP string) (basemodel.Device, error) {
	var device basemodel.Device
	result := deviceDao.DB.Where("bind_ip = ?", BindIP).Find(&device)
	if result.Error != nil {
		return device, result.Error
	}
	return device, nil
}

func (deviceDao *DeviceDao) UpdateDeviceStatus(d basemodel.Device) error {
	update := deviceDao.DB.Model(&basemodel.Device{}).Updates(&d)
	if update.Error != nil {
		return update.Error
	}
	return nil
}
