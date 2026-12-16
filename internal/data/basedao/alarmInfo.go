package basedao

import (
	"time"

	"gorm.io/gorm"

	"pod2/internal/model/basemodel"
)

type AlarmInfoDao struct {
	*gorm.DB
}

func NewAlarmInfoDao(database *gorm.DB) *AlarmInfoDao {
	return &AlarmInfoDao{database}
}

// GetAllAlarmInfo 获取所有报警信息
func (dao *AlarmInfoDao) GetAllAlarmInfo() ([]basemodel.AlarmInfo, error) {
	var alarms []basemodel.AlarmInfo
	if err := dao.DB.Find(&alarms).Error; err != nil {
		return alarms, err
	}

	return alarms, nil
}

// GetAlarmInfoByCodeAndType 根据报警码、报警类型和设备类型查询报警信息
func (dao *AlarmInfoDao) GetAlarmInfoByCodeAndType(alarmCode, alarmType, deviceType string) (basemodel.AlarmInfo, error) {
	var alarm basemodel.AlarmInfo
	if err := dao.DB.
		Where("alarm_code = ? AND alarm_type = ? AND device_type = ?", alarmCode, alarmType, deviceType).
		Find(&alarm).Error; err != nil {
		return alarm, err
	}

	return alarm, nil
}

// GetAlarmInfoByID 根据报警ID获取报警信息
func (dao *AlarmInfoDao) GetAlarmInfoByID(id uint) (basemodel.AlarmInfo, error) {
	var alarm basemodel.AlarmInfo
	if err := dao.DB.Where("id = ?", id).Find(&alarm).Error; err != nil {
		return alarm, err
	}

	return alarm, nil
}

// CreateAlarmInfo 插入一条报警信息
func (dao *AlarmInfoDao) CreateAlarmInfo(alarm basemodel.AlarmInfo) (basemodel.AlarmInfo, error) {
	alarm.CreateTime = time.Now()
	alarm.UpdateTime = time.Now()
	if err := dao.DB.Create(&alarm).Error; err != nil {
		return alarm, err
	}

	return alarm, nil
}

// UpdateAlarmInfo 更新报警信息
func (dao *AlarmInfoDao) UpdateAlarmInfo(alarm basemodel.AlarmInfo) error {
	alarm.UpdateTime = time.Now()
	if err := dao.DB.Model(&basemodel.AlarmInfo{}).Where("id = ?", alarm.ID).Updates(&alarm).Error; err != nil {
		return err
	}

	return nil
}

// SoftDeleteAlarmInfo 软删除报警信息
func (dao *AlarmInfoDao) SoftDeleteAlarmInfo(id uint) error {
	deleteTime := time.Now()
	if err := dao.DB.Model(&basemodel.AlarmInfo{}).
		Where("id = ?", id).
		Update("delete_time", deleteTime).Error; err != nil {
		return err
	}

	return nil
}
