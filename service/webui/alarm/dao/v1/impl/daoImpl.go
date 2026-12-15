package impl

import (
	"gorm.io/gorm"
	"pod2/db/model/basemodel"
)

type DaoImpl struct {
	db *gorm.DB
}

func NewDaoImpl(db *gorm.DB) *DaoImpl { return &DaoImpl{db: db} }

func (d *DaoImpl) GetAlarmList() (*[]*basemodel.DeviceWarningAlarm, error) {
	var alarmList []*basemodel.DeviceWarningAlarm

	db := d.db.Model(&basemodel.DeviceWarningAlarm{}).Find(&alarmList)
	if db.Error != nil {
		return nil, db.Error
	}

	return &alarmList, nil
}
