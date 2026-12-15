package taskhandler

import (
	"pod2/db/dao/taskdao"
	"pod2/global"
	"pod2/log"
	"pod2/service/rcs"
	"pod2/service/repair"
	"pod2/service/roller"
	"pod2/service/tcs"
	"time"
)

// 针对lifter双层的任务中断
func LifterTaskAbort() {
	// 针对查询出 lifter需要双层中断的任务
	mainTaskList, _ := taskdao.NewMaintaskdao().GetByStatusAndTaskCancelStatusAndCaller(global.Docking, 2, global.Lifter)

	for _, mainTask := range mainTaskList {
		rollerTask, err := taskdao.NewRollertaskdao().GetRollerTaskByMainTaskID(mainTask.MainTaskID)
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
		tcsTask, _ := taskdao.NewTcstaskdao().GetTcsTaskByMainTaskID(mainTask.MainTaskID)
		if tcsTask.TaskStatus != "1" { // lifter没清空任务状态时，不能mcs取消lifter任务
			continue
		}

		// 取消tcs任务
		if tcsTask.PortTaskStatus != global.DeviceTaskStatus4Finished {
			if err = tcs.CancelTcsTask(mainTask); err != nil {
				log.Logger.Errorf("The MCS failed to cancel the lifter task =>| %v", err)
				continue
			}
		}

		// 更新tcs任务
		tcsTask.PortTaskStatus = global.DeviceTaskStatus4Finished
		tcsTask.UpdateTime = time.Now()
		if err = taskdao.NewTcstaskdao().UpdateTcsTaskTODB(tcsTask); err != nil {
			log.Logger.Errorf("update tcsTask.PortTaskStatus = global.LifterTwoFloorTaskInterrupt failed: %v", err)
			continue
		}

		// (2)取消Roller任务
		if rollerTask.RollerTaskStatus != global.DeviceTaskStatus4Finished {
			// 不用等roller上层完成，才清空。上层清不了，下层总能清
			if err = roller.CancelRollerTask(mainTask.RollerID); err != nil {
				log.Logger.Errorf("The lifter task is being interrupted, and the cancellation of the Roller task has failed =>| %v \n", err)
				continue
			}
		}

		// 更新roller状态
		rollerTask.RollerTaskStatus = global.DeviceTaskStatus4Finished // Roller任务状态改为手动任务取消
		rollerTask.UpdateTime = time.Now()
		if err = taskdao.NewRollertaskdao().UpdateRollerTaskTODB(rollerTask); err != nil {
			log.Logger.Errorf("UpdateRollerTaskTODB err: %v", err)
			continue
		}
		// (3) 取消RCS任务
		agvTask, _ := taskdao.NewAgvtaskdao().GetAgvTaskByMainTaskID(mainTask.MainTaskID)
		if agvTask.TaskStatus != global.DeviceTaskStatus4Finished {
			if err = rcs.CancelRcsTask(mainTask.AgvTaskID); err != nil {
				log.Logger.Errorf("Agv mainTask cancelled err =>| " + err.Error())
			}
		}

		// 更新agv表
		agvTask.TaskStatus = global.DeviceTaskStatus4Finished // AGV任务状态改为手动任务取消
		agvTask.UpdateTime = time.Now()

		err = repair.AreaWithAgvUpdata(agvTask)
		if err != nil {
			log.Logger.Errorf(err.Error())
		}
		log.Logger.Infof("cancel RCS mainTask successfully，The update of the agvTask table was successful.")

		// (4) 最后才更新mainTask状态
		mainTask.Status = global.MainTaskFinished
		mainTask.CancelReason = global.GetStatusMsg(global.LifterTwoFloorTaskInterrupt)
		if err = taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask); err != nil {
			log.Logger.Errorf("lifter Update the task after interruption UpdateMainTaskTODB err: %v", err)
			continue
		}

		//释放锁agv和Port的锁
		if ok := ReleaseLock(mainTask); !ok {
			log.Logger.Errorf("ReleaseLock err")
			continue
		}
	}
}
