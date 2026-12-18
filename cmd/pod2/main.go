package main

import (
	"net/http"
	_ "net/http/pprof"
	"os"
	"time"

	"github.com/robfig/cron/v3"

	webauth "pod2/internal/biz/webui/auth"
	podmetrics "pod2/internal/pkg/metrics"
	httpapi "pod2/internal/server/http"
	podlog "pod2/log"
)

func main() {
	podlog.InitLog()

	go func() {
		// 启动 pprof 调试端口，不影响你的业务接口
		http.ListenAndServe("0.0.0.0:6060", nil)
	}()

	app, cleanup, err := wireApp()
	if err != nil {
		podlog.Logger.Fatalf("wire app failed: %v", err)
	}
	defer cleanup()

	metricsAddr := os.Getenv("POD2_METRICS_ADDR")
	if metricsAddr == "" {
		metricsAddr = podmetrics.DefaultAddr
	}
	go func() {
		podlog.Logger.Infof("metrics server listening on %s", metricsAddr)
		if err := podmetrics.Serve(metricsAddr); err != nil {
			podlog.Logger.Errorf("metrics server failed: %v", err)
		}
	}()

	created, err := app.Auth.EnsureInitialAdmin()
	if err != nil {
		podlog.Logger.Fatalf("创建初始管理员账号失败: %v", err)
	}
	if created {
		podlog.Logger.Infof("已创建初始管理员账号 %s，首次登录后必须修改密码", webauth.InitialAdminUsername)
	}

	app.BountyPool.ClearBountyPool()

	go app.Cron.TaskGenerator()           // 任务生成
	go app.Cron.BountyPoolStatusMonitor() // 生成任务赏金池、worker的更新
	go app.Cron.TaskManager()             // 任务管理

	go app.Cron.DisconnectError()       // 设备掉线异常处理
	go app.Cron.ExpirationTaskManager() // 过期/异常任务处理
	go runCron(app)

	httpapi.InitRouter(app.Router) // 初始化路由
}

// runCron 定时任务
func runCron(app *App) {
	// 当前定时任务执行完，才能执行下一个定时任务
	// 非官方文档：https://blog.yasking.org/a/golang-cron-task.html
	c := cron.New(cron.WithChain(cron.DelayIfStillRunning(cron.DefaultLogger)))

	// 分、时、月中哪一天：1–31、月、周：0–6
	_, _ = c.AddFunc("0 23 * * 6", trackJob("HistoricalTaskMigration", app.Cron.HistoricalTaskMigration))

	_, _ = c.AddFunc("@every 10s", trackJob("AgvIdleSchedule", app.Cron.AgvIdleSchedule))

	_, _ = c.AddFunc("@every 5s", trackJob("RcsCancel", app.TaskHandler.RcsCancel))

	_, _ = c.AddFunc("@every 10s", trackJob("ClearBountyPool", app.BountyPool.ClearBountyPool)) // 每隔10秒，清除赏金池所有任务

	_, _ = c.AddFunc("@every 1h", trackJob("RecoverAgvPosition", app.Rcs.RecoverAgvPosition)) //每隔1小时更改agv小车的位置，使agv自动调度
	c.Start()
}

func trackJob(name string, fn func()) func() {
	return func() {
		start := time.Now()
		success := false
		defer func() {
			podmetrics.ObserveJob(name, start, success)
		}()
		fn()
		success = true
	}
}
