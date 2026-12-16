package v1

import v1 "pod2/internal/biz/webui/alarm"

type AlarmController struct {
	Service v1.Service
}

func NewAlarmController(service v1.Service) *AlarmController {
	return &AlarmController{service}
}
