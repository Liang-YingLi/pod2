package taskhandler

import (
	"context"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/basemodel"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/log"
	"pod2/service/rcs"
	"pod2/service/repair"
	"pod2/service/taskfsm"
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
		mainEvent := taskfsm.EvContinue
		agvEvent := taskfsm.EvContinue
		if mainTask.TaskType == global.TestNgTaskDown {
			mainEvent = taskfsm.EvMoveToRepair
			agvEvent = taskfsm.EvMoveToRepair
		}

		res, fireErr := taskfsm.FireMain(context.Background(), mainTask.MainTaskID, mainEvent, nil)
		if fireErr != nil {
			log.Logger.Errorf("There is an exception when updating the main task status to AgvContinue:%s\n", fireErr.Error())
			continue
		} else if !res.Applied {
			log.Logger.Warnf("main task continue transition ignored: %+v", res)
			continue
		}

		// 更新AgvTask 任务状态 status:AgvContinue
		var agvTask taskmodel.AgvTask
		agvTask.AgvTaskID = mainTask.AgvTaskID
		err = repair.AreaWithAgvUpdata(agvTask, agvEvent, nil)
		if err != nil {
			log.Logger.Errorf("There is an exception in updating the status of the AgvTask. :%s\n", err.Error())
		}

		//更新RollerTask和TcsTask的任务状态 Finished
		if res, fireErr := taskfsm.FireTcs(context.Background(), mainTask.TcsTaskID, taskfsm.EvContinueCompleted, nil); fireErr != nil {
			log.Logger.Errorf("There is an exception in updating the status of the TcsTask:%s\n", fireErr.Error())
		} else if !res.Applied {
			log.Logger.Warnf("tcs task continue transition ignored: %+v", res)
		}

		if res, fireErr := taskfsm.FireRoller(context.Background(), mainTask.RollerTaskID, taskfsm.EvContinueCompleted, nil); fireErr != nil {
			log.Logger.Errorf("There is an exception in updating the status of the RollerTask:%s\n", fireErr.Error())
		} else if !res.Applied {
			log.Logger.Warnf("roller task continue transition ignored: %+v", res)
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
