package cronjob

import (
	"time"
)

// ExpirationTaskManager 过期/异常任务取消处理
func (svc *Service) ExpirationTaskManager() {
	for {
		svc.taskHandler.AutoTaskCancel()  // 自动取消任务会处理过期任务
		svc.taskHandler.LifterTaskAbort() // lifter任务中断

		time.Sleep(time.Second * 1)
	}
}
