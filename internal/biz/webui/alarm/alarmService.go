package alarm

import (
	"pod2/internal/biz/webui/alarm/dto"
	"pod2/internal/model/basemodel"
)

type Service interface {
	GetAlarmList() (*dto.AlarmDTO, error)
	GetAlarmInfoByCodeAndType(alarmCode, alarmType, deviceType string) (basemodel.AlarmInfo, error)
}
