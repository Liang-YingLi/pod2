package main

import (
	"github.com/robfig/cron/v3"
	"net/http"
	_ "net/http/pprof"
	"pod2/controller"
	"pod2/cronjob"
	"pod2/db"
	"pod2/redis"
	"pod2/service/rcs"
	"pod2/service/taskfsm"
	"pod2/service/taskhandler"
)

func main() {
	go func() {
		// 启动 pprof 调试端口，不影响你的业务接口
		http.ListenAndServe("0.0.0.0:6060", nil)
	}()

	db.InitDB()
	taskfsm.Configure(db.NewDB())
	redis.InitRedis()
	redis.ClearRedis()

	go cronjob.TaskGenerator()           // 任务生成
	go cronjob.BountyPoolStatusMonitor() // 生成任务赏金池、worker的更新
	go cronjob.TaskManager()             // 任务管理

	go cronjob.DisconnectError()       // 设备掉线异常处理
	go cronjob.ExpirationTaskManager() // 过期/异常任务处理
	go runCron()

	controller.InitRouter() // 初始化路由
}

// runCron 定时任务
func runCron() {
	// 当前定时任务执行完，才能执行下一个定时任务
	// 非官方文档：https://blog.yasking.org/a/golang-cron-task.html
	c := cron.New(cron.WithChain(cron.DelayIfStillRunning(cron.DefaultLogger)))

	// 分、时、月中哪一天：1–31、月、周：0–6
	_, _ = c.AddFunc("0 23 * * 6", cronjob.HistoricalTaskMigration)

	_, _ = c.AddFunc("@every 10s", cronjob.AgvIdleSchedule)

	_, _ = c.AddFunc("@every 5s", taskhandler.RcsCancel)

	_, _ = c.AddFunc("@every 10s", redis.ClearRedis) // 每隔10秒，清除赏金池所有任务。由生成任务那边加载赏金任务

	_, _ = c.AddFunc("@every 1h", rcs.RecoverAgvPosition) //每隔1小时更改agv小车的位置，使agv自动调度
	c.Start()
}
