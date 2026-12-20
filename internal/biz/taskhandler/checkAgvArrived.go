package taskhandler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/commonmodel"
	"pod2/internal/model/dto"
	"pod2/internal/model/taskmodel"
	"pod2/internal/model/vo"
	"pod2/log"
	"pod2/utils"
	"pod2/utils/errmsg"
)

// SendDockingTaskAction 遍历 AgvArrived 主任务：并发下发 Roller、TCS 的 agvArrived 对接，失败次数使用命令表的 attempts，都成功后推进 Docking。
func (svc *Service) SendDockingTaskAction() {
	mainTaskIDs, err := svc.mainTaskRepo.GetMainTaskIDsByStatus(global.AgvArrived)
	if err != nil {
		log.Logger.Errorf("%s:Retrieve all main task records with the main task status of AgvArrived | Error:%s!\n", errmsg.GetErrMsg(errmsg.ErrorSelectDB), err.Error())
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
					log.Logger.Errorf("SendDockingTaskAction panic, task %s: %v", taskID, r)
				}
			}()

			mainTask, err := svc.mainTaskRepo.GetMainTaskByID(taskID)
			if err != nil {
				log.Logger.Errorf("Get main task %s with status AgvArrived failed: %v", taskID, err)
				return
			}
			if mainTask.MainTaskID == "" || mainTask.Status != global.AgvArrived {
				return
			}
			svc.sendDockingTaskAction(mainTask)
		}(mainTaskID)
	}
	wg.Wait()
}

