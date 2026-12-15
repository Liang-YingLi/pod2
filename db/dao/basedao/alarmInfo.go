package basedao

import (
	"gorm.io/gorm"
	"pod2/db"
	"pod2/db/model/basemodel"
	"time"
)

type AlarmInfoDao struct {
	*gorm.DB
}

func NewAlarmInfoDao() *AlarmInfoDao {
	return &AlarmInfoDao{db.NewDB()}
}

// GetAllAlarmInfo 获取所有报警信息
func (dao *AlarmInfoDao) GetAllAlarmInfo() ([]basemodel.AlarmInfo, error) {
	var alarms []basemodel.AlarmInfo
	result := dao.DB.Model(new(basemodel.AlarmInfo)).Find(&alarms)
	if result.Error != nil {
		return alarms, result.Error
	}
	return alarms, nil
}

// GetAlarmInfoByCodeAndType 根据报警码、报警类型和设备类型查询报警信息
func (dao *AlarmInfoDao) GetAlarmInfoByCodeAndType(alarmCode, alarmType, deviceType string) (basemodel.AlarmInfo, error) {
	var alarm basemodel.AlarmInfo
	result := dao.DB.Model(new(basemodel.AlarmInfo)).
		Where("alarm_code = ? AND alarm_type = ? AND device_type = ?", alarmCode, alarmType, deviceType).
		Find(&alarm)
	if result.Error != nil {
		return alarm, result.Error
	}
	return alarm, nil
}

// GetAlarmInfoByID 根据报警ID获取报警信息
func (dao *AlarmInfoDao) GetAlarmInfoByID(id uint) (basemodel.AlarmInfo, error) {
	var alarm basemodel.AlarmInfo
	result := dao.DB.Model(new(basemodel.AlarmInfo)).Where("id = ?", id).Find(&alarm)
	if result.Error != nil {
		return alarm, result.Error
	}
	return alarm, nil
}

// CreateAlarmInfo 插入一条报警信息
func (dao *AlarmInfoDao) CreateAlarmInfo(alarm basemodel.AlarmInfo) (basemodel.AlarmInfo, error) {
	alarm.CreateTime = time.Now()
	alarm.UpdateTime = time.Now()
	result := dao.DB.Model(new(basemodel.AlarmInfo)).Create(&alarm)
	if result.Error != nil {
		return alarm, result.Error
	}
	return alarm, nil
}

// UpdateAlarmInfo 更新报警信息
func (dao *AlarmInfoDao) UpdateAlarmInfo(alarm basemodel.AlarmInfo) error {
	alarm.UpdateTime = time.Now()
	update := dao.DB.Model(new(basemodel.AlarmInfo)).Where("id = ?", alarm.ID).Updates(&alarm)
	if update.Error != nil {
		return update.Error
	}
	return nil
}

// SoftDeleteAlarmInfo 软删除报警信息
func (dao *AlarmInfoDao) SoftDeleteAlarmInfo(id uint) error {
	deleteTime := time.Now()
	update := dao.DB.Model(new(basemodel.AlarmInfo)).
		Where("id = ?", id).
		Update("delete_time", deleteTime)
	if update.Error != nil {
		return update.Error
	}
	return nil
}
