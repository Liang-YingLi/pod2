package taskfsm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"pod2/db/model/taskmodel"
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

// Transition is one edge in a machine. The same (From, Event) pair may only
// appear once in a machine.
type Transition struct {
	From  string
	Event Event
	To    string
}

// Machine describes all legal lifecycle transitions of one task table.
type Machine struct {
	Entity      string
	Table       string
	IDField     string
	StatusField string
	Initial     string
	States      []string
	Transitions []Transition
	lookup      map[string]string
}

func newMachine(entity, table, idField, statusField, initial string, states []string) *Machine {
	m := &Machine{
		Entity:      entity,
		Table:       table,
		IDField:     idField,
		StatusField: statusField,
		Initial:     initial,
		States:      states,
		lookup:      map[string]string{},
	}
	return m
}

func (m *Machine) add(event Event, to string, from ...string) {
	for _, f := range from {
		m.Transitions = append(m.Transitions, Transition{From: f, Event: event, To: to})
		m.lookup[f+"\x00"+string(event)] = to
	}
}

// Next returns the target state for from+event, if the transition exists.
func (m *Machine) Next(from string, event Event) (string, bool) {
	to, ok := m.lookup[from+"\x00"+string(event)]
	return to, ok
}

func allExcept(states []string, excluded ...string) []string {
	skip := make(map[string]bool, len(excluded))
	for _, e := range excluded {
		skip[e] = true
	}
	out := make([]string, 0, len(states))
	for _, s := range states {
		if !skip[s] {
			out = append(out, s)
		}
	}
	return out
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
	"", // legacy status written by the removed SyncAgvTaskStatus path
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

func buildMainMachine() *Machine {
	m := newMachine("main_task", "main_task", "main_task_id", "status", taskstatus.Raw, mainStates)
	m.add(EvDispatch, taskstatus.AgvDispatched, taskstatus.Raw)
	m.add(EvDispatchRollback, taskstatus.Raw, taskstatus.AgvDispatched)
	m.add(EvSubtasksGenerated, taskstatus.AgvMoving, taskstatus.AgvDispatched)
	m.add(EvSubtaskCreateFailed, taskstatus.FailCreateSubTasks, taskstatus.AgvDispatched, taskstatus.AgvArrived)
	m.add(EvSubtaskCreateFailedResolved, taskstatus.Failed, taskstatus.FailCreateSubTasks)
	m.add(EvDispatchTimeout, taskstatus.Failed, taskstatus.Raw, taskstatus.AgvDispatched)
	m.add(EvAgvArrived, taskstatus.AgvArrived, taskstatus.AgvMoving)
	// The timeout branch in AutoTaskCancel is intentionally last-writer-wins in
	// the existing system: a concurrent AGV arrival accepted before timeout
	// handling finishes is still overwritten to Failed. Preserve that
	// observable behavior (covered by the regression race tests).
	m.add(EvAgvMovingTimeout, taskstatus.Failed, allExcept(mainStates)...)
	m.add(EvRcsTaskCancelled, taskstatus.MaintaskRCSCancel,
		allExcept(mainStates, taskstatus.Failed, taskstatus.MainTaskFinished, taskstatus.MaintaskRCSCancel, taskstatus.MainTaskFrontCancel)...)
	m.add(EvFrontEndCancel, taskstatus.MainTaskFrontCancel,
		allExcept(mainStates, taskstatus.Docking, taskstatus.MainTaskFrontCancel)...)
	m.add(EvDockingStarted, taskstatus.Docking, taskstatus.AgvArrived)
	m.add(EvDeviceOffline, taskstatus.AgvArrivedButDeviceOffline, taskstatus.AgvArrived)
	m.add(EvDemandMismatch, taskstatus.DemandChangeAndFloorsMismatching, taskstatus.AgvArrived)
	m.add(EvDockingTimeout, taskstatus.DockingTimeOut, taskstatus.AgvArrived, taskstatus.Docking)
	m.add(EvDockingTimeoutRaceFinished, taskstatus.MainTaskFinished, taskstatus.DockingTimeOut)
	m.add(EvDockingCompleted, taskstatus.DockingCompleted, taskstatus.Docking)
	m.add(EvLifterAbortFinished, taskstatus.MainTaskFinished, taskstatus.Docking)
	m.add(EvContinue, taskstatus.AgvContinue, taskstatus.DockingCompleted)
	m.add(EvMoveToRepair, taskstatus.AgvMovingToRepair, taskstatus.DockingCompleted)
	m.add(EvContinueCompleted, taskstatus.MainTaskFinished, taskstatus.AgvContinue)
	m.add(EvArrivedInRepair, taskstatus.AgvArrivedInRepair, taskstatus.AgvMovingToRepair)
	m.add(EvLeaveRepair, taskstatus.AgvContinue, taskstatus.AgvArrivedInRepair)
	m.add(EvAbnormalCleanup, taskstatus.Failed,
		taskstatus.MainTaskDemandCancel,
		taskstatus.DemandChangeAndFloorsMismatching,
		taskstatus.AgvArrivedButDeviceOffline,
	)
	m.add(EvRcsCancelResolvedFailed, taskstatus.Failed, taskstatus.MaintaskRCSCancel)
	m.add(EvRcsCancelRaceFinished, taskstatus.MainTaskFinished, taskstatus.MaintaskRCSCancel)
	m.add(EvManualRecover, taskstatus.Failed, taskstatus.DockingTimeOut)
	m.add(EvCancelCompleted, taskstatus.Failed, taskstatus.MainTaskFrontCancel)
	return m
}

func buildAgvMachine() *Machine {
	m := newMachine("agv_task", "agv_task", "agv_task_id", "task_status", taskstatus.AgvMoving, agvStates)
	m.add(EvArrivedAtPort, taskstatus.AgvArrived, taskstatus.AgvMoving)
	m.add(EvContinue, taskstatus.AgvContinue, taskstatus.AgvArrived)
	m.add(EvMoveToRepair, taskstatus.AgvMovingToRepair, taskstatus.AgvArrived)
	m.add(EvArrivedInRepair, taskstatus.AgvArrivedInRepair, taskstatus.AgvMovingToRepair)
	m.add(EvLeaveRepair, taskstatus.AgvContinue, taskstatus.AgvArrivedInRepair)
	m.add(EvContinueCompleted, taskstatus.MainTaskFinished, taskstatus.AgvContinue)
	m.add(EvCancelled, taskstatus.Failed, allExcept(agvStates, taskstatus.Failed)...)
	m.add(EvAbortedFinished, taskstatus.MainTaskFinished, allExcept(agvStates, taskstatus.MainTaskFinished)...)
	return m
}

func buildDeviceMachine(entity string) *Machine {
	m := newMachine(entity, entity+"_task", entity+"_task_id", statusField(entity), taskstatus.DeviceTaskStatus4Ready, deviceStates)
	m.add(EvDockingStarted, taskstatus.Docking, taskstatus.DeviceTaskStatus4Ready)
	// Device callbacks are not guarded by the current lifecycle status: a late
	// duplicate callback after Finished/Failed still sets DockingCompleted.
	m.add(EvAllFloorsFinished, taskstatus.DockingCompleted, allExcept(deviceStates)...)
	m.add(EvContinueCompleted, taskstatus.DeviceTaskStatus4Finished, allExcept(deviceStates, taskstatus.DeviceTaskStatus4Finished)...)
	m.add(EvAbortedFinished, taskstatus.DeviceTaskStatus4Finished, allExcept(deviceStates, taskstatus.DeviceTaskStatus4Finished)...)
	m.add(EvCancelled, taskstatus.Failed, allExcept(deviceStates, taskstatus.Failed)...)
	return m
}

func statusField(entity string) string {
	if entity == "tcs" {
		return "port_task_status"
	}
	return "roller_task_status"
}

var (
	mainMachine   = buildMainMachine()
	agvMachine    = buildAgvMachine()
	rollerMachine = buildDeviceMachine("roller")
	tcsMachine    = buildDeviceMachine("tcs")
)

var taskDB *gorm.DB

// Configure installs the database handle used by Fire*. main calls it once
// after db.InitDB, keeping this package independent of initialization side
// effects (and runnable in unit tests).
func Configure(database *gorm.DB) {
	taskDB = database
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

// IsIgnoredNoop reports whether a rejected transition is just an idempotent
// no-op (the entity is already in the terminal state the event would write).
// Other rejected transitions are real failures and must not be treated as
// success by callers.
func IsIgnoredNoop(event Event, from string) bool {
	switch event {
	case EvCancelled:
		return from == taskstatus.Failed
	case EvAbortedFinished, EvContinueCompleted:
		return from == taskstatus.DeviceTaskStatus4Finished
	}
	return false
}

// ApplyMain updates an in-memory task copy after a successful FireMain. It is
// the sanctioned way for a caller to keep local status reads in sync without
// writing the status field directly.
func (r Result) ApplyMain(task *taskmodel.MainTask) {
	if r.Applied {
		task.Status = r.To
	}
}

func (r Result) ApplyAgv(task *taskmodel.AgvTask) {
	if r.Applied {
		task.TaskStatus = r.To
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

func fireTransaction(ctx context.Context, m *Machine, id string, event Event, fields map[string]interface{}) (Result, error) {
	if taskDB == nil {
		return Result{}, errors.New("taskfsm: database is not initialized")
	}
	var result Result
	err := taskDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		result, err = fire(tx, m, id, event, fields)
		return err
	})
	return result, err
}

// fire performs one guarded compare-and-swap transition inside tx.
// It locks the task row, checks the current status, then updates only when the
// old status still matches. It never performs external calls.
func fire(tx *gorm.DB, m *Machine, id string, event Event, fields map[string]interface{}) (Result, error) {
	var current string
	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s = ? FOR UPDATE", m.StatusField, m.Table, m.IDField)
	if err := tx.Raw(query, id).Row().Scan(&current); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Result{Entity: m.Entity, TaskID: id, Event: event}, gorm.ErrRecordNotFound
		}
		return Result{Entity: m.Entity, TaskID: id, Event: event}, err
	}

	to, ok := m.Next(current, event)
	res := Result{Entity: m.Entity, TaskID: id, Event: event, From: current, To: to}
	if !ok {
		res.Ignored = true
		return res, nil
	}

	updates := map[string]interface{}{
		m.StatusField: to,
		"update_time": time.Now(),
	}
	for key, value := range fields {
		if key == m.StatusField {
			continue
		}
		updates[key] = value
	}

	update := tx.Table(m.Table).
		Where(statusWhere(m.IDField, m.StatusField), id, current).
		Updates(updates)
	if update.Error != nil {
		return res, update.Error
	}
	if update.RowsAffected == 0 {
		// The row is locked, so a concurrent writer cannot have changed the
		// status. A zero count here means the transition was a self-transition
		// and update_time has only second precision in MySQL.
		if to == current {
			res.Applied = true
			return res, nil
		}
		res.Conflict = true
		return res, nil
	}
	res.Applied = true
	return res, nil
}

