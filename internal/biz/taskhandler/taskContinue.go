package taskhandler

import (
	"context"
	"sync"
	"time"

	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/basemodel"
	"pod2/internal/model/taskmodel"
	"pod2/log"
)

func (svc *Service) SendTaskContinue() {
	mainTaskIDs, err := svc.mainTaskRepo.GetMainTaskIDsByStatus(global.DockingCompleted)
	if err != nil {
		log.Logger.Errorf("Failed to retrieve tasks with the status of DockingCompleted :%s\n", err.Error())
		return
	}

	sem := make(chan struct{}, taskStageConcurrency)
	var wg sync.WaitGroup
	for _, mainTaskID := range mainTaskIDs {
		sem <- struct{}{}
		wg.Add(1)
		go func(taskID string) {
			defer wg.Done()
			defer func() { <-sem }()
			defer func() {
				if r := recover(); r != nil {
					log.Logger.Errorf("SendTaskContinue panic, task %s: %v", taskID, r)
				}
			}()

			mainTask, err := svc.mainTaskRepo.GetMainTaskByID(taskID)
			if err != nil {
				log.Logger.Errorf("Failed to get main task %s with status DockingCompleted: %v", taskID, err)
				return
			}
			if mainTask.MainTaskID == "" || mainTask.Status != global.DockingCompleted {
				return
			}
			svc.sendTaskContinue(mainTask)
		}(mainTaskID)
	}
	wg.Wait()
}

func (svc *Service) sendTaskContinue(mainTask taskmodel.MainTask) {
	mainEvent := taskfsm.EvContinue
	agvEvent := taskfsm.EvContinue
	if mainTask.TaskType == global.TestNgTaskDown {
		mainEvent = taskfsm.EvMoveToRepair
		agvEvent = taskfsm.EvMoveToRepair
	}

	res, fireErr := svc.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, mainEvent, nil)
	if fireErr != nil {
		log.Logger.Errorf("There is an exception when updating the main task status to AgvContinue:%s\n", fireErr.Error())
		return
	} else if !res.Applied {
		log.Logger.Warnf("main task continue transition ignored: %+v", res)
		return
	}

	// 更新AgvTask 任务状态 status:AgvContinue
	var agvTask taskmodel.AgvTask
	agvTask.AgvTaskID = mainTask.AgvTaskID
	err := svc.repair.AreaWithAgvUpdata(agvTask, agvEvent, nil)
	if err != nil {
		log.Logger.Errorf("There is an exception in updating the status of the AgvTask. :%s\n", err.Error())
	}

	//更新RollerTask和TcsTask的任务状态 Finished
	if res, fireErr := svc.taskFSM.FireTcs(context.Background(), mainTask.TcsTaskID, taskfsm.EvContinueCompleted, nil); fireErr != nil {
		log.Logger.Errorf("There is an exception in updating the status of the TcsTask:%s\n", fireErr.Error())
	} else if !res.Applied {
		log.Logger.Warnf("tcs task continue transition ignored: %+v", res)
	}

	if res, fireErr := svc.taskFSM.FireRoller(context.Background(), mainTask.RollerTaskID, taskfsm.EvContinueCompleted, nil); fireErr != nil {
		log.Logger.Errorf("There is an exception in updating the status of the RollerTask:%s\n", fireErr.Error())
	} else if !res.Applied {
		log.Logger.Warnf("roller task continue transition ignored: %+v", res)
	}

	var port basemodel.Port
	port.PortID = mainTask.PortID
	port.LOCK = global.UNLOCK
	port.UpdateTime = time.Now()
	if err := svc.portRepo.UpdatePortTODB(port); err != nil {
		log.Logger.Errorf("There is an exception in updating the status of the port :%s\n", err.Error())
	}

	// 恢复暂停的任务
	status, message := svc.rcs.RecoverTask(mainTask.AgvTaskID)
	if status {
		log.Logger.Infof(message)
	} else {
		log.Logger.Errorf(message)
	}
}
