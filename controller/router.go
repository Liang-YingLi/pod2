package controller

import (
	aV1 "pod2/controller/webui/alarm/v1"
	dV1 "pod2/controller/webui/device/v1"
	tV1 "pod2/controller/webui/task/v1"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/handler/midwaresystemtomcs/manual"
	"pod2/handler/midwaresystemtomcs/notify"
	"pod2/handler/midwaresystemtomcs/plc"
	"pod2/handler/v1/rcs"
	"pod2/middleware"
	adImpl "pod2/service/webui/alarm/dao/v1/impl"
	aImpl "pod2/service/webui/alarm/impl"
	ddImpl "pod2/service/webui/device/dao/v1/impl"
	dImpl "pod2/service/webui/device/service/v1/impl"
	tdImpl "pod2/service/webui/task/dao/v1/impl"
	tImpl "pod2/service/webui/task/impl"
	"pod2/utils"

	"github.com/gin-gonic/gin"
)

func InitRouter() {
	gin.SetMode(utils.AppMode)
	r := gin.Default()
	r.Use(middleware.ToMcsRequestLog())

	//////////////////////////////// 接收到RCS通知的AGV状态 ////////////////////////////////
	rcsRouter := r.Group("/api/v1/mcs/agv")
	{
		rcsRouter.POST("/agvCallbackService/agvCallback", rcs.AgvCallback) // agvCallback 通知AGV任务状态agvArrived、Finished等
		rcsRouter.POST("/agvCallbackService/agvIdle", rcs.AgvIdleSchedule) // agvCallback 通知AGV任务状态agvArrived、Finished等
	}

	//////////////////////////////// midwareSystem -> MCS ////////////////////////////////
	mcsNotifyRouter := r.Group("/api/v1/mcs/notify")
	{
		mcsNotifyRouter.POST("/deviceCallRequest", notify.DeviceCallRequest) // 仅叫料设备有该接口
		mcsNotifyRouter.POST("/deviceStatusChange", notify.DeviceStatusChange)
		mcsNotifyRouter.POST("/deviceTaskCallback", notify.DeviceTaskCallback)
		mcsNotifyRouter.POST("/deviceHeartbeat", notify.DeviceHeartbeat)
		mcsNotifyRouter.POST("/midwareHeartbeat", notify.MidwareHeartbeat)
		mcsNotifyRouter.POST("/deviceWarningAlarm", notify.DeviceWarningAlarm)

		//mcsNotifyRouter.POST("/materialTypeSelection", notify.MaterialTypeSelection)

		mcsNotifyRouter.POST("/leaveRepairArea", notify.LeaveRepairArea)   // 离开人工维修区确认
		mcsNotifyRouter.POST("/deviceAutoOnline", notify.DeviceAutoOnline) // roller自动切在线

	}

	manualRouter := r.Group("/api/v1/mcs/manual")
	{
		manualRouter.POST("/taskRecover", manual.TaskRecover)
		manualRouter.POST("/taskNextStationChange", manual.TaskNextStationChange) // roller特有，人工输入下一工站类型
	}

	r.POST("/api/v1/mcs/plc/autoTaskAbort", plc.AutoTaskAbort) // lifter特有，任务中断

	//////////////////////////////////// webui ////////////////////////////////
	deviceRouter := r.Group("/api/v1/webUI/device")
	{
		deviceDao := ddImpl.NewDaoImpl(basedao.NewRollerDao().DB)
		deviceServiceImpl := dImpl.NewDeviceServiceImpl(deviceDao)
		deviceController := dV1.NewDeviceController(deviceServiceImpl)
		{
			deviceRouter.GET("/getRollerList", deviceController.GetRollerList)
			deviceRouter.POST("/updateRollerList", deviceController.UpdateRollerList)
			//deviceRouter.POST("/updateRollerLocation", deviceController.UpdateRollerLocation)
			//deviceRouter.POST("/UpdateRollerIp", deviceController.UpdateRollerIP)
			deviceRouter.POST("/updateRollerIPOrLocation", deviceController.UpdateRollerIPOrLocation)
			deviceRouter.POST("/updateRollerLimit", deviceController.UpdateRollerLimit)
			deviceRouter.POST("/updateRollerProductType", deviceController.UpdateRollerProductType)

			deviceRouter.GET("/getBufferList", deviceController.GetBufferList)
			deviceRouter.POST("/updateBufferList", deviceController.UpdateBufferList)
			deviceRouter.POST("/updateBufferIpOrLocation", deviceController.UpdateBufferIPOrLocation)

			deviceRouter.GET("/getFALocation", deviceController.GetFALocation)
			deviceRouter.POST("/updateFALocation", deviceController.UpdateFALocation)

			deviceRouter.GET("/getLiferList", deviceController.GetLifterList)
			deviceRouter.POST("/updateLifterList", deviceController.UpdateLifterList)
			deviceRouter.POST("/updateLifterIpOrLocation", deviceController.UpdateLifterIPAndLocation)
		}
	}

	taskRouter := r.Group("/api/v1/webUI/task")
	{
		taskDao := tdImpl.NewDaoImpl(taskdao.NewMaintaskdao().DB)
		taskServiceImpl := tImpl.NewTaskServiceImpl(taskDao)
		taskController := tV1.NewTaskController(taskServiceImpl)
		{
			taskRouter.POST("/getMainTaskList", taskController.GetMainTaskList)
			taskRouter.POST("/resetMainTaskList", taskController.ResetMainTask)
			taskRouter.GET("/getTimeLimit", taskController.GetTimeLimit)
			taskRouter.POST("/updateTimeLimit", taskController.UpdateTimeLimit)
		}
	}

	alarmRouter := r.Group("/api/v1/webUI/alarm")
	{
		alarmDao := adImpl.NewDaoImpl(basedao.NewDeviceWarningAlarmDao().DB)
		alarmServiceImpl := aImpl.NewAlarmServiceImpl(alarmDao)
		alarmController := aV1.NewAlarmController(alarmServiceImpl)
		{
			alarmRouter.GET("/getAlarmList", alarmController.GetAlarmList)
		}
	}

	if err := r.Run(utils.HTTPPort); err != nil {
		panic("Init Router Failure...")
	}
}
