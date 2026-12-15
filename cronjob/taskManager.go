package cronjob

import (
	"pod2/service/taskhandler"
	"time"
)

func TaskManager() {
	for {
		taskhandler.CheckAndGenMidWareTask() // 生成中间件任务: 查询已分配AGV的主任务,分配AGV/Roller/TCS给任务  Dispatched --> AgvMoving
		taskhandler.SendDockingTaskAction()  // 发送对接任务动作: 检查AGV到达料口，对接任务执行  AgvMoving --> AgvArrived -->Docking
		taskhandler.CheckDockingStatus()     // 检查对接任务的完成状态: 更新其主任务MainTask的状态  Docking --> DockingCompleted
		taskhandler.SendTaskContinue()       // 发送任务继续动作: 即在对接完成后继续执行后面动作，离开料口。   DockingCompleted --> AgvContinue --> Finished

		time.Sleep(time.Millisecond * 500)
	}
}
