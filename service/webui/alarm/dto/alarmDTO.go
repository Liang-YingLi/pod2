package dto

import (
	"pod2/db/model/basemodel"
)

type AlarmDTO struct {
	AlarmList []*basemodel.DeviceWarningAlarm `json:"alarmList"`
}
