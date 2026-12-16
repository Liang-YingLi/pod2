package impl

import (
	"gorm.io/gorm"

	v1 "pod2/internal/biz/webui/alarm/dao/v1"
	"pod2/internal/model/basemodel"
)

type DaoImpl struct {
	db *gorm.DB
}

func NewDaoImpl(db *gorm.DB) v1.Dao { return &DaoImpl{db: db} }

func (d *DaoImpl) GetAlarmList() (*[]*basemodel.DeviceWarningAlarm, error) {
	var alarmList []*basemodel.DeviceWarningAlarm

	db := d.db.Find(&alarmList)
	if db.Error != nil {
		return nil, db.Error
	}

	return &alarmList, nil
}
