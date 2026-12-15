package cronjob

import (
	"pod2/service/taskhandler"
	"time"
)

// ExpirationTaskManager 过期/异常任务取消处理
func ExpirationTaskManager() {
	for {
		taskhandler.AutoTaskCancel()  // 自动取消任务会处理过期任务
		taskhandler.LifterTaskAbort() // lifter任务中断

		time.Sleep(time.Second * 1)
	}
}
