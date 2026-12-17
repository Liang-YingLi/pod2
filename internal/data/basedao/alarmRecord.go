package basedao

import (
	"gorm.io/gorm"

	"pod2/internal/model/basemodel"
)

type AlarmRecordDao struct {
	*gorm.DB
}

func NewAlarmRecordDao(database *gorm.DB) *AlarmRecordDao {
	return &AlarmRecordDao{database}
}

func (dao *AlarmRecordDao) CreateBatch(records []basemodel.AlarmRecord) error {
	if len(records) == 0 {
		return nil
	}
	return dao.DB.Create(&records).Error
}

func (dao *AlarmRecordDao) GetAllRecords() ([]basemodel.AlarmRecord, error) {
	var records []basemodel.AlarmRecord
	if err := dao.DB.Order("id DESC").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}
