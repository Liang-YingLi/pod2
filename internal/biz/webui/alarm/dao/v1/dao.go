package v1

import (
	"pod2/internal/model/basemodel"
)

type Dao interface {
	GetAlarmList() (*[]*basemodel.DeviceWarningAlarm, error)
}
