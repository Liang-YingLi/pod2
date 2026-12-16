// Package taskstatus is the single source of truth for task lifecycle status values.
// These values are persisted and exposed over HTTP, so they must never be changed.
package taskstatus

const (
	// Main task status values.
	FailCreateSubTasks               = "11"
	MainTaskDemandCancel             = "20"
	DemandChangeAndFloorsMismatching = "21"
	LifterTwoFloorTaskInterrupt      = "22"
	AgvArrivedButDeviceOffline       = "23"
	DockingTimeOut                   = "24"
	MainTaskFrontCancel              = "frontCancel"

	Raw                = "Raw"
	AgvDispatched      = "Dispatched"
	AgvMoving          = "AgvMoving"
	AgvArrived         = "AgvArrived"
	Docking            = "Docking"
	DockingCompleted   = "DockingCompleted"
	AgvContinue        = "AgvContinue"
	MainTaskFinished   = "Finished"
	AgvMovingToRepair  = "AgvMovingToRepair"
	AgvArrivedInRepair = "AgvArrivedInRepair"
	MaintaskRCSCancel  = "RCSCancel"
	Failed             = "Failed"

	// Subtask status values.
	DeviceTaskStatus4Ready    = "Ready"
	DeviceTaskStatus4Finished = "Finished"
)
