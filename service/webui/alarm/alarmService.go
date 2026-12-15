package task

import "pod2/service/webui/alarm/dto"

type Service interface {
	GetAlarmList() (*dto.AlarmDTO, error)
}
