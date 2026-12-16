package taskhandler

import (
	"context"
	"pod2/db/dao/taskdao"
	"pod2/global"
	"pod2/log"
	rollerAPI "pod2/service/roller"
	"pod2/service/taskfsm"
)

func CheckDockingStatus() {
	// 检查主任务中，状态处于：Docking的任务，获得其 PortID、RollerID
	mainTasks, err := taskdao.NewMaintaskdao().GetMainTaskByStatus(global.Docking)
	if err != nil {
		log.Logger.Errorf("There was an error in retrieving the docking status of the main task %s\n", err)
	}

	if len(mainTasks) <= 0 {
		return
	}

	for _, mainTask := range mainTasks {
		portTask, err := taskdao.NewTcstaskdao().GetTcsTaskByTcsTaskID(mainTask.TcsTaskID)
		if err != nil {
			log.Logger.Errorf("There was an error in obtaining the PortTaskStatus. %s\n", err)
		}

		rollerTask, err := taskdao.NewRollertaskdao().GetRollerTaskByrollerTaskID(mainTask.RollerTaskID)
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
				srtStatus, errorMsg := rollerAPI.SendRollerTaskToDocking(mainTask)
				if err != nil {
					log.Logger.Errorf("There is an exception when sending the docking task to the Roller:%s!\n", errorMsg)
				}
				if !srtStatus { // 发送失败，就跳出，等下次重发
					log.Logger.Errorf("The roller connection fails to send, and infinite retransmission begins")
					continue
				}

				for index, rollerTaskFFs := range rollerTask.FinishFloors {
					if rollerTaskFFs.FinishStatus == global.RollerFinishStatus4None {
						rollerTask.FinishFloors[index].FinishStatus = global.RollerFinishStatus4Docking
					}
				}

				if err = taskdao.NewRollertaskdao().UpdateRollerTaskTODB(rollerTask); err != nil {
					log.Logger.Errorf("%v", err)
					continue
				}
			}
		}

		// 判断 portObj.PortTaskStatus == DockingCompleted && rollerObj.RollerTaskStatus == DockingCompleted
		// 为真的话，更新MainTask中的status的值为 status:DockingCompleted
		if portTask.PortTaskStatus == global.DockingCompleted && rollerTask.RollerTaskStatus == global.DockingCompleted { //  global.SubtaskFinished 换掉 DockingCompleted
			res, fireErr := taskfsm.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvDockingCompleted, nil)
			if fireErr != nil {
				log.Logger.Errorf("Failed to modify the main task status to DockingCompleted. Error message: %s\n", fireErr)
			} else if !res.Applied {
				log.Logger.Warnf("main docking completed transition ignored: %+v", res)
			}
		}
	}
}
