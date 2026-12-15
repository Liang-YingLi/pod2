package impl

import (
	"pod2/service/webui/task"
	v1 "pod2/service/webui/task/dao/v1"
	"pod2/service/webui/task/dto"
)

type TaskServiceImpl struct {
	dao v1.Dao
}

func (t *TaskServiceImpl) GetMainTaskList(taskID string, agvID string) (*dto.MainTaskDTO, error) {
	mainTaskList, err := t.dao.GetMainTaskList(taskID, agvID)
	if err != nil {
		return nil, err
	}

	var mainTaskDTO = dto.MainTaskDTO{
		MainTaskList: *mainTaskList,
	}

	return &mainTaskDTO, nil
}

////////////////////////////////////////////////////////////

func NewTaskServiceImpl(dao v1.Dao) *TaskServiceImpl {
	return &TaskServiceImpl{dao}
}

var _ task.Service = &TaskServiceImpl{}
