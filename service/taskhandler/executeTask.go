package taskhandler

import (
	"context"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/basemodel"
	"pod2/db/model/taskmodel"
	"pod2/db/model/vo"
	"pod2/global"
	"pod2/log"
	"pod2/service/rcs"
	"pod2/service/roller"
	"pod2/service/taskfsm"
	"pod2/service/tcs"
	"time"
)

func Execute(agvBody vo.AgvModelBody, rollerBody vo.RollerModelBody, portBody vo.TcsModelBody) (bool, vo.GenTaskErrInfo) {
	// 1 生成 Roller任务, 向 roller_task 数据库新增 ,并设置状态：Ready。返回成功与否
	var genTaskErrInfo vo.GenTaskErrInfo
	rollerTaskStatus, updateRollerTaskData, genTaskErrInfo := roller.GenRollerTask(rollerBody)
	if !rollerTaskStatus {
		log.Logger.Errorf("-------------Failed to generate the Roller task-------------------")
		return false, genTaskErrInfo
	}

	// 2 生成 Tcs任务, , 向 tcs_task 新增，并设置状态：Ready。返回成功与否
	tcsTaskStatus, updateTcsTaskData, genTaskErrInfo := tcs.GenTcsTask(portBody)
	if !tcsTaskStatus {
		log.Logger.Errorf("-------------Failed to generate the Tcs task-------------------")
		return false, genTaskErrInfo
	}

	// 3 判断当前分配的AGV是否可移动 生成 AGV任务，返回成功与否
	agvTaskStatus, updateAgvTaskData, genTaskErrInfo := rcs.GenAgvTask(agvBody)
	if !agvTaskStatus {
		log.Logger.Errorf("-------------Failed to generate the Agv task.-------------------")
		return false, genTaskErrInfo
	}

	rcs.CancelIdleScheduleAgvTask(agvBody)

	//更新任务数据AgvTask、RollerTask、TcsTask、MainTask
	agvBool := UpdateAgvTask(updateAgvTaskData)
	if !agvBool {
		log.Logger.Errorf("An exception occurred in the database update when updating the task record! The request to generate the Agv sub-task was sent successfully. ")
		return false, genTaskErrInfo
	}

	rollerBool := updateRollerTask(updateRollerTaskData)
	if !rollerBool {
		log.Logger.Errorf("An exception occurred in the database update when updating the task record! The request to generate the Roller sub-task was sent successfully. .")
		return false, genTaskErrInfo
	}

	tcsBool := updateTcsTask(updateTcsTaskData)
	if !tcsBool {
		log.Logger.Errorf("An exception occurred in the database update when updating the task record! The request to generate the Tcs sub-task was sent successfully. .")
		return false, genTaskErrInfo
	}

	// TODO 可以移到写入数据库操作前，如果不符合有的数据不用写入数据库 2024/06/06
	result, err := taskfsm.FireMain(context.Background(), updateAgvTaskData.MainTaskID, taskfsm.EvSubtasksGenerated, map[string]interface{}{
		"agv_task_id":    updateAgvTaskData.AgvTaskCodeForm,
		"roller_task_id": updateRollerTaskData.RollerTaskCodeForm,
		"tcs_task_id":    updateTcsTaskData.TcsTaskCodeForm,
		"rcs_start_time": time.Now(),
	})
	if err != nil {
		log.Logger.Errorf("Failed to update the status of MainTask to MainTaskExecuting => | %s\n", err.Error())
		return false, genTaskErrInfo
	}
	if !result.Applied {
		log.Logger.Errorf("Failed to update MainTask %s to AgvMoving: ignored=%v conflict=%v from=%s",
			updateAgvTaskData.MainTaskID, result.Ignored, result.Conflict, result.From)
		return false, genTaskErrInfo
	}

	return true, genTaskErrInfo
}