func statusWhere(idField, statusField string) string {
	return fmt.Sprintf("%s = ? AND %s = ?", idField, statusField)
}

func FireMain(ctx context.Context, id string, event Event, fields map[string]interface{}) (Result, error) {
	return fireTransaction(ctx, mainMachine, id, event, fields)
}

func FireAgv(ctx context.Context, id string, event Event, fields map[string]interface{}) (Result, error) {
	return fireTransaction(ctx, agvMachine, id, event, fields)
}

func FireRoller(ctx context.Context, id string, event Event, fields map[string]interface{}) (Result, error) {
	return fireTransaction(ctx, rollerMachine, id, event, fields)
}

func FireTcs(ctx context.Context, id string, event Event, fields map[string]interface{}) (Result, error) {
	return fireTransaction(ctx, tcsMachine, id, event, fields)
}

func FireMainTx(tx *gorm.DB, id string, event Event, fields map[string]interface{}) (Result, error) {
	return fire(tx, mainMachine, id, event, fields)
}

func FireAgvTx(tx *gorm.DB, id string, event Event, fields map[string]interface{}) (Result, error) {
	return fire(tx, agvMachine, id, event, fields)
}

func FireRollerTx(tx *gorm.DB, id string, event Event, fields map[string]interface{}) (Result, error) {
	return fire(tx, rollerMachine, id, event, fields)
}

func FireTcsTx(tx *gorm.DB, id string, event Event, fields map[string]interface{}) (Result, error) {
	return fire(tx, tcsMachine, id, event, fields)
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