func (svc *Service) sendDockingTaskAction(mainTask taskmodel.MainTask) {
	tcsTask, _ := svc.tcsTaskRepo.GetTcsTaskByTcsTaskID(mainTask.TcsTaskID)

	// 设备离线检查：检查buffer、lifter设备是否离线。离线就取消任务
	if isOffline := svc.deviceOfflineCheck(tcsTask, mainTask); isOffline {
		return
	}

	// 中途设备被切离线了，设备任务参数会被清空。得重发一遍
	// 方案：对比设备所有状态表的任务单号，是否一样，不同就重发
	isOfflineToOnline, err2 := svc.deviceOfflineToOnline(tcsTask, mainTask)
	if err2 != nil {
		return
	}
	if isOfflineToOnline {
		return
	}

	//agv到位时，再检查一次料口的叫料需求，有改变就要重新生成midware任务
	if isChange := svc.checkPortDemandIsChange(mainTask); isChange {
		if isRegen := svc.regenMidwareTask(mainTask); !isRegen {
			return
		}
		mainTask.RepeatCount = 0
	}

	ctx := context.Background()
	rollerCode := mainTask.RollerTaskID
	if rollerCode == "" {
		rollerCode = mainTask.RollerTaskFrom
	}
	tcsCode := mainTask.TcsTaskID
	if tcsCode == "" {
		tcsCode = mainTask.TcsTaskFrom
	}
	if rollerCode == "" || tcsCode == "" {
		log.Logger.Errorf("Main task %s missing roller/tcs task code", mainTask.MainTaskID)
		return
	}
	commandTime := time.Now()
	dockCommandList := []taskmodel.TaskCommand{
		{
			CommandKey:      mainTask.MainTaskID + ":" + taskmodel.TaskCommandActionDockRoller,
			MainTaskID:      mainTask.MainTaskID,
			Stage:           taskmodel.TaskCommandStageDock,
			Action:          taskmodel.TaskCommandActionDockRoller,
			TargetType:      "roller",
			TargetID:        mainTask.RollerID,
			IdempotencyCode: rollerCode,
			Payload:         "",
			Status:          taskmodel.TaskCommandStatusPending,
			NextRetryAt:     commandTime,
			CreatedAt:       commandTime,
			UpdatedAt:       commandTime,
		},
		{
			CommandKey:      mainTask.MainTaskID + ":" + taskmodel.TaskCommandActionDockTcs,
			MainTaskID:      mainTask.MainTaskID,
			Stage:           taskmodel.TaskCommandStageDock,
			Action:          taskmodel.TaskCommandActionDockTcs,
			TargetType:      "tcs",
			TargetID:        mainTask.DeviceID,
			IdempotencyCode: tcsCode,
			Payload:         "",
			Status:          taskmodel.TaskCommandStatusPending,
			NextRetryAt:     commandTime,
			CreatedAt:       commandTime,
			UpdatedAt:       commandTime,
		},
	}
	if err := svc.taskCommandRepo.CreateCommands(ctx, dockCommandList); err != nil {
		log.Logger.Errorf("Create docking commands for main task %s failed: %v", mainTask.MainTaskID, err)
		return
	}
	savedCommands, err := svc.taskCommandRepo.GetCommandsByMainTask(ctx, mainTask.MainTaskID)
	if err != nil {
		log.Logger.Errorf("Get task commands for main task %s failed: %v", mainTask.MainTaskID, err)
		return
	}
	var rollerCommand, tcsCommand taskmodel.TaskCommand
	var hasRoller, hasTcs bool
	for _, command := range savedCommands {
		if command.Stage != taskmodel.TaskCommandStageDock {
			continue
		}
		switch command.Action {
		case taskmodel.TaskCommandActionDockRoller:
			rollerCommand, hasRoller = command, true
		case taskmodel.TaskCommandActionDockTcs:
			tcsCommand, hasTcs = command, true
		}
	}
	rollerStatus := hasRoller && rollerCommand.Status == taskmodel.TaskCommandStatusSucceeded
	tcsStatus := hasTcs && tcsCommand.Status == taskmodel.TaskCommandStatusSucceeded
	rollerAttempts := rollerCommand.Attempts
	tcsAttempts := tcsCommand.Attempts
	var rollerErrMsg, tcsErrMsg error

	var wg sync.WaitGroup
	if !rollerStatus && hasRoller &&
		rollerCommand.Attempts < taskmodel.TaskCommandDefaultMaxAttempts {
		started, startErr := svc.taskCommandRepo.StartCommand(ctx, rollerCommand.ID, time.Now())
		if startErr != nil {
			log.Logger.Errorf("Start roller docking command %d failed: %v", rollerCommand.ID, startErr)
		} else if started {
			rollerAttempts++
			wg.Add(1)
			go func(cmd taskmodel.TaskCommand) {
				defer wg.Done()
				ok, message := svc.roller.SendRollerTaskToDocking(mainTask)
				rollerStatus = ok
				if ok {
					if err := svc.taskCommandRepo.MarkCommandSucceeded(ctx, cmd.ID, ""); err != nil {
						log.Logger.Errorf("Mark roller docking command %d succeeded failed: %v", cmd.ID, err)
					}
				} else {
					rollerErrMsg = fmt.Errorf("roller docking failed: %s", message)
					if err := svc.taskCommandRepo.MarkCommandRetry(ctx, cmd.ID, rollerErrMsg.Error(), time.Now()); err != nil {
						log.Logger.Errorf("Mark roller docking command %d retry failed: %v", cmd.ID, err)
					}
				}
			}(rollerCommand)
		}
	}
	if !tcsStatus && hasTcs &&
		tcsCommand.Attempts < taskmodel.TaskCommandDefaultMaxAttempts {
		started, startErr := svc.taskCommandRepo.StartCommand(ctx, tcsCommand.ID, time.Now())
		if startErr != nil {
			log.Logger.Errorf("Start tcs docking command %d failed: %v", tcsCommand.ID, startErr)
		} else if started {
			tcsAttempts++
			wg.Add(1)
			go func(cmd taskmodel.TaskCommand) {
				defer wg.Done()
				ok, message := svc.tcs.SendTcsTaskToDocking(mainTask)
				tcsStatus = ok
				if ok {
					if err := svc.taskCommandRepo.MarkCommandSucceeded(ctx, cmd.ID, ""); err != nil {
						log.Logger.Errorf("Mark tcs docking command %d succeeded failed: %v", cmd.ID, err)
					}
				} else {
					tcsErrMsg = fmt.Errorf("tcs docking failed: %s", message)
					if err := svc.taskCommandRepo.MarkCommandRetry(ctx, cmd.ID, tcsErrMsg.Error(), time.Now()); err != nil {
						log.Logger.Errorf("Mark tcs docking command %d retry failed: %v", cmd.ID, err)
					}
				}
			}(tcsCommand)
		}
	}
	wg.Wait()

	if tcsStatus {
		if res, fireErr := svc.taskFSM.FireTcs(context.Background(), mainTask.TcsTaskID, taskfsm.EvDockingStarted, nil); fireErr != nil {
			log.Logger.Errorf("There is an exception in updating the docking status of the Port: %v! \n", fireErr)
		} else if !res.Applied {
			log.Logger.Warnf("tcs docking transition ignored for main task %s: %+v", mainTask.MainTaskID, res)
		}
	}
	if rollerStatus {
		if res, fireErr := svc.taskFSM.FireRoller(context.Background(), mainTask.RollerTaskID, taskfsm.EvDockingStarted, nil); fireErr != nil {
			log.Logger.Errorf("There is an exception in updating the docking status of the Roller: %v! \n", fireErr)
		} else if !res.Applied {
			log.Logger.Warnf("roller docking transition ignored for main task %s: %+v", mainTask.MainTaskID, res)
		}
	}

	if !rollerStatus || !tcsStatus {
		rollerExhausted := !rollerStatus &&
			(!hasRoller || rollerAttempts >= taskmodel.TaskCommandDefaultMaxAttempts)
		tcsExhausted := !tcsStatus &&
			(!hasTcs || tcsAttempts >= taskmodel.TaskCommandDefaultMaxAttempts)
		if rollerExhausted || tcsExhausted {
			latestCommands, loadErr := svc.taskCommandRepo.GetCommandsByMainTask(ctx, mainTask.MainTaskID)
			if loadErr != nil {
				log.Logger.Errorf("Get task commands for main task %s failed: %v", mainTask.MainTaskID, loadErr)
				return
			}
			failedActions := map[string]bool{}
			if !rollerStatus {
				failedActions[taskmodel.TaskCommandActionDockRoller] = true
			}
			if !tcsStatus {
				failedActions[taskmodel.TaskCommandActionDockTcs] = true
			}
			reason := fmt.Sprintf("对接下发失败，自动中断主任务：rollerErr=%v，tcsErr=%v", rollerErrMsg, tcsErrMsg)
			svc.abortTaskWithCompensation(mainTask, latestCommands, failedActions, reason)
		}
		return
	}

	res, fireErr := svc.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvDockingStarted, map[string]interface{}{
		"docking_start": time.Now(),
	})
	if fireErr != nil {
		log.Logger.Errorf("There is an exception when updating the main task status to Docking: %v! \n", fireErr)
	} else if !res.Applied {
		log.Logger.Warnf("main docking transition ignored for %s: %+v", mainTask.MainTaskID, res)
	}
}

