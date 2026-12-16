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
	if err := deviceDao.DB.Find(&devices).Error; err != nil {
		return devices, err
	}

	return devices, nil
}

func (deviceDao *DeviceDao) GetDeviceByDeviceID(DeviceID string) (basemodel.Device, error) {
	var device basemodel.Device
	if err := deviceDao.DB.Where("device_id = ?", DeviceID).Find(&device).Error; err != nil {
		return device, err
	}

	return device, nil
}

func (deviceDao *DeviceDao) GetDeviceByBindIP(BindIP string) (basemodel.Device, error) {
	var device basemodel.Device
	if err := deviceDao.DB.Where("bind_ip = ?", BindIP).Find(&device).Error; err != nil {
		return device, err
	}

	return device, nil
}

func (deviceDao *DeviceDao) UpdateDeviceStatus(d basemodel.Device) error {
	if err := deviceDao.DB.Model(&basemodel.Device{}).Updates(&d).Error; err != nil {
		return err
	}

	return nil
}

func (deviceDao *DeviceDao) IsIPAlreadyUsed(ip string) (bool, error) {
	var bufferCount, rollerCount, lifterCount int64
	if err := deviceDao.DB.Model(&basemodel.Buffer{}).Where("buffer_ip = ?", ip).Count(&bufferCount).Error; err != nil {
		return false, err
	}

	if err := deviceDao.DB.Model(&basemodel.Roller{}).Where("roller_ip = ?", ip).Count(&rollerCount).Error; err != nil {
		return false, err
	}

	if err := deviceDao.DB.Model(&basemodel.Lifter{}).Where("lifter_ip = ?", ip).Count(&lifterCount).Error; err != nil {
		return false, err
	}

	return bufferCount+rollerCount+lifterCount > 0, nil
}

func (deviceDao *DeviceDao) IsLocationAlreadyUsed(location string) (bool, error) {
	var count int64
	if err := deviceDao.DB.Model(&basemodel.Port{}).Where("port_location = ? OR repair_location = ?", location, location).Count(&count).Error; err != nil {
		return false, err
	}

	return count > 0, nil
}
