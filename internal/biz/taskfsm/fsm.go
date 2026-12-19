// Package taskfsm 定义主任务、AGV、Roller、TCS 的状态迁移规则。
package taskfsm

import (
	"context"

	"pod2/internal/model/taskmodel"
	"pod2/taskstatus"
)

type Event string

const (
	EvDispatch                    Event = "Dispatch"
	EvDispatchRollback            Event = "DispatchRollback"
	EvSubtasksGenerated           Event = "SubtasksGenerated"
	EvSubtaskCreateFailed         Event = "SubtaskCreateFailed"
	EvSubtaskCreateFailedResolved Event = "SubtaskCreateFailedResolved"
	EvDispatchTimeout             Event = "DispatchTimeout"
	EvAgvArrived                  Event = "AgvArrived"
	EvAgvMovingTimeout            Event = "AgvMovingTimeout"
	EvRcsTaskCancelled            Event = "RcsTaskCancelled"
	EvFrontEndCancel              Event = "FrontEndCancel"
	EvDockingStarted              Event = "DockingStarted"
	EvDeviceOffline               Event = "DeviceOffline"
	EvDemandMismatch              Event = "DemandMismatch"
	EvDockingTimeout              Event = "DockingTimeout"
	EvDockingTimeoutRaceFinished  Event = "DockingTimeoutRaceFinished"
	EvDockingCompleted            Event = "DockingCompleted"
	EvLifterAbortFinished         Event = "LifterAbortFinished"
	EvContinue                    Event = "Continue"
	EvMoveToRepair                Event = "MoveToRepair"
	EvContinueCompleted           Event = "ContinueCompleted"
	EvArrivedInRepair             Event = "ArrivedInRepair"
	EvLeaveRepair                 Event = "LeaveRepair"
	EvAbnormalCleanup             Event = "AbnormalCleanup"
	EvRcsCancelResolvedFailed     Event = "RcsCancelResolvedFailed"
	EvRcsCancelRaceFinished       Event = "RcsCancelRaceFinished"
	EvManualRecover               Event = "ManualRecover"
	EvCancelCompleted             Event = "CancelCompleted"
	EvArrivedAtPort               Event = "ArrivedAtPort"
	EvCancelled                   Event = "Cancelled"
	EvAbortedFinished             Event = "AbortedFinished"
	EvAllFloorsFinished           Event = "AllFloorsFinished"
)

type Entity int

const (
	EntityMain Entity = iota
	EntityAgv
	EntityRoller
	EntityTcs
)

func (e Entity) String() string {
	switch e {
	case EntityMain:
		return "main_task"
	case EntityAgv:
		return "agv_task"
	case EntityRoller:
		return "roller"
	case EntityTcs:
		return "tcs"
	default:
		return ""
	}
}

type Result struct {
	Entity   string
	TaskID   string
	Event    Event
	From     string
	To       string
	Applied  bool
	Ignored  bool
	Conflict bool
}

type StateMachine interface {
	FireMain(ctx context.Context, id string, event Event, fields map[string]interface{}) (Result, error)
	FireAgv(ctx context.Context, id string, event Event, fields map[string]interface{}) (Result, error)
	FireRoller(ctx context.Context, id string, event Event, fields map[string]interface{}) (Result, error)
	FireTcs(ctx context.Context, id string, event Event, fields map[string]interface{}) (Result, error)
}

type transitionRule struct {
	from []string
	to   string
}

var mainStates = []string{
	taskstatus.FailCreateSubTasks,
	taskstatus.MainTaskDemandCancel,
	taskstatus.DemandChangeAndFloorsMismatching,
	taskstatus.LifterTwoFloorTaskInterrupt,
	taskstatus.AgvArrivedButDeviceOffline,
	taskstatus.DockingTimeOut,
	taskstatus.MainTaskFrontCancel,
	taskstatus.Raw,
	taskstatus.AgvDispatched,
	taskstatus.AgvMoving,
	taskstatus.AgvArrived,
	taskstatus.Docking,
	taskstatus.DockingCompleted,
	taskstatus.AgvContinue,
	taskstatus.MainTaskFinished,
	taskstatus.AgvMovingToRepair,
	taskstatus.AgvArrivedInRepair,
	taskstatus.MaintaskRCSCancel,
	taskstatus.Failed,
}

var agvStates = []string{
	"", // 旧数据中可能存在的空状态
	taskstatus.AgvMoving,
	taskstatus.AgvArrived,
	taskstatus.AgvContinue,
	taskstatus.AgvMovingToRepair,
	taskstatus.AgvArrivedInRepair,
	taskstatus.MainTaskFinished,
	taskstatus.Failed,
	taskstatus.DockingCompleted,
}

