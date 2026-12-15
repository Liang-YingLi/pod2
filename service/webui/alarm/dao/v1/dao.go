package v1

import (
	"pod2/db/model/basemodel"
)

type Dao interface {
	GetAlarmList() (*[]*basemodel.DeviceWarningAlarm, error)
}
