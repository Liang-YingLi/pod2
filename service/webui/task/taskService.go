package task

import "pod2/service/webui/task/dto"

type Service interface {
	GetMainTaskList(taskID string, agvID string) (*dto.MainTaskDTO, error)
}
