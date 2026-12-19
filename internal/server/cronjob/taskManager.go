package cronjob

import (
	"time"

	podmetrics "pod2/internal/pkg/metrics"
)

func (svc *Service) TaskManager() {
	svc.taskHandler.RecoverInterruptedTaskCommands()
	for {
		start := time.Now()
		svc.taskHandler.CheckAndGenMidWareTask() // 生成阶段：并发创建 Roller/TCS，再创建 AGV，提交子任务
		svc.taskHandler.SendDockingTaskAction()  // 对接阶段：并发下发 Roller/TCS 对接
		svc.taskHandler.ProcessCancelCommands()  // 补偿阶段：重试取消命令
		svc.taskHandler.CheckDockingStatus()     // 检查对接任务的完成状态: 更新其主任务MainTask的状态  Docking --> DockingCompleted
		svc.taskHandler.SendTaskContinue()       // 发送任务继续动作: 即在对接完成后继续执行后面动作，离开料口。   DockingCompleted --> AgvContinue --> Finished

		podmetrics.ObserveJob("TaskManager", start, true)
		time.Sleep(time.Millisecond * 500)
	}
}
