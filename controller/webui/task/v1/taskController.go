package v1

import "pod2/service/webui/task"

type TaskController struct {
	Service task.Service
}

func NewTaskController(service task.Service) *TaskController {
	return &TaskController{service}
}
