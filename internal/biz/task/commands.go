package task

import (
	"context"
	"fmt"
	"time"

	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/log"
)

func (u *Usecase) GetTimeLimit() (basemodel.TimeLimit, error) {
	timeLimit, err := u.timeLimitRepo.GetTimeLimit()
	if err != nil {
		return basemodel.TimeLimit{}, apperr.Internal(err)
	}
	return timeLimit, nil
}

func (u *Usecase) UpdateTimeLimit(limitType, limitTime string) error {
	switch limitType {
	case "1":
		limitType = "TimeLimitForAgvMoving"
	case "2":
		limitType = "TimeLimitForDocking"
	case "3":
		limitType = "TimeLimitForRawAndDispatched"
	case "4":
		limitType = "TimeLimitForAGVRecover"
	default:
		return apperr.New(apperr.InvalidParams, "LimitType Error")
	}

	if err := u.timeLimitRepo.UpdateTimeLimit(limitType, limitTime); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func (u *Usecase) ResetMainTask(mainTaskID string) error {
	mainTask, err := u.mainTaskRepo.GetMainTaskByID(mainTaskID)
	if err != nil {
		return apperr.Internal(err)
	}
	if mainTask.MainTaskID == "" {
		return apperr.New(apperr.TaskNotFound, "任务不存在")
	}
	if mainTask.Status == global.Docking {
		return nil
	}

	if mainTask.Status != global.MainTaskFrontCancel {
		res, fireErr := u.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvFrontEndCancel, nil)
		if fireErr != nil {
			return apperr.Internal(fireErr)
		}
		if !res.Applied {
			log.Logger.Warnf("reset transition ignored: %+v", res)
			return apperr.New(apperr.TaskStateConflict, "任务当前状态不允许重置")
		}
		res.ApplyMain(&mainTask)
	}

	var cancelSubtasksError error
	if !u.taskHandler.CancelSubtasks(mainTask) {
		cancelSubtasksError = fmt.Errorf("taskhandler.CancelSubtasks failed")
	}
	agvTasks, _ := u.agvTaskRepo.GetAgvTaskByAgvCode(mainTask.AgvID)
	for _, agvTask := range agvTasks {
		if agvTask.TaskStatus == global.Failed || agvTask.TaskStatus == global.DeviceTaskStatus4Finished {
			continue
		}
		agvTask.UpdateTime = time.Now()
		res, fireErr := u.taskFSM.FireAgv(context.Background(), agvTask.AgvTaskID, taskfsm.EvCancelled, nil)
		if fireErr != nil {
			log.Logger.Errorf("UpdateAgvTaskTODB err: %v", fireErr)
			continue
		}
		if !res.Applied {
			log.Logger.Warnf("reset agv task transition ignored: %+v", res)
		}
	}

	mainTask.CancelReason = fmt.Sprintf("Abnormal state,mainTask.Status = %v。%v", mainTask.Status, "The task was cancelled manually from the front end.")
	res, fireErr := u.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvCancelCompleted, map[string]interface{}{"cancel_reason": mainTask.CancelReason})
	if fireErr != nil {
		return apperr.Internal(fireErr)
	}
	if !res.Applied {
		log.Logger.Warnf("reset final transition ignored: %+v", res)
		return apperr.New(apperr.TaskStateConflict, "任务当前状态不允许重置")
	}
	res.ApplyMain(&mainTask)
	if cancelSubtasksError != nil {
		log.Logger.Errorf("CancelSubtasks error: %v", cancelSubtasksError)
	}

	go func() {
		<-time.After(10 * time.Second)
		if !u.taskHandler.ReleaseLock(mainTask) {
			log.Logger.Errorf("ReleaseLock error: taskhandler.ReleaseLock failed")
		}
	}()

	return nil
}
