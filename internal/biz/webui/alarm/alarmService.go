package alarm

import (
	"pod2/internal/biz/devicealarm"
	"pod2/internal/biz/webui/alarm/dto"
)

type Service interface {
	GetAlarmList() (*dto.AlarmDTO, error)
	GetActiveAlarmList() ([]*devicealarm.ActiveAlarm, error)
}