var deviceStates = []string{
	taskstatus.DeviceTaskStatus4Ready,
	taskstatus.Docking,
	taskstatus.DockingCompleted,
	taskstatus.DeviceTaskStatus4Finished,
	taskstatus.Failed,
}

var (
	mainTransitions = map[Event]transitionRule{
		EvDispatch:                    {from: []string{taskstatus.Raw}, to: taskstatus.AgvDispatched},
		EvDispatchRollback:            {from: []string{taskstatus.AgvDispatched}, to: taskstatus.Raw},
		EvSubtasksGenerated:           {from: []string{taskstatus.AgvDispatched}, to: taskstatus.AgvMoving},
		EvSubtaskCreateFailed:         {from: []string{taskstatus.AgvDispatched, taskstatus.AgvArrived}, to: taskstatus.FailCreateSubTasks},
		EvSubtaskCreateFailedResolved: {from: []string{taskstatus.FailCreateSubTasks}, to: taskstatus.Failed},
		EvDispatchTimeout:             {from: []string{taskstatus.Raw, taskstatus.AgvDispatched}, to: taskstatus.Failed},
		EvAgvArrived:                  {from: []string{taskstatus.AgvMoving}, to: taskstatus.AgvArrived},
		EvAgvMovingTimeout:            {from: []string{taskstatus.AgvMoving}, to: taskstatus.Failed},
		EvRcsTaskCancelled: {
			from: statesExcept(mainStates, taskstatus.Failed, taskstatus.MainTaskFinished, taskstatus.MaintaskRCSCancel, taskstatus.MainTaskFrontCancel),
			to:   taskstatus.MaintaskRCSCancel,
		},
		EvFrontEndCancel: {
			from: statesExcept(mainStates, taskstatus.Docking, taskstatus.MainTaskFrontCancel),
			to:   taskstatus.MainTaskFrontCancel,
		},
		EvDockingStarted:             {from: []string{taskstatus.AgvArrived}, to: taskstatus.Docking},
		EvDeviceOffline:              {from: []string{taskstatus.AgvArrived}, to: taskstatus.AgvArrivedButDeviceOffline},
		EvDemandMismatch:             {from: []string{taskstatus.AgvArrived}, to: taskstatus.DemandChangeAndFloorsMismatching},
		EvDockingTimeout:             {from: []string{taskstatus.AgvArrived, taskstatus.Docking}, to: taskstatus.DockingTimeOut},
		EvDockingTimeoutRaceFinished: {from: []string{taskstatus.DockingTimeOut}, to: taskstatus.MainTaskFinished},
		EvDockingCompleted:           {from: []string{taskstatus.Docking}, to: taskstatus.DockingCompleted},
		EvLifterAbortFinished:        {from: []string{taskstatus.Docking}, to: taskstatus.MainTaskFinished},
		EvContinue:                   {from: []string{taskstatus.DockingCompleted}, to: taskstatus.AgvContinue},
		EvMoveToRepair:               {from: []string{taskstatus.DockingCompleted}, to: taskstatus.AgvMovingToRepair},
		EvContinueCompleted:          {from: []string{taskstatus.AgvContinue}, to: taskstatus.MainTaskFinished},
		EvArrivedInRepair:            {from: []string{taskstatus.AgvMovingToRepair}, to: taskstatus.AgvArrivedInRepair},
		EvLeaveRepair:                {from: []string{taskstatus.AgvArrivedInRepair}, to: taskstatus.AgvContinue},
		EvAbnormalCleanup: {
			from: []string{taskstatus.MainTaskDemandCancel, taskstatus.DemandChangeAndFloorsMismatching, taskstatus.AgvArrivedButDeviceOffline},
			to:   taskstatus.Failed,
		},
		EvRcsCancelResolvedFailed: {from: []string{taskstatus.MaintaskRCSCancel}, to: taskstatus.Failed},
		EvRcsCancelRaceFinished:   {from: []string{taskstatus.MaintaskRCSCancel}, to: taskstatus.MainTaskFinished},
		EvManualRecover:           {from: []string{taskstatus.DockingTimeOut}, to: taskstatus.Failed},
		EvCancelCompleted:         {from: []string{taskstatus.MainTaskFrontCancel}, to: taskstatus.Failed},
	}

	agvTransitions = map[Event]transitionRule{
		EvArrivedAtPort:     {from: []string{taskstatus.AgvMoving}, to: taskstatus.AgvArrived},
		EvContinue:          {from: []string{taskstatus.AgvArrived}, to: taskstatus.AgvContinue},
		EvMoveToRepair:      {from: []string{taskstatus.AgvArrived}, to: taskstatus.AgvMovingToRepair},
		EvArrivedInRepair:   {from: []string{taskstatus.AgvMovingToRepair}, to: taskstatus.AgvArrivedInRepair},
		EvLeaveRepair:       {from: []string{taskstatus.AgvArrivedInRepair}, to: taskstatus.AgvContinue},
		EvContinueCompleted: {from: []string{taskstatus.AgvContinue}, to: taskstatus.MainTaskFinished},
		EvCancelled:         {from: statesExcept(agvStates, taskstatus.Failed), to: taskstatus.Failed},
		EvAbortedFinished:   {from: statesExcept(agvStates, taskstatus.MainTaskFinished), to: taskstatus.MainTaskFinished},
	}

	deviceTransitions = map[Event]transitionRule{
		EvDockingStarted:    {from: []string{taskstatus.DeviceTaskStatus4Ready}, to: taskstatus.Docking},
		EvAllFloorsFinished: {from: []string{taskstatus.DeviceTaskStatus4Ready, taskstatus.Docking}, to: taskstatus.DockingCompleted},
		EvContinueCompleted: {from: statesExcept(deviceStates, taskstatus.DeviceTaskStatus4Finished), to: taskstatus.DeviceTaskStatus4Finished},
		EvAbortedFinished:   {from: statesExcept(deviceStates, taskstatus.DeviceTaskStatus4Finished), to: taskstatus.DeviceTaskStatus4Finished},
		EvCancelled:         {from: statesExcept(deviceStates, taskstatus.Failed), to: taskstatus.Failed},
	}

	transitionTables = map[Entity]map[Event]transitionRule{
		EntityMain:   mainTransitions,
		EntityAgv:    agvTransitions,
		EntityRoller: deviceTransitions,
		EntityTcs:    deviceTransitions,
	}

	// 任务已经处于这些事件的终态时，重复事件按成功处理。
	ignoredNoopTargets = map[Event]string{
		EvCancelled:         taskstatus.Failed,
		EvAbortedFinished:   taskstatus.DeviceTaskStatus4Finished,
		EvContinueCompleted: taskstatus.DeviceTaskStatus4Finished,
	}
)

