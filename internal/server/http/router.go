package httpapi

import (
	"pod2/internal/pkg/httpresp"
	"pod2/internal/server/http/callback/midwaresystemtomcs/manual"
	"pod2/internal/server/http/callback/midwaresystemtomcs/notify"
	"pod2/internal/server/http/callback/midwaresystemtomcs/plc"
	"pod2/internal/server/http/callback/v1/rcs"
	aV1 "pod2/internal/server/http/webui/alarm/v1"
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
	RcsHandler       *rcs.Handler
	NotifyHandler    *notify.Handler
	ManualHandler    *manual.Handler
	PlcHandler       *plc.Handler
}

func InitRouter(deps RouterDeps) {
	gin.SetMode(utils.AppMode)
	r := gin.Default()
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
		mcsNotifyRouter.POST("/deviceWarningAlarm", deps.NotifyHandler.DeviceWarningAlarm)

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
	deviceRouter := r.Group("/api/v1/webUI/device")
	{
		deviceController := deps.DeviceController
		{
			deviceRouter.GET("/getRollerList", httpresp.Handle(deviceController.GetRollerList))
			deviceRouter.POST("/updateRollerList", httpresp.Handle(deviceController.UpdateRollerList))
			//deviceRouter.POST("/updateRollerLocation", deviceController.UpdateRollerLocation)
			//deviceRouter.POST("/UpdateRollerIp", deviceController.UpdateRollerIP)
			deviceRouter.POST("/updateRollerIPOrLocation", httpresp.Handle(deviceController.UpdateRollerIPOrLocation))
			deviceRouter.POST("/updateRollerLimit", httpresp.Handle(deviceController.UpdateRollerLimit))
			deviceRouter.POST("/updateRollerProductType", httpresp.Handle(deviceController.UpdateRollerProductType))

			deviceRouter.GET("/getBufferList", httpresp.Handle(deviceController.GetBufferList))
			deviceRouter.POST("/updateBufferList", httpresp.Handle(deviceController.UpdateBufferList))
			deviceRouter.POST("/updateBufferIpOrLocation", httpresp.Handle(deviceController.UpdateBufferIPOrLocation))

			deviceRouter.GET("/getFALocation", httpresp.Handle(deviceController.GetFALocation))
			deviceRouter.POST("/updateFALocation", httpresp.Handle(deviceController.UpdateFALocation))

			deviceRouter.GET("/getLiferList", httpresp.Handle(deviceController.GetLifterList))
			deviceRouter.POST("/updateLifterList", httpresp.Handle(deviceController.UpdateLifterList))
			deviceRouter.POST("/updateLifterIpOrLocation", httpresp.Handle(deviceController.UpdateLifterIPAndLocation))
		}
	}

	taskRouter := r.Group("/api/v1/webUI/task")
	{
		{
			taskRouter.POST("/getMainTaskList", httpresp.Handle(deps.TaskHandler.GetMainTaskList))
			taskRouter.POST("/resetMainTaskList", httpresp.Handle(deps.TaskHandler.ResetMainTask))
			taskRouter.GET("/getTimeLimit", httpresp.Handle(deps.TaskHandler.GetTimeLimit))
			taskRouter.POST("/updateTimeLimit", httpresp.Handle(deps.TaskHandler.UpdateTimeLimit))
		}
	}

	alarmRouter := r.Group("/api/v1/webUI/alarm")
	{
		{
			alarmRouter.GET("/getAlarmList", httpresp.Handle(deps.AlarmController.GetAlarmList))
		}
	}

	if err := r.Run(utils.HTTPPort); err != nil {
		panic("Init Router Failure...")
	}
}
