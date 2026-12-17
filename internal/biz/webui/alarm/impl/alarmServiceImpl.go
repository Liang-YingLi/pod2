package impl

import (
	"pod2/internal/biz/devicealarm"
	"pod2/internal/biz/repo"
	v2 "pod2/internal/biz/webui/alarm"
	"pod2/internal/biz/webui/alarm/dto"
	"pod2/internal/model/basemodel"
)

type AlarmServiceImpl struct {
	alarmRecordRepo    repo.AlarmRecordRepo
	deviceAlarmService *devicealarm.Service
}

func (a *AlarmServiceImpl) GetAlarmList() (*dto.AlarmDTO, error) {
	alarms, err := a.alarmRecordRepo.GetAllRecords()
	if err != nil {
		return nil, err
	}

	alarmList := make([]*basemodel.AlarmRecord, 0, len(alarms))
	for i := range alarms {
		alarmList = append(alarmList, &alarms[i])
	}
	var alarmDTO = dto.AlarmDTO{
		AlarmList: alarmList,
	}

	return &alarmDTO, nil
}

func (a *AlarmServiceImpl) GetActiveAlarmList() ([]*devicealarm.ActiveAlarm, error) {
	return a.deviceAlarmService.ListActive()
}

////////////////////////////////////////////////////////////

func NewAlarmServiceImpl(alarmRecordRepo repo.AlarmRecordRepo, deviceAlarmService *devicealarm.Service) *AlarmServiceImpl {
	return &AlarmServiceImpl{alarmRecordRepo: alarmRecordRepo, deviceAlarmService: deviceAlarmService}
}

var _ v2.Service = &AlarmServiceImpl{}