func statesExcept(states []string, excluded ...string) []string {
	skip := make(map[string]bool, len(excluded))
	for _, state := range excluded {
		skip[state] = true
	}
	result := make([]string, 0, len(states))
	for _, state := range states {
		if !skip[state] {
			result = append(result, state)
		}
	}
	return result
}

// Next 查询某个状态下收到事件后的目标状态。
func Next(entity Entity, from string, event Event) (string, bool) {
	rule, ok := transitionTables[entity][event]
	if !ok {
		return "", false
	}
	for _, state := range rule.from {
		if state == from {
			return rule.to, true
		}
	}
	return "", false
}

// IsIgnoredNoop 判断被拒绝的迁移是否属于幂等空操作（任务已经处于终态）。
func IsIgnoredNoop(event Event, from string) bool {
	target, ok := ignoredNoopTargets[event]
	return ok && from == target
}

// AcceptsDeviceDocking 判断主任务是否仍允许设备完成对接。
func AcceptsDeviceDocking(mainStatus string) bool {
	return mainStatus == taskstatus.AgvArrived || mainStatus == taskstatus.Docking
}

// Succeeded 表示迁移已经生效，或重复事件命中了终态空操作。
func (r Result) Succeeded(event Event) bool {
	return r.Applied || (r.Ignored && IsIgnoredNoop(event, r.From))
}

func (r Result) ApplyMain(task *taskmodel.MainTask) {
	if r.Applied {
		task.Status = r.To
	}
}

func (r Result) ApplyRoller(task *taskmodel.RollerTask) {
	if r.Applied {
		task.RollerTaskStatus = r.To
	}
}

func (r Result) ApplyTcs(task *taskmodel.TcsTask) {
	if r.Applied {
		task.PortTaskStatus = r.To
	}
}

func NewMainTask(task taskmodel.MainTask) taskmodel.MainTask {
	task.Status = taskstatus.Raw
	return task
}

func NewAgvTask(task taskmodel.AgvTask) taskmodel.AgvTask {
	task.TaskStatus = taskstatus.AgvMoving
	return task
}

func NewRollerTask(task taskmodel.RollerTask) taskmodel.RollerTask {
	task.RollerTaskStatus = taskstatus.DeviceTaskStatus4Ready
	return task
}

func NewTcsTask(task taskmodel.TcsTask) taskmodel.TcsTask {
	task.PortTaskStatus = taskstatus.DeviceTaskStatus4Ready
	task.TaskStatus = "-1"
	return task
}
