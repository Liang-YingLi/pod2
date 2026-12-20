package cronjob

import (
	"time"

	podmetrics "pod2/internal/pkg/metrics"
	"pod2/log"
)

const taskStageInterval = 500 * time.Millisecond

func (svc *Service) TaskManager() {
	svc.taskHandler.RecoverInterruptedTaskCommands()
	go svc.runTaskStage("TaskManager.CheckAndGenMidWareTask", svc.taskHandler.CheckAndGenMidWareTask)
	go svc.runTaskStage("TaskManager.SendDockingTaskAction", svc.taskHandler.SendDockingTaskAction)
	go svc.runTaskStage("TaskManager.ProcessCancelCommands", svc.taskHandler.ProcessCancelCommands)
	go svc.runTaskStage("TaskManager.CheckDockingStatus", svc.taskHandler.CheckDockingStatus)
	go svc.runTaskStage("TaskManager.SendTaskContinue", svc.taskHandler.SendTaskContinue)
}

func (svc *Service) runTaskStage(name string, fn func()) {
	for {
		start := time.Now()
		success := true
		func() {
			defer func() {
				if r := recover(); r != nil {
					success = false
					log.Logger.Errorf("%s panic: %v", name, r)
				}
			}()
			fn()
		}()
		podmetrics.ObserveJob(name, start, success)
		time.Sleep(taskStageInterval)
	}
}
