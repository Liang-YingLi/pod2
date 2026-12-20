package taskhandler

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"pod2/global"
	"pod2/internal/biz/rcs"
	"pod2/internal/biz/repo"
	"pod2/internal/biz/roller"
	"pod2/internal/biz/tcs"
	"pod2/internal/model/taskmodel"
	"pod2/internal/model/vo"
	"pod2/log"
)

func (svc *Service) CheckAndGenMidWareTask() {
	mainTaskIDs, err := svc.mainTaskRepo.GetMainTaskIDsByStatus(global.AgvDispatched)
	if err != nil {
		log.Logger.Errorf("Get main tasks with status Dispatched failed: %v", err)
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
					log.Logger.Errorf("CheckAndGenMidWareTask panic, task %s: %v", taskID, r)
				}
			}()

			mainTask, err := svc.mainTaskRepo.GetMainTaskByID(taskID)
			if err != nil {
				log.Logger.Errorf("Get main task %s with status Dispatched failed: %v", taskID, err)
				return
			}
			if mainTask.MainTaskID == "" || mainTask.Status != global.AgvDispatched {
				return
			}
			svc.checkAndGenMidWareTask(mainTask)
		}(mainTaskID)
	}
	wg.Wait()
}

func (svc *Service) checkAndGenMidWareTask(mainTask taskmodel.MainTask) {
	ctx := context.Background()
	portObj, _ := svc.portRepo.GetPortByPortID(mainTask.PortID)
	repairArea, _ := svc.repairAreaRepo.GetRepairAreaWithMinTaskNum()

	var AgvTaskParam vo.AgvModelBody
	var RollerTaskParam vo.RollerModelBody
	var TcsTaskParam vo.TcsModelBody
	fromPosition := taskmodel.PositionCodePath{
		PositionCode: portObj.PortLocation,
		Type:         "00",
	}
	manualRepairPosition := taskmodel.PositionCodePath{
		PositionCode: repairArea.RepairLocation,
		Type:         "00",
	}

	var finishFloors taskmodel.FinishFloors
	for _, mainTaskEF := range mainTask.ExecuteFloors {
		finishFloors = append(finishFloors, taskmodel.FinishFloor{
			Floor:        mainTaskEF.Floor,
			FinishStatus: "none",
		})
	}

	switch mainTask.TaskType {
	case global.Feeding:
		AgvTaskParam = vo.AgvModelBody{
			MainTaskID:           mainTask.MainTaskID,
			FromPosition:         fromPosition,
			ManualRepairPosition: manualRepairPosition,
			ToPosition:           fromPosition,
			AgvCode:              mainTask.AgvID,
			TaskType:             mainTask.TaskType,
			Priority:             mainTask.Priority,
			ExecuteFloors:        mainTask.ExecuteFloors,
		}
		RollerTaskParam = vo.RollerModelBody{
			MainTaskID:    mainTask.MainTaskID,
			RollerID:      mainTask.RollerID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: mainTask.ExecuteFloors,
			FinishFloors:  finishFloors,
		}
		TcsTaskParam = vo.TcsModelBody{
			MainTaskID:    mainTask.MainTaskID,
			DeviceID:      mainTask.DeviceID,
			DeviceType:    mainTask.Caller,
			PortID:        mainTask.PortID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: mainTask.ExecuteFloors,
			FinishFloors:  finishFloors,
		}
	case global.UnFeeding:
		AgvTaskParam = vo.AgvModelBody{
			MainTaskID:           mainTask.MainTaskID,
			FromPosition:         fromPosition,
			ManualRepairPosition: manualRepairPosition,
			ToPosition:           fromPosition,
			AgvCode:              mainTask.AgvID,
			TaskType:             mainTask.TaskType,
			Priority:             mainTask.Priority,
			ExecuteFloors:        mainTask.ExecuteFloors,
		}
		RollerTaskParam = vo.RollerModelBody{
			MainTaskID:    mainTask.MainTaskID,
			RollerID:      mainTask.RollerID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: mainTask.ExecuteFloors,
			FinishFloors:  finishFloors,
		}
		TcsTaskParam = vo.TcsModelBody{
			MainTaskID:    mainTask.MainTaskID,
			DeviceID:      mainTask.DeviceID,
			DeviceType:    mainTask.Caller,
			PortID:        mainTask.PortID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: mainTask.ExecuteFloors,
			FinishFloors:  finishFloors,
		}
	case global.TestNgTaskDown:
		AgvTaskParam = vo.AgvModelBody{
			MainTaskID:           mainTask.MainTaskID,
			FromPosition:         fromPosition,
			ManualRepairPosition: manualRepairPosition,
			ToPosition:           manualRepairPosition,
			AgvCode:              mainTask.AgvID,
			TaskType:             mainTask.TaskType,
			Priority:             mainTask.Priority,
			ExecuteFloors:        mainTask.ExecuteFloors,
		}
		RollerTaskParam = vo.RollerModelBody{
			MainTaskID:    mainTask.MainTaskID,
			RollerID:      mainTask.RollerID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: mainTask.ExecuteFloors,
			FinishFloors:  finishFloors,
		}
		TcsTaskParam = vo.TcsModelBody{
			MainTaskID:    mainTask.MainTaskID,
			DeviceID:      mainTask.DeviceID,
			DeviceType:    mainTask.Caller,
			PortID:        mainTask.PortID,
			Floor:         mainTask.PortFloor,
			TaskType:      mainTask.TaskType,
			ExecuteFloors: mainTask.ExecuteFloors,
			FinishFloors:  finishFloors,
		}
	}

	agvPayload, err := json.Marshal(AgvTaskParam)
	if err != nil {
		log.Logger.Errorf("Marshal agv task params for main task %s failed: %v", mainTask.MainTaskID, err)
		return
	}
	rollerPayload, err := json.Marshal(RollerTaskParam)
	if err != nil {
		log.Logger.Errorf("Marshal roller task params for main task %s failed: %v", mainTask.MainTaskID, err)
		return
	}
	tcsPayload, err := json.Marshal(TcsTaskParam)
	if err != nil {
		log.Logger.Errorf("Marshal tcs task params for main task %s failed: %v", mainTask.MainTaskID, err)
		return
	}
	commandTime := time.Now()
	commands := []taskmodel.TaskCommand{
		{
			CommandKey:      mainTask.MainTaskID + ":" + taskmodel.TaskCommandActionCreateRoller,
			MainTaskID:      mainTask.MainTaskID,
			Stage:           taskmodel.TaskCommandStageGenerate,
			Action:          taskmodel.TaskCommandActionCreateRoller,
			TargetType:      "roller",
			TargetID:        RollerTaskParam.RollerID,
			IdempotencyCode: roller.NewRollerTaskCode(RollerTaskParam),
			Payload:         string(rollerPayload),
			Status:          taskmodel.TaskCommandStatusPending,
			NextRetryAt:     commandTime,
			CreatedAt:       commandTime,
			UpdatedAt:       commandTime,
		},
		{
			CommandKey:      mainTask.MainTaskID + ":" + taskmodel.TaskCommandActionCreateTcs,
			MainTaskID:      mainTask.MainTaskID,
			Stage:           taskmodel.TaskCommandStageGenerate,
			Action:          taskmodel.TaskCommandActionCreateTcs,
			TargetType:      "tcs",
			TargetID:        TcsTaskParam.DeviceID,
			IdempotencyCode: tcs.NewTcsTaskCode(TcsTaskParam),
			Payload:         string(tcsPayload),
			Status:          taskmodel.TaskCommandStatusPending,
			NextRetryAt:     commandTime,
			CreatedAt:       commandTime,
			UpdatedAt:       commandTime,
		},
		{
			CommandKey:      mainTask.MainTaskID + ":" + taskmodel.TaskCommandActionCreateAgv,
			MainTaskID:      mainTask.MainTaskID,
			Stage:           taskmodel.TaskCommandStageGenerate,
			Action:          taskmodel.TaskCommandActionCreateAgv,
			TargetType:      "agv",
			TargetID:        AgvTaskParam.AgvCode,
			IdempotencyCode: rcs.NewAgvTaskCode(),
			Payload:         string(agvPayload),
			Status:          taskmodel.TaskCommandStatusPending,
			NextRetryAt:     commandTime,
			CreatedAt:       commandTime,
			UpdatedAt:       commandTime,
		},
	}
	if err := svc.taskCommandRepo.CreateCommands(ctx, commands); err != nil {
		log.Logger.Errorf("Create generation commands for main task %s failed: %v", mainTask.MainTaskID, err)
		return
	}

	savedCommands, err := svc.taskCommandRepo.GetCommandsByMainTask(ctx, mainTask.MainTaskID)
	if err != nil {
		log.Logger.Errorf("Get task commands for main task %s failed: %v", mainTask.MainTaskID, err)
		return
	}
	var rollerCommand, tcsCommand, agvCommand taskmodel.TaskCommand
	var hasRoller, hasTcs, hasAgv bool
	for _, command := range savedCommands {
		if command.Stage != taskmodel.TaskCommandStageGenerate {
			continue
		}
		switch command.Action {
		case taskmodel.TaskCommandActionCreateRoller:
			rollerCommand, hasRoller = command, true
		case taskmodel.TaskCommandActionCreateTcs:
			tcsCommand, hasTcs = command, true
		case taskmodel.TaskCommandActionCreateAgv:
			agvCommand, hasAgv = command, true
		}
	}
	rollerTaskStatus := hasRoller && rollerCommand.Status == taskmodel.TaskCommandStatusSucceeded
	tcsTaskStatus := hasTcs && tcsCommand.Status == taskmodel.TaskCommandStatusSucceeded
	agvTaskStatus := hasAgv && agvCommand.Status == taskmodel.TaskCommandStatusSucceeded
	rollerAttempts := rollerCommand.Attempts
	tcsAttempts := tcsCommand.Attempts
	agvAttempts := agvCommand.Attempts
	var rollerErr, tcsErr, agvErr error

	var wg sync.WaitGroup
	if !rollerTaskStatus && hasRoller &&
		rollerCommand.Attempts < taskmodel.TaskCommandDefaultMaxAttempts {
		started, startErr := svc.taskCommandRepo.StartCommand(ctx, rollerCommand.ID, time.Now())
		if startErr != nil {
			log.Logger.Errorf("Start roller create command %d failed: %v", rollerCommand.ID, startErr)
		} else if started {
			rollerAttempts++
			wg.Add(1)
			go func(cmd taskmodel.TaskCommand) {
				defer wg.Done()
				ok, data, errInfo := svc.roller.GenRollerTaskWithCode(RollerTaskParam, cmd.IdempotencyCode)
				rollerTaskStatus = ok
				if ok {
					content, _ := json.Marshal(data)
					if err := svc.taskCommandRepo.MarkCommandSucceeded(ctx, cmd.ID, string(content)); err != nil {
						log.Logger.Errorf("Mark roller create command %d succeeded failed: %v", cmd.ID, err)
					}
				} else {
					if errInfo.ErrInfo != nil {
						rollerErr = errInfo.ErrInfo
					} else if errInfo.ObjectType != "" || errInfo.ObjectID != "" {
						rollerErr = fmt.Errorf("generate %s %s failed", errInfo.ObjectType, errInfo.ObjectID)
					} else {
						rollerErr = fmt.Errorf("generate roller task failed")
					}
					if err := svc.taskCommandRepo.MarkCommandRetry(ctx, cmd.ID, rollerErr.Error(), time.Now()); err != nil {
						log.Logger.Errorf("Mark roller create command %d retry failed: %v", cmd.ID, err)
					}
				}
			}(rollerCommand)
		}
	}
	if !tcsTaskStatus && hasTcs &&
		tcsCommand.Attempts < taskmodel.TaskCommandDefaultMaxAttempts {
		started, startErr := svc.taskCommandRepo.StartCommand(ctx, tcsCommand.ID, time.Now())
		if startErr != nil {
			log.Logger.Errorf("Start tcs create command %d failed: %v", tcsCommand.ID, startErr)
		} else if started {
			tcsAttempts++
			wg.Add(1)
			go func(cmd taskmodel.TaskCommand) {
				defer wg.Done()
				ok, data, errInfo := svc.tcs.GenTcsTaskWithCode(TcsTaskParam, cmd.IdempotencyCode)
				tcsTaskStatus = ok
				if ok {
					content, _ := json.Marshal(data)
					if err := svc.taskCommandRepo.MarkCommandSucceeded(ctx, cmd.ID, string(content)); err != nil {
						log.Logger.Errorf("Mark tcs create command %d succeeded failed: %v", cmd.ID, err)
					}
				} else {
					if errInfo.ErrInfo != nil {
						tcsErr = errInfo.ErrInfo
					} else if errInfo.ObjectType != "" || errInfo.ObjectID != "" {
						tcsErr = fmt.Errorf("generate %s %s failed", errInfo.ObjectType, errInfo.ObjectID)
					} else {
						tcsErr = fmt.Errorf("generate tcs task failed")
					}
					if err := svc.taskCommandRepo.MarkCommandRetry(ctx, cmd.ID, tcsErr.Error(), time.Now()); err != nil {
						log.Logger.Errorf("Mark tcs create command %d retry failed: %v", cmd.ID, err)
					}
				}
			}(tcsCommand)
		}
	}
	wg.Wait()

	if !rollerTaskStatus || !tcsTaskStatus {
		rollerExhausted := !rollerTaskStatus &&
			(!hasRoller || rollerAttempts >= taskmodel.TaskCommandDefaultMaxAttempts)
		tcsExhausted := !tcsTaskStatus &&
			(!hasTcs || tcsAttempts >= taskmodel.TaskCommandDefaultMaxAttempts)
		if rollerExhausted || tcsExhausted {
			latestCommands, loadErr := svc.taskCommandRepo.GetCommandsByMainTask(ctx, mainTask.MainTaskID)
			if loadErr != nil {
				log.Logger.Errorf("Get task commands for main task %s failed: %v", mainTask.MainTaskID, loadErr)
				return
			}
			failedActions := map[string]bool{}
			if !rollerTaskStatus {
				failedActions[taskmodel.TaskCommandActionCreateRoller] = true
			}
			if !tcsTaskStatus {
				failedActions[taskmodel.TaskCommandActionCreateTcs] = true
			}
			reason := fmt.Sprintf("子任务创建失败，自动中断主任务：roller=%v，tcs=%v", rollerErr, tcsErr)
			svc.abortTaskWithCompensation(mainTask, latestCommands, failedActions, reason)
		}
		return
	}

	if !agvTaskStatus && hasAgv &&
		agvCommand.Attempts < taskmodel.TaskCommandDefaultMaxAttempts {
		started, startErr := svc.taskCommandRepo.StartCommand(ctx, agvCommand.ID, time.Now())
		if startErr != nil {
			log.Logger.Errorf("Start agv create command %d failed: %v", agvCommand.ID, startErr)
		} else if started {
			agvAttempts++
			ok, data, errInfo := svc.rcs.GenAgvTaskWithCode(AgvTaskParam, agvCommand.IdempotencyCode)
			agvTaskStatus = ok
			if ok {
				content, _ := json.Marshal(data)
				if err := svc.taskCommandRepo.MarkCommandSucceeded(ctx, agvCommand.ID, string(content)); err != nil {
					log.Logger.Errorf("Mark agv create command %d succeeded failed: %v", agvCommand.ID, err)
				}
			} else {
				if errInfo.ErrInfo != nil {
					agvErr = errInfo.ErrInfo
				} else if errInfo.ObjectType != "" || errInfo.ObjectID != "" {
					agvErr = fmt.Errorf("generate %s %s failed", errInfo.ObjectType, errInfo.ObjectID)
				} else {
					agvErr = fmt.Errorf("generate agv task failed")
				}
				if err := svc.taskCommandRepo.MarkCommandRetry(ctx, agvCommand.ID, agvErr.Error(), time.Now()); err != nil {
					log.Logger.Errorf("Mark agv create command %d retry failed: %v", agvCommand.ID, err)
				}
			}
		}
	}
	if !agvTaskStatus {
		if !hasAgv || agvAttempts >= taskmodel.TaskCommandDefaultMaxAttempts {
			latestCommands, loadErr := svc.taskCommandRepo.GetCommandsByMainTask(ctx, mainTask.MainTaskID)
			if loadErr != nil {
				log.Logger.Errorf("Get task commands for main task %s failed: %v", mainTask.MainTaskID, loadErr)
				return
			}
			failedActions := map[string]bool{taskmodel.TaskCommandActionCreateAgv: true}
			reason := fmt.Sprintf("子任务创建失败，自动中断主任务：agv=%v", agvErr)
			svc.abortTaskWithCompensation(mainTask, latestCommands, failedActions, reason)
		}
		return
	}

	svc.rcs.CancelIdleScheduleAgvTask(AgvTaskParam)
	latestCommands, err := svc.taskCommandRepo.GetCommandsByMainTask(ctx, mainTask.MainTaskID)
	if err != nil {
		log.Logger.Errorf("Get task commands for main task %s failed: %v", mainTask.MainTaskID, err)
		return
	}
	resultByAction := map[string]taskmodel.TaskCommand{}
	for _, command := range latestCommands {
		if command.Stage == taskmodel.TaskCommandStageGenerate {
			resultByAction[command.Action] = command
		}
	}
	createRoller, ok := resultByAction[taskmodel.TaskCommandActionCreateRoller]
	if !ok {
		log.Logger.Errorf("Main task %s missing create_roller command", mainTask.MainTaskID)
		return
	}
	createTcs, ok := resultByAction[taskmodel.TaskCommandActionCreateTcs]
	if !ok {
		log.Logger.Errorf("Main task %s missing create_tcs command", mainTask.MainTaskID)
		return
	}
	createAgv, ok := resultByAction[taskmodel.TaskCommandActionCreateAgv]
	if !ok {
		log.Logger.Errorf("Main task %s missing create_agv command", mainTask.MainTaskID)
		return
	}
	var updateRoller roller.UpdateRollerTask
	if err := json.Unmarshal([]byte(createRoller.Result), &updateRoller); err != nil {
		log.Logger.Errorf("Parse create_roller result for %s failed: %v", mainTask.MainTaskID, err)
		return
	}
	var updateTcs tcs.UpdateTcsTask
	if err := json.Unmarshal([]byte(createTcs.Result), &updateTcs); err != nil {
		log.Logger.Errorf("Parse create_tcs result for %s failed: %v", mainTask.MainTaskID, err)
		return
	}
	var updateAgv rcs.UpdateAgvTask
	if err := json.Unmarshal([]byte(createAgv.Result), &updateAgv); err != nil {
		log.Logger.Errorf("Parse create_agv result for %s failed: %v", mainTask.MainTaskID, err)
		return
	}
	if err := svc.taskCommitRepo.CommitGeneratedSubtasks(context.Background(), repo.SubtaskCommitInput{
		MainTaskID:     mainTask.MainTaskID,
		RcsUUID:        createAgv.IdempotencyCode,
		RollerTaskFrom: createRoller.IdempotencyCode,
		TcsTaskFrom:    createTcs.IdempotencyCode,
		Agv: repo.SubtaskAgvInput{
			AgvCode:              updateAgv.AgvCode,
			RcsStartTime:         updateAgv.RcsStartTime,
			AgvTaskID:            updateAgv.AgvTaskCodeForm,
			TaskType:             updateAgv.TaskType,
			Priority:             updateAgv.Priority,
			ManualRepairPosition: updateAgv.ManualRepairPosition,
			FromPosition:         updateAgv.FromPosition,
			ToPosition:           updateAgv.ToPosition,
			Path:                 updateAgv.Path,
			MainTaskID:           updateAgv.MainTaskID,
		},
		Roller: repo.SubtaskRollerInput{
			MainTaskID:    updateRoller.MainTaskID,
			RollerID:      updateRoller.RollerID,
			RollerTaskID:  updateRoller.RollerTaskCodeForm,
			TaskType:      updateRoller.TaskType,
			ExecuteFloors: updateRoller.ExecuteFloors,
			FinishFloors:  updateRoller.FinishFloors,
		},
		Tcs: repo.SubtaskTcsInput{
			MainTaskID:    updateTcs.MainTaskID,
			DeviceID:      updateTcs.DeviceID,
			DeviceType:    updateTcs.DeviceType,
			PortID:        updateTcs.PortID,
			TcsTaskID:     updateTcs.TcsTaskCodeForm,
			TaskType:      updateTcs.TaskType,
			ExecuteFloors: updateTcs.ExecuteFloors,
			FinishFloors:  updateTcs.FinishFloors,
		},
	}); err != nil {
		log.Logger.Errorf("Commit generated subtasks for main task %s failed: %v", mainTask.MainTaskID, err)
	}
}
