package basedao

import (
	"gorm.io/gorm"

	"pod2/internal/model/basemodel"
)

type AlarmRuleDao struct {
	*gorm.DB
}

func NewAlarmRuleDao(database *gorm.DB) *AlarmRuleDao {
	return &AlarmRuleDao{database}
}

func (dao *AlarmRuleDao) GetEnabledByDeviceType(deviceType string) ([]basemodel.AlarmRule, error) {
	var rules []basemodel.AlarmRule
	if err := dao.DB.Where("device_type = ? AND enabled = ?", deviceType, true).Find(&rules).Error; err != nil {
		return nil, err
	}
	return rules, nil
}

func (dao *AlarmRuleDao) GetAllEnabled() ([]basemodel.AlarmRule, error) {
	var rules []basemodel.AlarmRule
	if err := dao.DB.Where("enabled = ?", true).Find(&rules).Error; err != nil {
		return nil, err
	}
	return rules, nil
}
