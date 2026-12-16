package dto

import (
	"pod2/internal/model/basemodel"
)

type AlarmDTO struct {
	AlarmList []*basemodel.DeviceWarningAlarm `json:"alarmList"`
}
