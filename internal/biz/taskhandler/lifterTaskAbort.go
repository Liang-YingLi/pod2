package taskhandler

import (
	"time"

	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/log"
)

// 针对lifter双层的任务中断
func (svc *Service) LifterTaskAbort() {
	// 针对查询出 lifter需要双层中断的任务
	mainTaskList, _ := svc.mainTaskRepo.GetByStatusAndTaskCancelStatusAndCaller(global.Docking, 2, global.Lifter)

	for _, mainTask := range mainTaskList {
		rollerTask, err := svc.rollerTaskRepo.GetRollerTaskByMainTaskID(mainTask.MainTaskID)
		if err != nil {
			log.Logger.Errorf("Query with GetRollerTaskByMainTaskID err: %v", err)
			continue
		}
		floorNum := 0
		for index := range rollerTask.FinishFloors {
			if rollerTask.FinishFloors[index].FinishStatus == global.RollerFinishStatus4Finish {
				floorNum++
			}
		}
		if floorNum != 1 {
			log.Logger.Errorf("rollerTask.FinishFloors It hasn't been completed for one floor yet. Currently, the floor number is floorNum =  %v", floorNum)
			continue
		}

		// (1)先取消tcs任务
		// 判断lifter任务状态是否清空
		tcsTask, _ := svc.tcsTaskRepo.GetTcsTaskByMainTaskID(mainTask.MainTaskID)
		if tcsTask.TaskStatus != "1" { // lifter没清空任务状态时，不能mcs取消lifter任务
			continue
		}

		// 取消tcs任务
		if tcsTask.PortTaskStatus != global.DeviceTaskStatus4Finished {
			if err = svc.tcs.CancelTcsTask(mainTask); err != nil {
				log.Logger.Errorf("The MCS failed to cancel the lifter task =>| %v", err)
				continue
			}
		}

		// 更新tcs任务
		tcsTask.UpdateTime = time.Now()
		if !svc.fireTcsEvent(&tcsTask, taskfsm.EvAbortedFinished, nil) {
			log.Logger.Errorf("update tcsTask.PortTaskStatus = global.LifterTwoFloorTaskInterrupt failed")
			continue
		}

		// (2)取消Roller任务
		if rollerTask.RollerTaskStatus != global.DeviceTaskStatus4Finished {
			// 不用等roller上层完成，才清空。上层清不了，下层总能清
			if err = svc.roller.CancelRollerTask(mainTask.RollerID); err != nil {
				log.Logger.Errorf("The lifter task is being interrupted, and the cancellation of the Roller task has failed =>| %v \n", err)
				continue
			}
		}

		// 更新roller状态
		rollerTask.UpdateTime = time.Now()
		if !svc.fireRollerEvent(&rollerTask, taskfsm.EvAbortedFinished, nil) {
			log.Logger.Errorf("UpdateRollerTaskTODB err")
			continue
		}
		// (3) 取消RCS任务
		agvTask, _ := svc.agvTaskRepo.GetAgvTaskByMainTaskID(mainTask.MainTaskID)
		if agvTask.TaskStatus != global.DeviceTaskStatus4Finished {
			if err = svc.rcs.CancelRcsTask(mainTask.AgvTaskID); err != nil {
				log.Logger.Errorf("Agv mainTask cancelled err =>| " + err.Error())
			}
		}

		// 更新agv表
		agvTask.UpdateTime = time.Now()

		err = svc.repair.AreaWithAgvUpdata(agvTask, taskfsm.EvAbortedFinished, nil)
		if err != nil {
			log.Logger.Errorf(err.Error())
		}
		log.Logger.Infof("cancel RCS mainTask successfully，The update of the agvTask table was successful.")

		// (4) 最后才更新mainTask状态
		mainTask.CancelReason = global.GetStatusMsg(global.LifterTwoFloorTaskInterrupt)
		if !svc.fireMainEvent(&mainTask, taskfsm.EvLifterAbortFinished, map[string]interface{}{"cancel_reason": mainTask.CancelReason}) {
			log.Logger.Errorf("lifter Update the task after interruption UpdateMainTaskTODB failed")
			continue
		}

		//释放锁agv和Port的锁
		if ok := svc.ReleaseLock(mainTask); !ok {
			log.Logger.Errorf("ReleaseLock err")
			continue
		}
	}
}