// 检查料口需要是否改变
func (svc *Service) checkPortDemandIsChange(mainTask taskmodel.MainTask) bool {
	port, _ := svc.portRepo.GetPortByPortID(mainTask.PortID)

	// 检查mainTask, port的Floors是否一样
	for _, mainTaskFloor := range mainTask.Floors {
		for _, portFloor := range port.Floors {
			if mainTaskFloor.Floor == portFloor.Floor && mainTaskFloor.TaskCall != portFloor.TaskCall {
				log.Logger.Infof("port's demand is change. mainTaskFloors = %v, portFloors = %v ", mainTask.Floors, port.Floors)
				return true
			}
		}
	}

	return false
}

// (1)重新计算相交的层数
// (2)发送取消roller、tcs设备原来的任务[数据库不取消] [设备任务取消不成功，也先继续执行]
// (3)重发任务给roller、tcs设备
// (4)更新tcsTask、mainTask表
// regenMidwareTask
func (svc *Service) regenMidwareTask(mainTask taskmodel.MainTask) bool {
	log.Logger.Infof("start regenMidwareTask for mainTask = %v", mainTask)
	worker, _ := svc.workerRepo.GetWorkerByAgvID(mainTask.AgvID)
	port, _ := svc.portRepo.GetPortByPortID(mainTask.PortID)

	var dispatchedFloors commonmodel.Floors // 重新计算需要做任务的floors

	var portDemandFloors commonmodel.Floors
	for _, portFloor := range port.Floors {
		if portFloor.TaskCall != global.TestNone {
			portDemandFloors = append(portDemandFloors, portFloor)
		}
	}

	var workerEmptyFloors commonmodel.Floors
	for _, workerFloor := range worker.Floors {
		if workerFloor.TaskCall == global.TestNone {
			workerEmptyFloors = append(workerEmptyFloors, workerFloor)
		}
	}

	// 重新计算相交的层数。mainTask、roller、port的floor
	if mainTask.TaskType == global.Feeding {
		dispatchedFloors = svc.bountyPool.FindCommon(portDemandFloors, worker.Floors)

		if len(dispatchedFloors) == 0 { //Worker没有可以上料的floor
			// 取消任务: mainTask.Status = 21后，会在另一个协程触发取消子任务的（agv、roller、tcs）
			if !svc.fireMainEvent(&mainTask, taskfsm.EvDemandMismatch, map[string]interface{}{"floors": port.Floors}) {
				log.Logger.Errorf("update mainTask.Status = 21 fail")
			}

			return false
		}
	} else if mainTask.TaskType == global.UnFeeding {
		for _, re := range portDemandFloors {
			for _, nf := range workerEmptyFloors {
				if re.Floor == nf.Floor && re.TaskCall != global.TestNg && re.TaskCall != global.TestNone {
					dispatchedFloors = append(dispatchedFloors, re)
				}
			}
		}

		if len(dispatchedFloors) == 0 { //说明当前Worker没有空位、或者料口没有叫料需求
			// 取消任务: mainTask.Status = 21后，会在另一个协程触发取消子任务的（agv、roller、tcs）
			if !svc.fireMainEvent(&mainTask, taskfsm.EvDemandMismatch, map[string]interface{}{"floors": port.Floors}) {
				log.Logger.Errorf("update mainTask.Status = 21 fail")
			}

			return false
		}
	} else if mainTask.TaskType == global.TestNgTaskDown {
		for _, re := range portDemandFloors {
			for _, nf := range workerEmptyFloors {
				if re.Floor == nf.Floor && re.Floor == "2" && re.TaskCall != global.TestNone { // 这里得相交上层才行
					dispatchedFloors = append(dispatchedFloors, re)
				}
			}
		}
		// 先派两层都是空的roller。假如原本下层有料，那人工修完切在线，会不知道下层料去哪里。并且下面相交，也只能交上层来处理ng料
		if len(workerEmptyFloors) != 2 || len(dispatchedFloors) == 0 {
			// 取消任务: mainTask.Status = 21后，会在另一个协程触发取消子任务的（agv、roller、tcs）
			if !svc.fireMainEvent(&mainTask, taskfsm.EvDemandMismatch, map[string]interface{}{"floors": port.Floors}) {
				log.Logger.Errorf("update mainTask.Status = 21 fail")
			}

			return false
		}
	} else {
		log.Logger.Errorf("Task type error: %v", mainTask.TaskType)
	}
	log.Logger.Infof("regenMidwareTask dispatchedFloors = %v, mainTask.TaskType = %v", dispatchedFloors, mainTask.TaskType)

	// 取消roller、tcs任务
	// todo 如果一直取消请求失败，(1)midware程序有问题。那需要完善 (2)网络挂了。那需要设备plc有设置超时，mcs没办法管。只能超出一定次数，标记该任务为失败
	if err := svc.roller.CancelRollerTask(mainTask.RollerID); err != nil {
		log.Logger.Errorf("The regenMidwareTask has been automatically cancelled, but the cancellation of the Roller task failed=>| %v", err)
	}
	if err := svc.tcs.CancelTcsTask(mainTask); err != nil {
		log.Logger.Errorf("The regenMidwareTask has been automatically cancelled, but the cancellation of the TCS task failed =>| %v", err)
	}

	// 更新mainTask【这里不能更新dispatchedFloors，不然就会无法触发进入该函数的条件】
	mainTask.RollerTaskID = ""
	mainTask.TcsTaskID = ""
	_ = svc.mainTaskRepo.UpdateMainTaskTODB(mainTask)

	//////////////////////////////////////////////////////////////////////
	// 重发一遍任务，针对roller和tcs
	// (1)初始化RollerTask、TcsTask的finishFloors
	var finishFloors taskmodel.FinishFloors
	for _, dFs := range dispatchedFloors {
		finishFloors = append(finishFloors, taskmodel.FinishFloor{
			Floor:        dFs.Floor,
			FinishStatus: "none",
		})
	}

	// (2)赋值任务参数
	var RollerTaskParam vo.RollerModelBody
	var TcsTaskParam vo.TcsModelBody
	switch mainTask.TaskType {
	case global.Feeding: // buffer上料
		RollerTaskParam = vo.RollerModelBody{
			MainTaskID:    mainTask.MainTaskID,
			RollerID:      mainTask.RollerID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: dispatchedFloors,
			FinishFloors:  finishFloors,
		}
		TcsTaskParam = vo.TcsModelBody{
			MainTaskID:    mainTask.MainTaskID,
			DeviceID:      mainTask.DeviceID,
			DeviceType:    mainTask.Caller,
			PortID:        mainTask.PortID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: dispatchedFloors,
			FinishFloors:  finishFloors,
		}
	case global.UnFeeding: //  buffer下料
		RollerTaskParam = vo.RollerModelBody{
			MainTaskID:    mainTask.MainTaskID,
			RollerID:      mainTask.RollerID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: dispatchedFloors,
			FinishFloors:  finishFloors,
		}
		TcsTaskParam = vo.TcsModelBody{
			MainTaskID:    mainTask.MainTaskID,
			DeviceID:      mainTask.DeviceID,
			DeviceType:    mainTask.Caller,
			PortID:        mainTask.PortID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: dispatchedFloors,
			FinishFloors:  finishFloors,
		}
	case global.TestNgTaskDown: //  buffer下ng料
		RollerTaskParam = vo.RollerModelBody{
			MainTaskID:    mainTask.MainTaskID,
			RollerID:      mainTask.RollerID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: dispatchedFloors,
			FinishFloors:  finishFloors,
		}
		TcsTaskParam = vo.TcsModelBody{
			MainTaskID:    mainTask.MainTaskID,
			DeviceID:      mainTask.DeviceID,
			DeviceType:    mainTask.Caller,
			PortID:        mainTask.PortID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: dispatchedFloors,
			FinishFloors:  finishFloors,
		}
	}

	// 生成roller、tcs任务
	var genTaskErrInfo vo.GenTaskErrInfo
	rollerTaskStatus, _, genTaskErrInfo := svc.roller.GenRollerTask(RollerTaskParam)
	if !rollerTaskStatus {
		log.Logger.Errorf("-------------regenMidwareTask Failed to generate the Roller task-------------------")
	}

	tcsTaskStatus, _, genTaskErrInfo := svc.tcs.GenTcsTask(TcsTaskParam)
	if !tcsTaskStatus {
		log.Logger.Errorf("-------------regenMidwareTask Failed to generate the Tcs task.-------------------")
	}

	if !rollerTaskStatus || !tcsTaskStatus {
		mainTask.RepeatCount = mainTask.RepeatCount + 1 // roller、tcs有一个没成功回复，就计数
		log.Logger.Errorf("After arriving at the material port, it was found that the material calling requirements were different. "+
			"The creation of the new subtask failed and an error occurred during execution. The current number of resends is:%v\n", mainTask.RepeatCount)

		// 更新mainTask.RepeatCount
		if err := svc.mainTaskRepo.UpdateMainTaskTODB(mainTask); err != nil {
			log.Logger.Errorf("The creation of the subtask failed, and the operation to update the resend count in the database also failed: %s\n", err.Error())
		}

		// 重发3次后,更新主任务状态为子任务创建失败
		if mainTask.RepeatCount > global.RepeatCount {
			// 取消子任务
			if flag := svc.CancelSubtasks(mainTask); !flag {
				log.Logger.Errorf("CancelSubtasks err: Cancel subtask failed!")
			}

			if res, fireErr := svc.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvSubtaskCreateFailed, nil); fireErr != nil {
				log.Logger.Errorf("After six resends, update the main task status to subtask creation failed %s\n", fireErr.Error())
			} else if !res.Applied {
				log.Logger.Warnf("subtask creation failure transition ignored: %+v", res)
			}

			mainTask.CancelReason = fmt.Sprintf("Abnormal status, automatically cancel the main task: mainTask.Status = %v。%v", global.FailCreateSubTasks, genTaskErrInfo.ErrInfo)
			if err := svc.mainTaskRepo.UpdateMainTaskTODB(mainTask); err != nil {
				log.Logger.Errorf("After six resends, update the main task status to subtask creation failed :%s\n", err.Error())
			}
			if res, fireErr := svc.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvSubtaskCreateFailedResolved, nil); fireErr != nil {
				log.Logger.Errorf("After six resends, update the main task status to Failed: %s\n", fireErr.Error())
			} else if !res.Applied {
				log.Logger.Warnf("subtask creation failure resolve ignored: %+v", res)
			}

			if genTaskErrInfo.ObjectType == global.Roller {
				rollerObject, _ := svc.rollerRepo.GetRollerByRollerID(genTaskErrInfo.ObjectID)
				rollerObject.EnableStatus = global.OFF
				_ = svc.rollerRepo.UpdateRollerTODB(rollerObject)
			} else if genTaskErrInfo.ObjectType == global.Agv {
				if mainTask.Caller == global.Buffer {
					buffer, _ := svc.bufferRepo.GetBufferByBufferID(mainTask.DeviceID)
					buffer.EnableStatus = global.OFF
					_ = svc.bufferRepo.UpdateBufferStatus(buffer)
				}

				if mainTask.Caller == global.Lifter {
					lifter, _ := svc.lifterRepo.GetLifterByLifterID(mainTask.DeviceID)
					lifter.EnableStatus = global.OFF
					_ = svc.lifterRepo.UpdateLifterStatusByLifterID(lifter)
				}
			} else if genTaskErrInfo.ObjectType == global.Buffer {
				buffer, _ := svc.bufferRepo.GetBufferByBufferID(genTaskErrInfo.ObjectID)
				buffer.EnableStatus = global.OFF
				_ = svc.bufferRepo.UpdateBufferStatus(buffer)
			} else if genTaskErrInfo.ObjectType == global.Lifter {
				lifter, _ := svc.lifterRepo.GetLifterByLifterID(genTaskErrInfo.ObjectID)
				lifter.EnableStatus = global.OFF
				_ = svc.lifterRepo.UpdateLifterStatusByLifterID(lifter)
			}

			//释放锁agv和Port的锁
			if ok := svc.ReleaseLock(mainTask); !ok {
				log.Logger.Errorf("ReleaseLock err")
			}
		}

		return false
	}

	// 更新mainTask、tcsTask的floors字段 (rollerTask没有floors字段，不需要更新)
	tcsTask, _ := svc.tcsTaskRepo.GetTcsTaskByMainTaskID(mainTask.MainTaskID)
	tcsTask.ExecuteFloors = dispatchedFloors
	tcsTask.FinishFloors = finishFloors
	_ = svc.tcsTaskRepo.UpdateTcsTaskTODB(tcsTask)

	rollerTask, _ := svc.rollerTaskRepo.GetRollerTaskByMainTaskID(mainTask.MainTaskID)
	rollerTask.ExecuteFloors = dispatchedFloors
	rollerTask.FinishFloors = finishFloors
	_ = svc.rollerTaskRepo.UpdateRollerTaskTODB(rollerTask)

	mainTask.Floors = port.Floors
	mainTask.ExecuteFloors = dispatchedFloors
	_ = svc.mainTaskRepo.UpdateMainTaskTODB(mainTask)
	if err := svc.mainTaskRepo.UpdateMainTaskRepeatCount(mainTask.MainTaskID, 0); err != nil {
		log.Logger.Errorf("Failed to reset repeat count for main task %s: %v", mainTask.MainTaskID, err)
	}

	// 剩下的交由原来逻辑去跑就行
	return true
}

