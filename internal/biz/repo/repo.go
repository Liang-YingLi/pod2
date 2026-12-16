// Package repo defines the persistence ports used by the business layer.
package repo

import (
	"context"
	"time"

	"pod2/internal/model/basemodel"
	"pod2/internal/model/redismodel"
	"pod2/internal/model/taskmodel"
)

type AgvRepo interface {
	GetAllAgv() ([]basemodel.Agv, error)
	GetAllAgvID() ([]string, error)
	GetAllEnableAgv() ([]basemodel.Agv, error)
	GetAgvByAgvID(AgvID string) (basemodel.Agv, error)
	GetAgvByAgvIP(AgvIP string) (basemodel.Agv, error)
	UpdateAgvStatus(agvObj basemodel.Agv) error
	UpdateAgvLock(agvObj map[string]interface{}) error
	UpdateAllAgvPositions(newPosition string) error
}

type AgvIdleScheduleTaskRepo interface {
	GetByAgvTaskID(agvTaskID string) (taskmodel.AgvIdleScheduleTask, error)
	GetByAgvCodeAndTaskStatus(agvCode string, taskStatus string) (taskmodel.AgvIdleScheduleTask, error)
	Create(agvIdleScheduleTask taskmodel.AgvIdleScheduleTask) error
	DeleteByAgvTaskID(agvTaskID string) error
	UpdateByAgvTaskID(agvIdleScheduleTask taskmodel.AgvIdleScheduleTask) error
}

type AgvTaskRepo interface {
	CreateAgvTask(agvTask taskmodel.AgvTask) error
	GetAgvTasksByUpdateTime(data time.Time) ([]taskmodel.AgvTask, error)
	GetAgvTaskByTaskCode(taskCode string) (taskmodel.AgvTask, error)
	GetAgvTaskByMainTaskID(MainTaskID string) (taskmodel.AgvTask, error)
	GetAgvTaskByAgvCode(agvCode string) ([]taskmodel.AgvTask, error)
	GetAgvTaskByAgvCodeAndTaskStatus(agvCode string, taskStatus string) (taskmodel.AgvTask, error)
	UpdateAgvTaskTODB(agvTask taskmodel.AgvTask) error
}

type AlarmInfoRepo interface {
	GetAllAlarmInfo() ([]basemodel.AlarmInfo, error)
	GetAlarmInfoByCodeAndType(alarmCode, alarmType, deviceType string) (basemodel.AlarmInfo, error)
	GetAlarmInfoByID(id uint) (basemodel.AlarmInfo, error)
	CreateAlarmInfo(alarm basemodel.AlarmInfo) (basemodel.AlarmInfo, error)
	UpdateAlarmInfo(alarm basemodel.AlarmInfo) error
	SoftDeleteAlarmInfo(id uint) error
}

type BufferRepo interface {
	GetAllBuffer() ([]basemodel.Buffer, error)
	GetAllBufferID() ([]string, error)
	GetBufferByBufferID(bufferID string) (basemodel.Buffer, error)
	UpdateBufferStatus(b basemodel.Buffer) error
	GetBufferIPByBufferID(BufferID string) (string, error)
}

type BufferStatusRepo interface {
	CreateBufferStatus(bufferStatus basemodel.BufferStatus) error
	ExistBufferStatusByDeviceID(DeviceID string) error
	UpdateBufferStatusToDB(bufferStatus basemodel.BufferStatus) error
	GetByDeviceID(DeviceID string) (basemodel.BufferStatus, error)
}

type DeviceRepo interface {
	GetAllDevice() ([]basemodel.Device, error)
	GetDeviceByDeviceID(DeviceID string) (basemodel.Device, error)
	GetDeviceByBindIP(BindIP string) (basemodel.Device, error)
	UpdateDeviceStatus(d basemodel.Device) error
	IsIPAlreadyUsed(ip string) (bool, error)
	IsLocationAlreadyUsed(location string) (bool, error)
}

