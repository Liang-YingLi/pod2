package impl

import (
	v2 "pod2/service/webui/alarm"
	v1 "pod2/service/webui/alarm/dao/v1"
	"pod2/service/webui/alarm/dto"
)

type AlarmServiceImpl struct {
	dao v1.Dao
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

////////////////////////////////////////////////////////////

func NewAlarmServiceImpl(dao v1.Dao) *AlarmServiceImpl {
	return &AlarmServiceImpl{dao}
}

var _ v2.Service = &AlarmServiceImpl{}
