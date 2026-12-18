package cronjob

import (
	"time"

	podmetrics "pod2/internal/pkg/metrics"
)

// ExpirationTaskManager 过期/异常任务取消处理
func (svc *Service) ExpirationTaskManager() {
	for {
		start := time.Now()
		svc.taskHandler.AutoTaskCancel()  // 自动取消任务会处理过期任务
		svc.taskHandler.LifterTaskAbort() // lifter任务中断

		podmetrics.ObserveJob("ExpirationTaskManager", start, true)
		time.Sleep(time.Second * 1)
	}
}
