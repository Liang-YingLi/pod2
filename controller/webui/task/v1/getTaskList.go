package v1

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/controller/webui/task/v1/vo"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/log"
)

type getMainTaskListRequest struct {
	TaskID string
	AgvID  string
}

func (t *TaskController) GetMainTaskList(c *gin.Context) {
	var requestParam getMainTaskListRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mainTaskList, err := t.Service.GetMainTaskList(requestParam.TaskID, requestParam.AgvID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for _, mainTask := range mainTaskList.MainTaskList {
		log.Logger.Infof("mainTask: %+v", *mainTask)
	}

	var mainTaskVOList []*vo.MainTaskVO
	for _, mainTask := range mainTaskList.MainTaskList {
		mainTaskVO := getTaskListRespond(mainTask)
		mainTaskVOList = append(mainTaskVOList, mainTaskVO)
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": c.Query("reqCode"),
		"code":    "0",
		"message": "success",
		"data":    mainTaskVOList,
	})
}

func getTaskListRespond(mainTask *taskmodel.MainTask) *vo.MainTaskVO {
	// 根据 TaskType、Caller 判断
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

	var time = mainTask.RcsStartTime
	rcsstarttime := time.Format("2006-01-02 15:04:05")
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

	var taskVO = vo.MainTaskVO{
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
		TaskContent:    taskContent, // 根据 TaskType、Caller 判断
	}

	return &taskVO
}
