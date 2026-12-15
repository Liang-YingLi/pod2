package taskhandler

import (
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/basemodel"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/log"
	"pod2/service/rcs"
	"pod2/service/repair"
	"time"
)

func SendTaskContinue() {
	mainTaskList, err := taskdao.NewMaintaskdao().GetMainTaskByStatus(global.DockingCompleted)
	if err != nil {
		log.Logger.Errorf("Failed to retrieve tasks with the status of DockingCompleted :%s\n", err.Error())
	}

	if len(mainTaskList) <= 0 {
		return
	}

	for _, mainTask := range mainTaskList {
		mainTask.Status = global.AgvContinue
		if mainTask.TaskType == global.TestNgTaskDown {
			mainTask.Status = global.AgvMovingToRepair
		}

		if updateErr := taskdao.NewMaintaskdao().UpdateMainTaskStatus(mainTask); updateErr != nil {
			log.Logger.Errorf("There is an exception when updating the main task status to AgvContinue:%s\n", updateErr.Error())
		}

		// 更新AgvTask 任务状态 status:AgvContinue
		var agvTask taskmodel.AgvTask
		agvTask.AgvTaskID = mainTask.AgvTaskID
		agvTask.TaskStatus = global.AgvContinue
		if mainTask.TaskType == global.TestNgTaskDown {
			agvTask.TaskStatus = global.AgvMovingToRepair
		}

		err = repair.AreaWithAgvUpdata(agvTask)
		if err != nil {
			log.Logger.Errorf("There is an exception in updating the status of the AgvTask. :%s\n", err.Error())
		}

		//更新RollerTask和TcsTask的任务状态 Finished
		var tcsTask taskmodel.TcsTask
		tcsTask.TcsTaskID = mainTask.TcsTaskID
		tcsTask.PortTaskStatus = global.DeviceTaskStatus4Finished
		if err = taskdao.NewTcstaskdao().UpdateTcsTaskTODB(tcsTask); err != nil {
			log.Logger.Errorf("There is an exception in updating the status of the TcsTask:%s\n", err.Error())
		}

		var rollerTask taskmodel.RollerTask
		rollerTask.RollerTaskID = mainTask.RollerTaskID
		rollerTask.RollerTaskStatus = global.DeviceTaskStatus4Finished
		if err = taskdao.NewRollertaskdao().UpdateRollerTaskTODB(rollerTask); err != nil {
			log.Logger.Errorf("There is an exception in updating the status of the RollerTask:%s\n", err.Error())
		}

		var port basemodel.Port
		port.PortID = mainTask.PortID
		port.LOCK = global.UNLOCK
		port.UpdateTime = time.Now()
		if err := basedao.NewPortDao().UpdatePortTODB(port); err != nil {
			log.Logger.Errorf("There is an exception in updating the status of the port :%s\n", err.Error())
		}

		// 恢复暂停的任务
		status, message := rcs.RecoverTask(mainTask.AgvTaskID)
		if status {
			log.Logger.Infof(message)
		} else {
			log.Logger.Errorf(message)
		}
	}
}
