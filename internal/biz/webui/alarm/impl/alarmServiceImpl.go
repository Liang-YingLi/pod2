package impl

import (
	"pod2/internal/biz/repo"
	v2 "pod2/internal/biz/webui/alarm"
	v1 "pod2/internal/biz/webui/alarm/dao/v1"
	"pod2/internal/biz/webui/alarm/dto"
	"pod2/internal/model/basemodel"
)

type AlarmServiceImpl struct {
	dao           v1.Dao
	alarmInfoRepo repo.AlarmInfoRepo
}

func (a *AlarmServiceImpl) GetAlarmList() (*dto.AlarmDTO, error) {
	alarmList, err := a.dao.GetAlarmList()
	if err != nil {
		return nil, err
	}

	var alarmDTO = dto.AlarmDTO{
		AlarmList: *alarmList,
	}

	return &alarmDTO, nil
}

func (a *AlarmServiceImpl) GetAlarmInfoByCodeAndType(alarmCode, alarmType, deviceType string) (basemodel.AlarmInfo, error) {
	return a.alarmInfoRepo.GetAlarmInfoByCodeAndType(alarmCode, alarmType, deviceType)
}

////////////////////////////////////////////////////////////

func NewAlarmServiceImpl(dao v1.Dao, alarmInfoRepo repo.AlarmInfoRepo) *AlarmServiceImpl {
	return &AlarmServiceImpl{dao: dao, alarmInfoRepo: alarmInfoRepo}
}

var _ v2.Service = &AlarmServiceImpl{}