type DeviceWarningAlarmRepo interface {
	GetAllAlarms() ([]basemodel.DeviceWarningAlarm, error)
	Create(alarm basemodel.DeviceWarningAlarm) error
	Update(alarm basemodel.DeviceWarningAlarm) error
	AddOrNot(alarm basemodel.DeviceWarningAlarm) error
	GetByDeviceTypeAndID(deviceType string, deviceID string) (*basemodel.DeviceWarningAlarm, error)
	GetAllByDeviceTypeAndID(deviceType string, deviceID string) ([]basemodel.DeviceWarningAlarm, error)
	GetAllByDeviceTypeAndIDAndOther(
		deviceType string, deviceID string, fieldName string, fieldValue interface{}) ([]basemodel.DeviceWarningAlarm, error)
	UpdateAlarm(sqlQuery string, args ...interface{}) error
	UpdateWriteWarningCode1ByID(id uint, writeWarningCode1 string) error
	DeleteByID(id uint) error
	ForceDelete(alarm basemodel.DeviceWarningAlarm) error
}

type LifterRepo interface {
	GetAllLifter() ([]basemodel.Lifter, error)
	GetAllLifterID() ([]string, error)
	GetLifterByLifterID(lifterID string) (basemodel.Lifter, error)
	UpdateLifterStatusByLifterID(lifter basemodel.Lifter) error
	GetLifterIPByLifterID(LifterID string) (string, error)
}

type LifterStatusRepo interface {
	CreateLifterStatus(lifterStatus basemodel.LifterStatus) error
	ExistLifterStatusByDeviceID(DeviceID string) error
	UpdateLifterStatusToDB(lifterStatus basemodel.LifterStatus) error
	GetByLifterID(lifterID string) (basemodel.LifterStatus, error)
}

type MainTaskRepo interface {
	CreateMainTask(mt taskmodel.MainTask) error
	GetDoingMainTask() ([]taskmodel.MainTask, error)
	GetByStatus() ([]taskmodel.MainTask, error)
	GetByStatusAndTaskCancelStatusAndCaller(status string, taskCancelStatus int, caller string) ([]taskmodel.MainTask, error)
	GetMainTaskByStatus(taskStatus string) ([]taskmodel.MainTask, error)
	GetByTaskTypeAndStatus(taskType string, taskStatus1 string, taskStatus2 string) ([]taskmodel.MainTask, error)
	GetMainTaskByAgvTaskID(agvTaskID string) (taskmodel.MainTask, error)
	GetByRollerID(rollerID string) ([]taskmodel.MainTask, error)
	GetByStatusOfFinishedAndFailed(status1 string, status2 string) ([]taskmodel.MainTask, error)
	GetMainTaskByRollerTaskID(rollerTaskID string) (taskmodel.MainTask, error)
	GetMainTaskID(idType string, data string) (string, error)
	GetStatusByMainTaskID(taskID string) string
	GetMainTaskByID(MainTaskID string) (taskmodel.MainTask, error)
	GetMainTaskByTcsTaskID(tcsTaskID string) (taskmodel.MainTask, error)
	GetMainTasksByPortID(PortID string) ([]taskmodel.MainTask, error)
	GetMainTasksByPortIDForUpdate(portID string) ([]taskmodel.MainTask, error)
	UpdateMainTaskTODB(mainTask taskmodel.MainTask) error
	Delete(mainTask taskmodel.MainTask) error
	CheckMainTaskExistByID(MainTaskID string) (bool, error)
	GetTaskIDsWithRawStatus() ([]string, error)
}

type PortRepo interface {
	GetPortByPortID(PortID string) (basemodel.Port, error)
	GetPortPositionByPortID(PortID string) (string, error)
	UpdatePortTODB(port basemodel.Port) error
	UpdatePortLocationTODB(portID string, portLocation string) error
	UpdateFALocationTODB(portID string, portLocation string) error
}

type RepairAreaRepo interface {
	GetAllRepairAreas() ([]basemodel.RepairArea, error)
	GetRepairAreaWithMinTaskNum() (basemodel.RepairArea, error)
	GetRepairAreaByLocation(repairLocation string) (basemodel.RepairArea, error)
	UpdateTaskNumByID(id uint, newTaskNum int8) error
	UpdateRepairLocationByID(id uint, newLocation string) error
}

