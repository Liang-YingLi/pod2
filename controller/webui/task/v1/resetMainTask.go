package v1

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/taskdao"
	"pod2/global"
	"pod2/log"
	"pod2/service/taskfsm"
	"pod2/service/taskhandler"
	"time"
)

/*
通过前端的一键重置功能
1. 收到前端的请求后
2. 将maintask的状态改成frontCancel，mcs发送midware取消任务，全解锁设备
3. 把主任务状态改为fail
*/
type resetMainTaskRequest struct { //限制任务类型的最大任务数量
	ReqCode    string `json:"reqCode"`
	ReqTime    string `json:"reqTime"`
	MainTaskID string `json:"mainTaskID"`
}

func (t *TaskController) ResetMainTask(c *gin.Context) {
	var requestParam resetMainTaskRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// 1.修改MainTask的状态
	mainTask, _ := taskdao.NewMaintaskdao().GetMainTaskByID(requestParam.MainTaskID)
	if mainTask.Status != global.Docking {
		if mainTask.Status != global.MainTaskFrontCancel {
			res, fireErr := taskfsm.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvFrontEndCancel, nil)
			if fireErr != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": fireErr.Error()})
				return
			}
			if !res.Applied {
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("reset transition ignored: %+v", res)})
				return
			}
			res.ApplyMain(&mainTask)
		}
		// 2.解锁小车和port锁
		var cancelSubtasksError error
		flag := taskhandler.CancelSubtasks(mainTask)
		if !flag {
			cancelSubtasksError = fmt.Errorf("taskhandler.CancelSubtasks failed")
		}
		agvTasks, _ := taskdao.NewAgvtaskdao().GetAgvTaskByAgvCode(mainTask.AgvID)
		for _, agvTask := range agvTasks {
			// 检查任务状态是否不是 Failed 也不是 Finished
			if agvTask.TaskStatus != global.Failed && agvTask.TaskStatus != global.DeviceTaskStatus4Finished {
				// 修改任务状态为 Failed
				agvTask.UpdateTime = time.Now()
				res, fireErr := taskfsm.FireAgv(context.Background(), agvTask.AgvTaskID, taskfsm.EvCancelled, nil)
				if fireErr != nil {
					log.Logger.Errorf("UpdateAgvTaskTODB err: %v", fireErr)
					continue
				}
				if !res.Applied {
					log.Logger.Warnf("reset agv task transition ignored: %+v", res)
					continue
				}
			}
		}

		// 3. 把主任务状态改为 fail
		mainTask.CancelReason = fmt.Sprintf("Abnormal state,mainTask.Status = %v。%v", mainTask.Status, "The task was cancelled manually from the front end.")
		res, fireErr := taskfsm.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvCancelCompleted, map[string]interface{}{"cancel_reason": mainTask.CancelReason})
		if fireErr != nil {
			log.Logger.Errorf("UpdateMainTaskTODB err: %v", fireErr)
			return
		}
		if !res.Applied {
			log.Logger.Warnf("reset final transition ignored: %+v", res)
			return
		}
		res.ApplyMain(&mainTask)
		if cancelSubtasksError != nil {
			log.Logger.Errorf("CancelSubtasks error: %v", cancelSubtasksError)
		}
		// 启动一个 goroutine 来异步处理延迟解锁操作
		go func() {
			// 延迟 10 秒
			<-time.After(10 * time.Second)
			var releaseLockError error
			ok := taskhandler.ReleaseLock(mainTask)
			if !ok {
				releaseLockError = fmt.Errorf("taskhandler.ReleaseLock failed")
			}
			if releaseLockError != nil {
				log.Logger.Errorf("ReleaseLock error: %v", releaseLockError)
			}
		}()
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": requestParam.ReqCode,
		"code":    "0",
		"message": "success",
		"data":    "",
	})
}
