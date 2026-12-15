package cronjob

import (
	"pod2/sharebountypool"
	"time"
)

// BountyPoolStatusMonitor 赏金池状态监控, 负责管理赏金池中: 1.任务的分配; 2.任务状态的监控; 3.Worker状态的监控及更新
func BountyPoolStatusMonitor() {
	sharebountypool.WorkerFindTask()

	for {
		//检查更新赏金池中任务的状态以及赏金初始值的计算
		sharebountypool.GenerateBountyMission()

		//检查更新Worker池中Worker的状态
		sharebountypool.UpdateWorkerPoolStatus()

		time.Sleep(1 * time.Second)
	}
}