type RollerRepo interface {
	GetAllRoller() ([]basemodel.Roller, error)
	UpdateRollerTODB(roller basemodel.Roller) error
	GetAnyOne() (basemodel.Roller, error)
	GetAllRollerIP() ([]string, error)
	GetAllRollerID() ([]string, error)
	GetRollerIPByRollerID(RollerID string) (string, error)
	GetRollerByRollerID(RollerID string) (basemodel.Roller, error)
	GetRollerByRollerIP(RollerIP string) (basemodel.Roller, error)
	GetRollerByAgvID(agvID string) (basemodel.Roller, error)
	UpdateUsableStatusByID(RollerID string, data string) error
	UpdateBufferVulcanTaskLimitNum(bufferVulcanTaskLimitNum int) error
	UpdateBufferUmbrielTaskLimitNum(bufferUmbrielTaskLimitNum int) error
	UpdateLifterVulcanTaskLimitNum(lifterVulcanTaskLimitNum int) error
	UpdateLifterUmbrielTaskLimitNum(lifterUmbrielTaskLimitNum int) error
	UpdateMaterialTypeByID(RollerID string, data int8) error
}

type RollerStatusRepo interface {
	GetByDeviceID(deviceID string) (basemodel.RollerStatus, error)
	CreateRollerStatus(rollerStatus basemodel.RollerStatus) error
	UpdateRollerStatusToDB(rollerStatus basemodel.RollerStatus) error
	ExistRollerStatusByDeviceID(DeviceID string) error
}

type RollerTaskRepo interface {
	GetFirstRollerTask(rollerTaskID string) error
	GetRollerTaskStatusByrollerTaskID(rollerTaskID string) (string, error)
	GetRollerTaskByrollerTaskID(rollerTaskID string) (taskmodel.RollerTask, error)
	GetMainTaskIDByTaskID(taskID string) (string, error)
	GetRollerTaskByMainTaskID(MainTaskID string) (taskmodel.RollerTask, error)
	CreateRollerTask(rollerTask taskmodel.RollerTask) error
	UpdateRollerTaskTODB(rollerTask taskmodel.RollerTask) error
}

type TcsTaskRepo interface {
	GetTcsTaskStatusByTcsTaskID(tcsTaskID string) (string, error)
	GetTcsTaskByTcsTaskID(tcsTaskID string) (taskmodel.TcsTask, error)
	CreateTcsTask(tcsTask taskmodel.TcsTask) error
	GetTcsTaskByMainTaskID(MainTaskID string) (taskmodel.TcsTask, error)
	GetMainTaskIDByTaskID(taskID string) (string, error)
	UpdateTcsTaskTODB(tcsTask taskmodel.TcsTask) error
	UpdateTcsDeviceTaskStatus(tcsTaskID, taskStatus string) error
	UpdateTcsFinishFloors(tcsTaskID string, floors taskmodel.FinishFloors) error
}

type TimeLimitRepo interface {
	GetTimeLimit() (basemodel.TimeLimit, error)
	UpdateTimeLimit(field string, newValue string) error
	GetTimeLimitForAgvMoving() (string, error)
	GetTimeLimitForDocking() (string, error)
	GetTimeLimitForRawAndDispatched() (string, error)
	GetTimeLimitForAGVRecover() (string, error)
}

type WorkerRepo interface {
	GetAllWorker() ([]taskmodel.Worker, error)
	GetAllWaitingWorker() ([]taskmodel.Worker, error)
	GetWorkerByScenarios(scenarios string) ([]taskmodel.Worker, error)
	GetWorkerByAgvID(agvID string) (taskmodel.Worker, error)
	GetWorkerByWorkerID(workerID string) (taskmodel.Worker, error)
	CreateWorker(w taskmodel.Worker) error
	UpdateWorker(w taskmodel.Worker) error
	DeleteWorker(w taskmodel.Worker) error
	Delete(worker taskmodel.Worker) error
}

type BountyMissionRepo interface {
	SaveBountyMission(ctx context.Context, bounty redismodel.BountyMission) error
	GetAllBountyMissions(ctx context.Context) ([]redismodel.BountyMission, error)
	DeleteBountyMission(ctx context.Context, mainTaskID string) error
	IsBountyMissionExistByID(ctx context.Context, mainTaskID string) (bool, error)
	GetBountyMissionCount(ctx context.Context) (int64, error)
	GetAllMainTaskIDs(ctx context.Context) ([]string, error)
	ClearAllBountyMissions(ctx context.Context) error
}