func (svc *Service) deviceOfflineCheck(tcsTask taskmodel.TcsTask, mainTask taskmodel.MainTask) bool {
	if tcsTask.DeviceType == global.Lifter {
		lifter, _ := svc.lifterRepo.GetLifterByLifterID(tcsTask.DeviceID)
		if lifter.UsableStatus != 1 { // 如果离线，就取消任务
			if !svc.fireMainEvent(&mainTask, taskfsm.EvDeviceOffline, nil) {
				log.Logger.Errorf("update mainTask.Status = %v fail", global.AgvArrivedButDeviceOffline)
			}

			return true
		}
	} else if tcsTask.DeviceType == global.Buffer {
		buffer, _ := svc.bufferRepo.GetBufferByBufferID(tcsTask.DeviceID)
		if buffer.UsableStatus != 1 { // 如果离线，就取消任务
			if !svc.fireMainEvent(&mainTask, taskfsm.EvDeviceOffline, nil) {
				log.Logger.Errorf("update mainTask.Status = %v fail", global.AgvArrivedButDeviceOffline)
			}

			return true
		}
	}

	return false
}

func (svc *Service) deviceOfflineToOnline(tcsTask taskmodel.TcsTask, mainTask taskmodel.MainTask) (bool, error) {
	if mainTask.Caller == global.Buffer {
		var bufferTaskCode string

		// 针对buffer，用主动请求的方式，获取任务编号(lifter的所有状态回传是正常的)
		buffer, _ := svc.bufferRepo.GetBufferByBufferID(tcsTask.DeviceID)

		///////////////////////////////////////////////////////////////
		client := &http.Client{Timeout: global.HTTPTimeOut}
		url := fmt.Sprintf("http://%v:%v/api/v1/midware/info/getDeviceInfo", buffer.BufferIP, utils.TcsPort)
		jsonValue := fmt.Sprintf("reqCode=%v", utils.GenReqCode())

		req, err := http.NewRequest("GET", url, strings.NewReader(jsonValue))
		if err != nil {
			log.Logger.Errorf("http.NewRequest buffer-url: %v err: %v \n", url, err)
			return true, fmt.Errorf("http.NewRequest buffer-url: %v err: %v", url, err) // 其实返回true是想要重发设备任务生成
		}

		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			log.Logger.Errorf("Get-request buffer-url: %v err: %v \n", url, err)
			return true, fmt.Errorf("get-request buffer-url: %v err: %v", url, err) // 其实返回true是想要重发设备任务生成
		}
		defer resp.Body.Close()

		var bufferGetDeviceInfoDTO dto.BufferGetDeviceInfoDTO
		temp, _ := io.ReadAll(resp.Body)
		if err = json.Unmarshal(temp, &bufferGetDeviceInfoDTO); err != nil {
			log.Logger.Errorf("json.Unmarshal for dto.BufferGetDeviceInfoDTO err: %v \n", err)
			return true, fmt.Errorf("json.Unmarshal for dto.BufferGetDeviceInfoDTO err: %v", err) // 其实返回true是想要重发设备任务生成
		}
		///////////////////////////////////////////////////////////////

		if mainTask.TaskType == global.TestNgTaskDown || mainTask.TaskType == global.UnFeeding {
			// 获取buffer料口的任务单号
			// 只要有点长度的话，肯定不是空的。不是空的，就是正在进行的任务
			if len(bufferGetDeviceInfoDTO.Data.WriteTaskCode.FD22) >= 5 {
				bufferTaskCode = bufferGetDeviceInfoDTO.Data.WriteTaskCode.FD22
			}
			if len(bufferGetDeviceInfoDTO.Data.WriteTaskCode.FD21) >= 5 {
				bufferTaskCode = bufferGetDeviceInfoDTO.Data.WriteTaskCode.FD22
			}

		}
		if mainTask.TaskType == global.Feeding {
			// 获取buffer料口的任务单号
			// 只要有点长度的话，肯定不是空的。不是空的，就是正在进行的任务
			if len(bufferGetDeviceInfoDTO.Data.WriteTaskCode.FG12) >= 5 {
				bufferTaskCode = bufferGetDeviceInfoDTO.Data.WriteTaskCode.FG12
			}
			if len(bufferGetDeviceInfoDTO.Data.WriteTaskCode.FG11) >= 5 {
				bufferTaskCode = bufferGetDeviceInfoDTO.Data.WriteTaskCode.FG11
			}
		}

		if mainTask.TcsTaskID != bufferTaskCode { // 不同就重发
			var TcsTaskParam = vo.TcsModelBody{
				MainTaskID:    mainTask.MainTaskID,
				DeviceID:      mainTask.DeviceID,
				DeviceType:    mainTask.Caller,
				PortID:        mainTask.PortID,
				Floor:         mainTask.PortFloor,
				TaskType:      mainTask.TaskType,
				ExecuteFloors: tcsTask.ExecuteFloors,
				FinishFloors:  tcsTask.FinishFloors,
			}

			// 重发的逻辑
			tcsTaskStatus, _, _ := svc.tcs.GenTcsTask(TcsTaskParam)
			if !tcsTaskStatus {
				log.Logger.Errorf("-------------regenMidwareTask Failed to generate the TCS task------------------")
				return true, nil // 其实返回true是想要重发设备任务生成
			}
		}
	} else if mainTask.Caller == global.Lifter {
		lifterStatus, _ := svc.lifterStatusRepo.GetByLifterID(mainTask.DeviceID)

		if mainTask.TcsTaskID != lifterStatus.WriteTaskCode { // 不同就重发
			var TcsTaskParam = vo.TcsModelBody{
				MainTaskID:    mainTask.MainTaskID,
				DeviceID:      mainTask.DeviceID,
				DeviceType:    mainTask.Caller,
				PortID:        mainTask.PortID,
				Floor:         mainTask.PortFloor,
				TaskType:      mainTask.TaskType,
				ExecuteFloors: tcsTask.ExecuteFloors,
				FinishFloors:  tcsTask.FinishFloors,
			}

			// 重发的逻辑
			tcsTaskStatus, _, _ := svc.tcs.GenTcsTask(TcsTaskParam)
			if !tcsTaskStatus {
				log.Logger.Errorf("-------------regenMidwareTask Failed to generate the TCS task-------------------")
				return true, nil // 其实返回true是想要重发设备任务生成
			}
		}
	}

	return false, nil
}
