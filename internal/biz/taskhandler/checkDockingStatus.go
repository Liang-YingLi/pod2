package taskhandler

import (
	"context"
	"sync"

	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/taskmodel"
	"pod2/log"
)

func (svc *Service) CheckDockingStatus() {
	mainTaskIDs, err := svc.mainTaskRepo.GetMainTaskIDsByStatus(global.Docking)
	if err != nil {
		log.Logger.Errorf("There was an error in retrieving the docking status of the main task %s\n", err)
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
					log.Logger.Errorf("CheckDockingStatus panic, task %s: %v", taskID, r)
				}
			}()

			mainTask, err := svc.mainTaskRepo.GetMainTaskByID(taskID)
			if err != nil {
				log.Logger.Errorf("Failed to get main task %s with status Docking: %v", taskID, err)
				return
			}
			if mainTask.MainTaskID == "" || mainTask.Status != global.Docking {
				return
			}
			svc.checkDockingStatus(mainTask)
		}(mainTaskID)
	}
	wg.Wait()
}

func (svc *Service) checkDockingStatus(mainTask taskmodel.MainTask) {
	portTask, err := svc.tcsTaskRepo.GetTcsTaskByTcsTaskID(mainTask.TcsTaskID)
	if err != nil {
		log.Logger.Errorf("There was an error in obtaining the PortTaskStatus. %s\n", err)
	}

	rollerTask, err := svc.rollerTaskRepo.GetRollerTaskByrollerTaskID(mainTask.RollerTaskID)
	if err != nil {
		log.Logger.Errorf("There was an error in retrieving the RollerTaskStatus by the RollerTaskID: %s\n", err)
	}

	// lifter双层入完上层时，再让入下层，且要检查lifter是否给发agv到位
	if portTask.DeviceType == global.Lifter && mainTask.PortFloor == 3 && mainTask.TaskCancelStatus == 1 {
		rollerLowerDockFlag := 0
		for _, rollerTaskFFs := range rollerTask.FinishFloors {
			if rollerTaskFFs.FinishStatus == global.RollerFinishStatus4None {
				rollerLowerDockFlag++
			}
		}

		if rollerLowerDockFlag == 1 {
			srtStatus, errorMsg := svc.roller.SendRollerTaskToDocking(mainTask)
			if err != nil {
				log.Logger.Errorf("There is an exception when sending the docking task to the Roller:%s!\n", errorMsg)
			}
			if !srtStatus { // 发送失败，就跳出，等下次重发
				log.Logger.Errorf("The roller connection fails to send, and infinite retransmission begins")
				return
			}

			for index, rollerTaskFFs := range rollerTask.FinishFloors {
				if rollerTaskFFs.FinishStatus == global.RollerFinishStatus4None {
					rollerTask.FinishFloors[index].FinishStatus = global.RollerFinishStatus4Docking
				}
			}

			if err = svc.rollerTaskRepo.UpdateRollerTaskTODB(rollerTask); err != nil {
				log.Logger.Errorf("%v", err)
				return
			}
		}
	}

	// 判断 portObj.PortTaskStatus == DockingCompleted && rollerObj.RollerTaskStatus == DockingCompleted
	// 为真的话，更新MainTask中的status的值为 status:DockingCompleted
	if portTask.PortTaskStatus == global.DockingCompleted && rollerTask.RollerTaskStatus == global.DockingCompleted { //  global.SubtaskFinished 换掉 DockingCompleted
		res, fireErr := svc.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvDockingCompleted, nil)
		if fireErr != nil {
			log.Logger.Errorf("Failed to modify the main task status to DockingCompleted. Error message: %s\n", fireErr)
		} else if !res.Applied {
			log.Logger.Warnf("main docking completed transition ignored: %+v", res)
		}
	}
}
