package cronjob

import (
	"time"

	podmetrics "pod2/internal/pkg/metrics"
)

// BountyPoolStatusMonitor 赏金池状态监控, 负责管理赏金池中: 1.任务的分配; 2.任务状态的监控; 3.Worker状态的监控及更新
func (svc *Service) BountyPoolStatusMonitor() {
	svc.bountyPool.WorkerFindTask()

	for {
		start := time.Now()
		//检查更新赏金池中任务的状态以及赏金初始值的计算
		svc.bountyPool.GenerateBountyMission()

		//检查更新Worker池中Worker的状态
		svc.bountyPool.UpdateWorkerPoolStatus()

		podmetrics.ObserveJob("BountyPoolStatusMonitor", start, true)
		time.Sleep(1 * time.Second)
	}
}