func UpdateAgvTask(updateAgvTaskData rcs.UpdateAgvTask) bool {
	//更新MainTask中的 AGVTaskID， status：AgvMoving,RCSStartTime
	if updateAgvTaskData.AgvTaskCodeForm != "" {
		// 新增AgvTask
		var agvTask taskmodel.AgvTask
		agvTask.AgvCode = updateAgvTaskData.AgvCode
		agvTask.AgvTaskID = updateAgvTaskData.AgvTaskCodeForm
		agvTask.MainTaskID = updateAgvTaskData.MainTaskID
		agvTask = taskfsm.NewAgvTask(agvTask)
		agvTask.TaskType = updateAgvTaskData.TaskType
		agvTask.Priority = updateAgvTaskData.Priority
		agvTask.StartTime = updateAgvTaskData.RcsStartTime
		agvTask.ManualRepairPosition = updateAgvTaskData.ManualRepairPosition
		agvTask.FromPosition = updateAgvTaskData.FromPosition
		agvTask.ToPosition = updateAgvTaskData.ToPosition
		agvTask.Path = updateAgvTaskData.Path
		agvTask.CreateTime = time.Now()
		agvTask.UpdateTime = time.Now()

		repairArea, _ := basedao.NewRepairAreaDao().GetRepairAreaByLocation(agvTask.ManualRepairPosition.PositionCode)
		if agvTask.TaskType == "DownNg" && agvTask.TaskStatus == "AgvMoving" {
			// If the status is "AgvMoving", increase TaskNum
			repairArea.TaskNum = repairArea.TaskNum + 1
		}
		repairArea.UpdateTime = time.Now()

		// Update the repair area in the database
		repairAreaUpdateResult := basedao.NewRepairAreaDao().DB.Save(&repairArea)
		if repairAreaUpdateResult.Error != nil {
			log.Logger.Errorf("Failed to save")
		}

		err := taskdao.NewAgvtaskdao().CreateAgvTask(agvTask)
		if err != nil {
			if err := taskdao.NewAgvtaskdao().CreateAgvTask(agvTask); err != nil {
				log.Logger.Errorf("Failed to add the Agv task to the AgvTask database => | %s\n", err.Error())
				return false
			}

			//更新AGV的任务状态，AGV真在执行任务
			var agvObj basemodel.Agv
			agvObj.AgvID = updateAgvTaskData.AgvCode
			agvObj.Lock = global.LOCK
			log.Logger.Infof("Start generating the AGV task, update the AGV status to Working, and set it to the locked state")
			if err := basedao.NewAgvDao().UpdateAgvStatus(agvObj); err != nil {
				log.Logger.Errorf("Fail |=>Update the latest status of the AGV: Failed to update the task status in the AGV table => | %s\n", err.Error())
				return false
			}

			return true
		}

		return true
	}
	return false
}

func updateRollerTask(updateRollerTaskData roller.UpdateRollerTask) bool {
	if updateRollerTaskData.RollerTaskCodeForm != "" {
		//判断RollerTask中是否存在该记录
		err := taskdao.NewRollertaskdao().GetFirstRollerTask(updateRollerTaskData.RollerTaskCodeForm)
		if err != nil {
			// 新增RollerTask
			var rollerTask taskmodel.RollerTask
			rollerTask.RollerID = updateRollerTaskData.RollerID
			rollerTask.RollerTaskID = updateRollerTaskData.RollerTaskCodeForm // 返回生成的Roller任务单号
			rollerTask = taskfsm.NewRollerTask(rollerTask)
			rollerTask.RollerTaskType = updateRollerTaskData.TaskType
			rollerTask.MainTaskID = updateRollerTaskData.MainTaskID
			rollerTask.ExecuteFloors = updateRollerTaskData.ExecuteFloors
			rollerTask.FinishFloors = updateRollerTaskData.FinishFloors
			rollerTask.CreateTime = time.Now()
			rollerTask.UpdateTime = time.Now()
			if err = taskdao.NewRollertaskdao().CreateRollerTask(rollerTask); err != nil {
				log.Logger.Errorf("Failed to add a new Roller task to the RollerTask database => | %s\n", err.Error())
				return false
			}
		}

		return true
	}

	return false
}

func updateTcsTask(updateTcsTaskData tcs.UpdateTcsTask) bool {
	if updateTcsTaskData.TcsTaskCodeForm != "" {
		// 新增TcsTask
		var tcsTask taskmodel.TcsTask
		tcsTask.PortID = updateTcsTaskData.PortID
		tcsTask.TcsTaskID = updateTcsTaskData.TcsTaskCodeForm
		tcsTask.DeviceID = updateTcsTaskData.DeviceID
		tcsTask.DeviceType = updateTcsTaskData.DeviceType
		tcsTask = taskfsm.NewTcsTask(tcsTask)
		tcsTask.PortTaskType = updateTcsTaskData.TaskType
		tcsTask.ExecuteFloors = updateTcsTaskData.ExecuteFloors
		tcsTask.FinishFloors = updateTcsTaskData.FinishFloors
		tcsTask.MainTaskID = updateTcsTaskData.MainTaskID
		tcsTask.CreateTime = time.Now()
		tcsTask.UpdateTime = time.Now()
		err := taskdao.NewTcstaskdao().CreateTcsTask(tcsTask)
		if err != nil {
			log.Logger.Errorf("Failed to add a new Tcs task to the TcsTask database => | %s\n", err.Error())
			return false
		}

		return true
	}

	return false
}
