package global

import (
	"time"

	"pod2/taskstatus"
)

const (
	// Task lifecycle status values are defined once in the taskstatus package.
	// These aliases keep existing call sites/tests compatible while the state
	// machine becomes the only code allowed to write the status fields.
	FailCreateSubTasks               = taskstatus.FailCreateSubTasks
	MainTaskDemandCancel             = taskstatus.MainTaskDemandCancel
	DemandChangeAndFloorsMismatching = taskstatus.DemandChangeAndFloorsMismatching
	LifterTwoFloorTaskInterrupt      = taskstatus.LifterTwoFloorTaskInterrupt
	AgvArrivedButDeviceOffline       = taskstatus.AgvArrivedButDeviceOffline
	DockingTimeOut                   = taskstatus.DockingTimeOut
	MainTaskFrontCancel              = taskstatus.MainTaskFrontCancel

	Raw                = taskstatus.Raw
	AgvDispatched      = taskstatus.AgvDispatched
	AgvMoving          = taskstatus.AgvMoving
	AgvArrived         = taskstatus.AgvArrived
	Docking            = taskstatus.Docking
	DockingCompleted   = taskstatus.DockingCompleted
	AgvContinue        = taskstatus.AgvContinue
	MainTaskFinished   = taskstatus.MainTaskFinished
	AgvMovingToRepair  = taskstatus.AgvMovingToRepair
	AgvArrivedInRepair = taskstatus.AgvArrivedInRepair
	MaintaskRCSCancel  = taskstatus.MaintaskRCSCancel
	Failed             = taskstatus.Failed

	DeviceTaskStatus4Ready    = taskstatus.DeviceTaskStatus4Ready
	DeviceTaskStatus4Finished = taskstatus.DeviceTaskStatus4Finished

	// RCS任务模版
	Feeding        = "Give"   // 上料
	UnFeeding      = "Down"   // 下料
	TestNgTaskDown = "DownNg" // Buffer下测试NG的物料任务
	IdleMove       = "IdleMove"

	LoadTypeUp   = "2" //料口装载类型:上料口
	LoadTypeDown = "1" //料口装载类型:下料口

	Buffer = "Buffer" //设备类型 Buffer
	Lifter = "Lifter" //设备类型 Lifter
	Roller = "Roller" //设备类型 Roller
	Agv    = "Agv"    // 设备类型

	// 设备能不能使用(掉线之类的问题)
	ON  = 1  // 设备启用状态类型  1:能用
	OFF = -1 // 设备启用状态类型 -1:不能用

	// (设备正常，暂时不参与呼叫任务)
	LOCK   = 1  //设备上锁: 1:上锁
	UNLOCK = -1 //设备上锁: -1:未锁

	UNCALL = -1 // 设备任务状态: -1:不呼叫
	CALL   = 1  // 设备任务状态: 1:呼叫任务
	NGCall = 2  // 设备任务状态: 2:NG物料呼叫任务

	TestNg   = "TestNg"   // 测试NG物料
	TestOk   = "TestOk"   // 测试OK物料
	WaitTest = "WaitTest" // 等待测试
	TestNone = "None"     // 无测试物料

	MaterialNone    = "None" //无测试物料
	MaterialVulcan  = "Vulcan"
	MaterialUmbriel = "Umbriel"

	RollerFinishStatus4None    = "none"
	RollerFinishStatus4Docking = "docking"
	RollerFinishStatus4Finish  = "finish"

	PriorityOne   = 1 //任务优先级: 1(普通)
	PriorityTwo   = 2 //任务优先级: 2(重要)
	PriorityThree = 3 //任务优先级: 3(人工)

	Waiting        = "Waiting"        //Worker状态: 空闲中
	Working        = "Working"        //Worker状态: 工作中
	RollerAbnormal = "RollerAbnormal" //Worker状态: 异常

	Delete   = 1  //是否删除标志: 删除
	Undelete = -1 //是否删除标志: 未删除

	Online  = 1 //在线状态: 在线
	Offline = 2 //在线状态: 离线

	InitPortFloor = -1 //初始的PortFloor的值为-1 表示还没有分配，暂时不知道是哪一层有被分配

	InitRepeatCount = 0 // 初始子任务重发次数为0
	RepeatCount     = 2 //子任务重发次数: 默认5次

)

var (
	HTTPTimeOut = 7 * time.Second // 发送外部服务的超时时间，如roller、buffer、lifter的midware

	AgvForStayPointA = []string{
		"2194",
		"2195",
		"2196",
		"2197",
		"2198",
		"2199",
	}
	AgvForStayPointC = []string{
		"2203",
		"2204",
		"2205",
		"2206",
		"2207",
		"2208",
	}

	StatusMsg = map[string]string{
		MainTaskFinished:                 "任务完成（任务完成）",
		FailCreateSubTasks:               "[11] 重发六次后,更新主任务状态为子任务创建失败!",
		MainTaskDemandCancel:             "[20] 抵达料口前，检查到执行层的需求已经被取消了，停止吐片，取消任务",
		DemandChangeAndFloorsMismatching: "[21] 抵达设备时，检查料口需求已经改变，且roller无合适floor用于上下料，取消任务!",
		LifterTwoFloorTaskInterrupt:      "[22] 针对lifter双层任务的中断，但其实也算任务完成",
		AgvArrivedButDeviceOffline:       "[23] 抵达设备时，检查设备离线，取消任务",
	}

	MainTaskDoingTaskStatus = []string{ // 以下状态时，料口port不能生成任务
		// 主任务正在进行任务的状态
		Raw,
		AgvDispatched,
		AgvMoving,
		AgvArrived,
		Docking,
		DockingCompleted,
		AgvContinue,

		AgvMovingToRepair,
		AgvArrivedInRepair,
	}

	MainTaskAbnormalTaskStatus = []string{ // 用于自动任务取消
		//FailCreateSubTasks, 得单独放失败原因
		MainTaskDemandCancel,
		DemandChangeAndFloorsMismatching,
		AgvArrivedButDeviceOffline,
	}
)

// 输出错误信息的函数
func GetStatusMsg(code string) string {
	return StatusMsg[code]
}
