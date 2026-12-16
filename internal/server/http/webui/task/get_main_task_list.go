package taskhttp

import (
	"github.com/gin-gonic/gin"

	"pod2/global"
	taskbiz "pod2/internal/biz/task"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/task/dto"
	"pod2/internal/server/http/webui/task/vo"
)

type Handler struct {
	uc *taskbiz.Usecase
}

func NewHandler(uc *taskbiz.Usecase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) GetMainTaskList(c *gin.Context) (string, any, error) {
	var requestParam dto.GetMainTaskListRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		return c.Query("reqCode"), nil, apperr.New(apperr.InvalidParams, "请求参数格式错误")
	}

	mainTaskList, err := h.uc.ListMainTasks(c.Request.Context(), requestParam.TaskID, requestParam.AgvID)
	if err != nil {
		return c.Query("reqCode"), nil, apperr.Wrap(apperr.InternalError, "查询任务列表失败", err)
	}

	var mainTaskVOList []*vo.MainTaskVO
	for _, mainTask := range mainTaskList {
		mainTaskVOList = append(mainTaskVOList, getTaskListRespond(mainTask))
	}

	return c.Query("reqCode"), mainTaskVOList, nil
}

func getTaskListRespond(mainTask *taskbiz.MainTask) *vo.MainTaskVO {
	var taskContent string
	var tasktype string
	if mainTask.TaskType == global.Feeding {
		tasktype = "Load"
		if mainTask.Caller == global.Lifter {
			taskContent = "output from assembly lifter"
		}
		if mainTask.Caller == global.Buffer {
			taskContent = "output from buffer"
		}
	} else if mainTask.TaskType == global.UnFeeding {
		tasktype = "Unload"
		if mainTask.Caller == global.Lifter {
			taskContent = "input to packing lifter"
		}
		if mainTask.Caller == global.Buffer {
			taskContent = "input to buffer"
		}
	} else if mainTask.TaskType == global.TestNgTaskDown {
		taskContent = "transfer to FA"
	}

	var numfloors = len(mainTask.ExecuteFloors)
	var floorstatus string
	if numfloors == 1 {
		for _, b := range mainTask.ExecuteFloors {
			if b.Floor == "1" {
				floorstatus = "match to lower floor"
			}
			if b.Floor == "2" {
				floorstatus = "match to upper floor"
			}
		}
	}
	if numfloors == 2 {
		floorstatus = "match to two floors"
	}

	rcsstarttime := mainTask.RcsStartTime.Format("2006-01-02 15:04:05")
	if rcsstarttime == "0001-01-01 00:00:00" {
		rcsstarttime = "nill"
	}

	var rollertaskfrom string
	if mainTask.RollerTaskFrom != "" {
		rollertaskfrom = "yes"
	} else {
		rollertaskfrom = "no"
	}

	var tcstaskfrom string
	if mainTask.TcsTaskFrom != "" {
		tcstaskfrom = "yes"
	} else {
		tcstaskfrom = "no"
	}

	return &vo.MainTaskVO{
		MainTaskID:     mainTask.MainTaskID,
		TaskStatus:     mainTask.Status,
		CancelReason:   mainTask.CancelReason,
		TaskType:       tasktype,
		DeviceID:       mainTask.DeviceID,
		PortID:         mainTask.PortID,
		AgvID:          mainTask.AgvID,
		RollerID:       mainTask.RollerID,
		Caller:         mainTask.Caller,
		ExecuteFloors:  floorstatus,
		RcsUUID:        mainTask.RcsUUID,
		RollerTaskFrom: rollertaskfrom,
		TcsTaskFrom:    tcstaskfrom,
		RcsStartTime:   rcsstarttime,
		TaskContent:    taskContent,
	}
}
