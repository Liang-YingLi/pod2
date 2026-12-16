package taskhandler

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"pod2/db"
	"pod2/db/dao/basedao"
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

	// 子任务记录与主任务状态必须在同一个事务里落库，避免主任务流转被并发
	// 取消/重置拒绝后留下孤儿记录。
	var persistErrInfo vo.GenTaskErrInfo
	txErr := db.NewDB().WithContext(context.Background()).Transaction(func(tx *gorm.DB) error {
		if err := createAgvTaskTx(tx, updateAgvTaskData); err != nil {
			log.Logger.Errorf("An exception occurred in the database update when updating the task record! The request to generate the Agv sub-task was sent successfully. ")
			persistErrInfo = vo.GenTaskErrInfo{ErrInfo: fmt.Errorf("persist agv_task %s: %w", updateAgvTaskData.AgvTaskCodeForm, err)}
			return err
		}
		if err := createRollerTaskTx(tx, updateRollerTaskData); err != nil {
			log.Logger.Errorf("An exception occurred in the database update when updating the task record! The request to generate the Roller sub-task was sent successfully. .")
			persistErrInfo = vo.GenTaskErrInfo{ErrInfo: fmt.Errorf("persist roller_task %s: %w", updateRollerTaskData.RollerTaskCodeForm, err)}
			return err
		}
		if err := createTcsTaskTx(tx, updateTcsTaskData); err != nil {
			log.Logger.Errorf("An exception occurred in the database update when updating the task record! The request to generate the Tcs sub-task was sent successfully. .")
			persistErrInfo = vo.GenTaskErrInfo{ErrInfo: fmt.Errorf("persist tcs_task %s: %w", updateTcsTaskData.TcsTaskCodeForm, err)}
			return err
		}
		result, err := taskfsm.FireMainTx(tx, updateAgvTaskData.MainTaskID, taskfsm.EvSubtasksGenerated, map[string]interface{}{
			"agv_task_id":    updateAgvTaskData.AgvTaskCodeForm,
			"roller_task_id": updateRollerTaskData.RollerTaskCodeForm,
			"tcs_task_id":    updateTcsTaskData.TcsTaskCodeForm,
			"rcs_start_time": time.Now(),
		})
		if err != nil {
			return err
		}
		if !result.Applied {
			err := fmt.Errorf("main task %s Dispatched->AgvMoving transition rejected: %+v", updateAgvTaskData.MainTaskID, result)
			persistErrInfo = vo.GenTaskErrInfo{ErrInfo: err}
			return err
		}
		return nil
	})
	if txErr != nil {
		if persistErrInfo.ErrInfo != nil {
			genTaskErrInfo = persistErrInfo
		}
		log.Logger.Errorf("Failed to update the status of MainTask to MainTaskExecuting => | %s\n", txErr.Error())
		return false, genTaskErrInfo
	}
	return true, genTaskErrInfo
}

func createAgvTaskTx(tx *gorm.DB, updateAgvTaskData rcs.UpdateAgvTask) error {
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
		repairAreaUpdateResult := tx.Save(&repairArea)
		if repairAreaUpdateResult.Error != nil {
			log.Logger.Errorf("Failed to save")
			return repairAreaUpdateResult.Error
		}

		err := tx.Create(&agvTask).Error
		if err != nil {
			if err := tx.Create(&agvTask).Error; err != nil {
				log.Logger.Errorf("Failed to add the Agv task to the AgvTask database => | %s\n", err.Error())
				return err
			}

			//更新AGV的任务状态，AGV真在执行任务
			log.Logger.Infof("Start generating the AGV task, update the AGV status to Working, and set it to the locked state")
			if err := tx.Model(&basemodel.Agv{}).Where("agv_id = ?", updateAgvTaskData.AgvCode).Update("lock", global.LOCK).Error; err != nil {
				log.Logger.Errorf("Fail |=>Update the latest status of the AGV: Failed to update the task status in the AGV table => | %s\n", err.Error())
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("empty agv task code")
}

func createRollerTaskTx(tx *gorm.DB, updateRollerTaskData roller.UpdateRollerTask) error {
	if updateRollerTaskData.RollerTaskCodeForm != "" {
		//判断RollerTask中是否存在该记录
		var existing taskmodel.RollerTask
		err := tx.Model(&taskmodel.RollerTask{}).Where("roller_task_id = ?", updateRollerTaskData.RollerTaskCodeForm).First(&existing).Error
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
			if err = tx.Create(&rollerTask).Error; err != nil {
				log.Logger.Errorf("Failed to add a new Roller task to the RollerTask database => | %s\n", err.Error())
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("empty roller task code")
}

func createTcsTaskTx(tx *gorm.DB, updateTcsTaskData tcs.UpdateTcsTask) error {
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
		err := tx.Create(&tcsTask).Error
		if err != nil {
			log.Logger.Errorf("Failed to add a new Tcs task to the TcsTask database => | %s\n", err.Error())
			return err
		}
		return nil
	}
	return fmt.Errorf("empty tcs task code")
}
