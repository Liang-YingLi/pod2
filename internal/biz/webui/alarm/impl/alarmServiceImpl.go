package impl

import (
	"pod2/internal/biz/repo"
	v2 "pod2/internal/biz/webui/alarm"
	"pod2/internal/biz/webui/alarm/dto"
	"pod2/internal/model/basemodel"
)

type AlarmServiceImpl struct {
	warningAlarmRepo repo.DeviceWarningAlarmRepo
	alarmInfoRepo    repo.AlarmInfoRepo
}

func (a *AlarmServiceImpl) GetAlarmList() (*dto.AlarmDTO, error) {
	alarms, err := a.warningAlarmRepo.GetAllAlarms()
	if err != nil {
		return nil, err
	}

	alarmList := make([]*basemodel.DeviceWarningAlarm, 0, len(alarms))
	for i := range alarms {
		alarmList = append(alarmList, &alarms[i])
	}
	var alarmDTO = dto.AlarmDTO{
		AlarmList: alarmList,
	}

	return &alarmDTO, nil
}

func (a *AlarmServiceImpl) GetAlarmInfoByCodeAndType(alarmCode, alarmType, deviceType string) (basemodel.AlarmInfo, error) {
	return a.alarmInfoRepo.GetAlarmInfoByCodeAndType(alarmCode, alarmType, deviceType)
}

////////////////////////////////////////////////////////////

func NewAlarmServiceImpl(warningAlarmRepo repo.DeviceWarningAlarmRepo, alarmInfoRepo repo.AlarmInfoRepo) *AlarmServiceImpl {
	return &AlarmServiceImpl{warningAlarmRepo: warningAlarmRepo, alarmInfoRepo: alarmInfoRepo}
}

var _ v2.Service = &AlarmServiceImpl{}
