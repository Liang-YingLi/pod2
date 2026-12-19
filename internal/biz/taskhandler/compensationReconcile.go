package taskhandler

import (
	"context"

	"pod2/global"
	"pod2/internal/model/taskmodel"
	"pod2/log"
)

// reconcileCancelCompletion 是补偿完成对账：
// 仍有取消命令未完成时保留 AGV/Port 锁；
// 出现 manual_required/failed 时保留锁等待人工；
// 所有取消命令都 succeeded 后才调用 ReleaseLock。
func (svc *Service) reconcileCancelCompletion(mainTaskID string) {
	ctx := context.Background()
	commands, err := svc.taskCommandRepo.GetCommandsByMainTask(ctx, mainTaskID)
	if err != nil {
		log.Logger.Errorf("Reconcile cancel completion for %s failed: %v", mainTaskID, err)
		return
	}
	cancelCount := 0
	manual := false
	for _, command := range commands {
		if command.Stage == taskmodel.TaskCommandStageCancel {
			cancelCount++
			switch command.Status {
			case taskmodel.TaskCommandStatusSucceeded:
			case taskmodel.TaskCommandStatusManualRequired, taskmodel.TaskCommandStatusFailed:
				manual = true
			default:
				return
			}
			continue
		}
		switch command.Status {
		case taskmodel.TaskCommandStatusPending, taskmodel.TaskCommandStatusRetry, taskmodel.TaskCommandStatusProcessing:
			return
		}
	}
	if cancelCount == 0 {
		return
	}
	if manual {
		log.Logger.Errorf("Main task %s cancellation requires manual handling", mainTaskID)
		return
	}
	mainTask, err := svc.mainTaskRepo.GetMainTaskByID(mainTaskID)
	if err != nil {
		log.Logger.Errorf("Reconcile cancel completion load main task %s failed: %v", mainTaskID, err)
		return
	}
	if mainTask.MainTaskID == "" {
		log.Logger.Errorf("Reconcile cancel completion main task %s not found", mainTaskID)
		return
	}
	for _, command := range commands {
		if command.Action == taskmodel.TaskCommandActionCreateAgv && command.Status == taskmodel.TaskCommandStatusFailed {
			svc.unlockPortOnly(mainTask)
			log.Logger.Errorf("Main task %s AGV creation failed, keep AGV locked for manual handling", mainTaskID)
			return
		}
	}
	if ok := svc.ReleaseLock(mainTask); !ok {
		log.Logger.Errorf("Reconcile cancel completion release lock for %s failed", mainTaskID)
	}
}

func (svc *Service) unlockPortOnly(mainTask taskmodel.MainTask) {
	port, err := svc.portRepo.GetPortByPortID(mainTask.PortID)
	if err != nil {
		log.Logger.Errorf("Unlock port %s for main task %s failed: %v", mainTask.PortID, mainTask.MainTaskID, err)
		return
	}
	port.LOCK = global.UNLOCK
	if err := svc.portRepo.UpdatePortTODB(port); err != nil {
		log.Logger.Errorf("Unlock port %s for main task %s failed: %v", mainTask.PortID, mainTask.MainTaskID, err)
	}
}
