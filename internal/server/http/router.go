package httpapi

import (
	webauth "pod2/internal/biz/webui/auth"
	"pod2/internal/pkg/httpresp"
	podmetrics "pod2/internal/pkg/metrics"
	"pod2/internal/server/http/callback/midwaresystemtomcs/manual"
	"pod2/internal/server/http/callback/midwaresystemtomcs/notify"
	"pod2/internal/server/http/callback/midwaresystemtomcs/plc"
	"pod2/internal/server/http/callback/v1/rcs"
	aV1 "pod2/internal/server/http/webui/alarm/v1"
	authhttp "pod2/internal/server/http/webui/auth"
	dV1 "pod2/internal/server/http/webui/device/v1"
	taskhttp "pod2/internal/server/http/webui/task"
	"pod2/middleware"
	"pod2/utils"

	"github.com/gin-gonic/gin"
)

type RouterDeps struct {
	TaskHandler      *taskhttp.Handler
	DeviceController *dV1.DeviceController
	AlarmController  *aV1.AlarmController
	AuthService      *webauth.Service
	AuthHandler      *authhttp.Handler
	RcsHandler       *rcs.Handler
	NotifyHandler    *notify.Handler
	ManualHandler    *manual.Handler
	PlcHandler       *plc.Handler
}

func InitRouter(deps RouterDeps) {
	gin.SetMode(utils.AppMode)
	r := gin.Default()
	r.Use(middleware.RequestID())
	r.Use(podmetrics.GinMiddleware())
	r.Use(middleware.AccessLog())
	r.Use(middleware.ToMcsRequestLog())

	//////////////////////////////// 接收到RCS通知的AGV状态 ////////////////////////////////
	rcsRouter := r.Group("/api/v1/mcs/agv")
	{
		rcsRouter.POST("/agvCallbackService/agvCallback", deps.RcsHandler.AgvCallback) // agvCallback 通知AGV任务状态agvArrived、Finished等
		rcsRouter.POST("/agvCallbackService/agvIdle", deps.RcsHandler.AgvIdleSchedule) // agvCallback 通知AGV任务状态agvArrived、Finished等
	}

	//////////////////////////////// midwareSystem -> MCS ////////////////////////////////
	mcsNotifyRouter := r.Group("/api/v1/mcs/notify")
	{
		mcsNotifyRouter.POST("/deviceCallRequest", deps.NotifyHandler.DeviceCallRequest) // 仅叫料设备有该接口
		mcsNotifyRouter.POST("/deviceStatusChange", deps.NotifyHandler.DeviceStatusChange)
		mcsNotifyRouter.POST("/deviceTaskCallback", deps.NotifyHandler.DeviceTaskCallback)
		mcsNotifyRouter.POST("/deviceHeartbeat", deps.NotifyHandler.DeviceHeartbeat)
		mcsNotifyRouter.POST("/midwareHeartbeat", deps.NotifyHandler.MidwareHeartbeat)
		//mcsNotifyRouter.POST("/materialTypeSelection", notify.MaterialTypeSelection)

		mcsNotifyRouter.POST("/leaveRepairArea", deps.NotifyHandler.LeaveRepairArea)   // 离开人工维修区确认
		mcsNotifyRouter.POST("/deviceAutoOnline", deps.NotifyHandler.DeviceAutoOnline) // roller自动切在线

	}

	manualRouter := r.Group("/api/v1/mcs/manual")
	{
		manualRouter.POST("/taskRecover", deps.ManualHandler.TaskRecover)
		manualRouter.POST("/taskNextStationChange", deps.ManualHandler.TaskNextStationChange) // roller特有，人工输入下一工站类型
	}

	r.POST("/api/v1/mcs/plc/autoTaskAbort", deps.PlcHandler.AutoTaskAbort) // lifter特有，任务中断

	//////////////////////////////////// webui ////////////////////////////////
	webui := r.Group("/api/v1/webUI")
	webui.POST("/auth/login", httpresp.Handle(deps.AuthHandler.Login))

	authed := webui.Group("")
	authed.Use(middleware.RequireAuth(deps.AuthService), middleware.AuditWebUIMutation(deps.AuthService))
	{
		authRouter := authed.Group("/auth")
		{
			authRouter.GET("/profile", httpresp.Handle(deps.AuthHandler.Profile))
			authRouter.POST("/logout", httpresp.Handle(deps.AuthHandler.Logout))
			authRouter.POST("/changePassword", httpresp.Handle(deps.AuthHandler.ChangePassword))
		}

		userRouter := authed.Group("/user")
		userRouter.Use(middleware.RequireAnyRole(webauth.RoleAdmin))
		{
			userRouter.GET("/list", httpresp.Handle(deps.AuthHandler.ListUsers))
			userRouter.POST("/create", httpresp.Handle(deps.AuthHandler.CreateUser))
			userRouter.POST("/disable", httpresp.Handle(deps.AuthHandler.DisableUser))
			userRouter.POST("/enable", httpresp.Handle(deps.AuthHandler.EnableUser))
			userRouter.POST("/resetPassword", httpresp.Handle(deps.AuthHandler.ResetPassword))
		}

		deviceRouter := authed.Group("/device")
		{
			deviceController := deps.DeviceController
			deviceRouter.GET("/getRollerList", httpresp.Handle(deviceController.GetRollerList))
			deviceRouter.GET("/getBufferList", httpresp.Handle(deviceController.GetBufferList))
			deviceRouter.GET("/getFALocation", httpresp.Handle(deviceController.GetFALocation))
			deviceRouter.GET("/getLiferList", httpresp.Handle(deviceController.GetLifterList))

			deviceWrite := deviceRouter.Group("")
			deviceWrite.Use(middleware.RequireAnyRole(webauth.RoleAdmin))
			deviceWrite.POST("/updateRollerList", httpresp.Handle(deviceController.UpdateRollerList))
			deviceWrite.POST("/updateRollerIPOrLocation", httpresp.Handle(deviceController.UpdateRollerIPOrLocation))
			deviceWrite.POST("/updateRollerLimit", httpresp.Handle(deviceController.UpdateRollerLimit))
			deviceWrite.POST("/updateRollerProductType", httpresp.Handle(deviceController.UpdateRollerProductType))
			deviceWrite.POST("/updateBufferList", httpresp.Handle(deviceController.UpdateBufferList))
			deviceWrite.POST("/updateBufferIpOrLocation", httpresp.Handle(deviceController.UpdateBufferIPOrLocation))
			deviceWrite.POST("/updateFALocation", httpresp.Handle(deviceController.UpdateFALocation))
			deviceWrite.POST("/updateLifterList", httpresp.Handle(deviceController.UpdateLifterList))
			deviceWrite.POST("/updateLifterIpOrLocation", httpresp.Handle(deviceController.UpdateLifterIPAndLocation))
		}

		taskRouter := authed.Group("/task")
		{
			taskRouter.POST("/getMainTaskList", httpresp.Handle(deps.TaskHandler.GetMainTaskList))
			taskRouter.GET("/getTimeLimit", httpresp.Handle(deps.TaskHandler.GetTimeLimit))

			taskWrite := taskRouter.Group("")
			taskWrite.Use(middleware.RequireAnyRole(webauth.RoleOperator, webauth.RoleAdmin))
			taskWrite.POST("/resetMainTaskList", httpresp.Handle(deps.TaskHandler.ResetMainTask))
			taskWrite.POST("/updateTimeLimit", httpresp.Handle(deps.TaskHandler.UpdateTimeLimit))
		}

		alarmRouter := authed.Group("/alarm")
		{
			alarmRouter.GET("/getAlarmList", httpresp.Handle(deps.AlarmController.GetAlarmList))
			alarmRouter.GET("/getActiveAlarmList", httpresp.Handle(deps.AlarmController.GetActiveAlarmList))
		}
	}

	if err := r.Run(utils.HTTPPort); err != nil {
		panic("Init Router Failure...")
	}
}
