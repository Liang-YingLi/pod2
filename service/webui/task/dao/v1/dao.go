package v1

import (
	"pod2/db/model/taskmodel"
)

type Dao interface {
	GetMainTaskList(taskID string, agvID string) (*[]*taskmodel.MainTask, error)
}
