package taskhandler

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"pod2/global"
	"pod2/internal/biz/rcs"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/taskmodel"
	"pod2/log"
)

type cancelCommandMeta struct {
	RestoreEnable bool   `json:"restoreEnable"`
	DeviceType    string `json:"deviceType"`
	DeviceID      string `json:"deviceId"`
}

func (svc *Service) getDeviceEnabled(deviceType, deviceID string) (bool, error) {
	switch deviceType {
	case global.Roller:
		rollerObj, err := svc.rollerRepo.GetRollerByRollerID(deviceID)
		if err != nil {
			return false, err
		}
		return rollerObj.EnableStatus == global.ON, nil
	case global.Buffer:
		buffer, err := svc.bufferRepo.GetBufferByBufferID(deviceID)
		if err != nil {
			return false, err
		}
		return buffer.EnableStatus == global.ON, nil
	case global.Lifter:
		lifter, err := svc.lifterRepo.GetLifterByLifterID(deviceID)
		if err != nil {
			return false, err
		}
		return lifter.EnableStatus == global.ON, nil
	default:
		return false, fmt.Errorf("unsupported device type %s", deviceType)
	}
}

func (svc *Service) setDeviceEnabled(deviceType, deviceID string, enabled bool) error {
	switch deviceType {
	case global.Roller:
		rollerObj, err := svc.rollerRepo.GetRollerByRollerID(deviceID)
		if err != nil {
			return err
		}
		if enabled {
			rollerObj.EnableStatus = global.ON
		} else {
			rollerObj.EnableStatus = global.OFF
		}
		return svc.rollerRepo.UpdateRollerTODB(rollerObj)
	case global.Buffer:
		buffer, err := svc.bufferRepo.GetBufferByBufferID(deviceID)
		if err != nil {
			return err
		}
		if enabled {
			buffer.EnableStatus = global.ON
		} else {
			buffer.EnableStatus = global.OFF
		}
		return svc.bufferRepo.UpdateBufferStatus(buffer)
	case global.Lifter:
		lifter, err := svc.lifterRepo.GetLifterByLifterID(deviceID)
		if err != nil {
			return err
		}
		if enabled {
			lifter.EnableStatus = global.ON
		} else {
			lifter.EnableStatus = global.OFF
		}
		return svc.lifterRepo.UpdateLifterStatusByLifterID(lifter)
	default:
		return fmt.Errorf("unsupported device type %s", deviceType)
	}
}

func (svc *Service) cancelTargetInfo(mainTask taskmodel.MainTask, target string, commands []taskmodel.TaskCommand) (code, targetID, deviceType, deviceID string, err error) {
	createCommandByAction := make(map[string]taskmodel.TaskCommand)
	for _, command := range commands {
		if command.Stage == taskmodel.TaskCommandStageGenerate {
			createCommandByAction[command.Action] = command
		}
	}
	switch target {
	case "roller":
		command := createCommandByAction[taskmodel.TaskCommandActionCreateRoller]
		code = command.IdempotencyCode
		if code == "" {
			code = mainTask.RollerTaskFrom
		}
		if code == "" {
			code = mainTask.RollerTaskID
		}
		targetID = mainTask.RollerID
		deviceType = global.Roller
		deviceID = mainTask.RollerID
	case "tcs":
		command := createCommandByAction[taskmodel.TaskCommandActionCreateTcs]
		code = command.IdempotencyCode
		if code == "" {
			code = mainTask.TcsTaskFrom
		}
		if code == "" {
			code = mainTask.TcsTaskID
		}
		targetID = mainTask.DeviceID
		deviceType = mainTask.Caller
		deviceID = mainTask.DeviceID
	case "agv":
		code = mainTask.AgvTaskID
		if command, ok := createCommandByAction[taskmodel.TaskCommandActionCreateAgv]; ok {
			if command.Result != "" {
				var updateAgv rcs.UpdateAgvTask
				if json.Unmarshal([]byte(command.Result), &updateAgv) == nil && updateAgv.AgvTaskCodeForm != "" {
					code = updateAgv.AgvTaskCodeForm
				}
			}
			if code == "" {
				code = command.IdempotencyCode
			}
		}
		targetID = mainTask.AgvID
		deviceType = global.Agv
		deviceID = mainTask.AgvID
	default:
		return "", "", "", "", fmt.Errorf("unsupported cancel target %s", target)
	}
	if targetID == "" {
		return "", "", "", "", fmt.Errorf("empty target id for %s", target)
	}
	if code == "" {
		return "", "", "", "", fmt.Errorf("empty task code for %s", target)
	}
	return code, targetID, deviceType, deviceID, nil
}

// abortTaskWithCompensation 是补偿入口，幂等由命令表的固定 CommandKey 和 OnConflict DoNothing 保证：
// 1) 只对所有真正尝试过的目标做补偿；
// 2) 已有 cancel_* 命令直接复用，新命令复用创建时的 IdempotencyCode；
// 3) 故障侧设备置 OFF，健康侧保留恢复标记；
// 4) 未完成的正向命令标 cancelled，主任务转 Failed；
// 5) 取消命令的执行和最多 3 次重试由 ProcessCancelCommands 负责。
func (svc *Service) abortTaskWithCompensation(mainTask taskmodel.MainTask, commands []taskmodel.TaskCommand, failedActions map[string]bool, reason string) {
	ctx := context.Background()
	log.Logger.Warnf("Abort main task %s with compensation: %s", mainTask.MainTaskID, reason)

	// 已有取消命令按 action 建索引，后续直接复用，避免重复创建。
	cancelCommandByAction := make(map[string]taskmodel.TaskCommand)
	for _, command := range commands {
		if command.Stage == taskmodel.TaskCommandStageCancel {
			cancelCommandByAction[command.Action] = command
		}
	}
	// 只补偿真正发过请求的目标：Attempts > 0。
	targetAttempted := map[string]bool{}
	for _, command := range commands {
		if command.Stage != taskmodel.TaskCommandStageGenerate && command.Stage != taskmodel.TaskCommandStageDock {
			continue
		}
		if command.Attempts > 0 {
			targetAttempted[command.TargetType] = true
		}
	}

	targetFaulty := map[string]bool{
		"roller": failedActions[taskmodel.TaskCommandActionCreateRoller] || failedActions[taskmodel.TaskCommandActionDockRoller],
		"tcs":    failedActions[taskmodel.TaskCommandActionCreateTcs] || failedActions[taskmodel.TaskCommandActionDockTcs],
		"agv":    failedActions[taskmodel.TaskCommandActionCreateAgv],
	}
	cancelAction := map[string]string{
		"roller": taskmodel.TaskCommandActionCancelRoller,
		"tcs":    taskmodel.TaskCommandActionCancelTcs,
		"agv":    taskmodel.TaskCommandActionCancelAgv,
	}

	cancelMetas := map[string]cancelCommandMeta{}
	newCommands := make([]taskmodel.TaskCommand, 0)
	// 已有取消命令复用；没有则为尝试过的目标新建 cancel_* 命令。
	for _, target := range []string{"roller", "tcs", "agv"} {
		action := cancelAction[target]
		existing, hasExisting := cancelCommandByAction[action]
		if !targetAttempted[target] && !hasExisting {
			continue
		}
		if hasExisting {
			var existingMeta cancelCommandMeta
			if existing.Payload != "" {
				_ = json.Unmarshal([]byte(existing.Payload), &existingMeta)
			}
			cancelMetas[action] = existingMeta
			continue
		}
		code, targetID, deviceType, deviceID, err := svc.cancelTargetInfo(mainTask, target, commands)
		if err != nil {
			log.Logger.Errorf("Abort task %s: resolve cancel target %s failed: %v", mainTask.MainTaskID, target, err)
			continue
		}
		restore := false
		if !targetFaulty[target] && (target == "roller" || target == "tcs") {
			enabled, enabledErr := svc.getDeviceEnabled(deviceType, deviceID)
			if enabledErr == nil && enabled {
				restore = true
			}
		}
		meta := cancelCommandMeta{RestoreEnable: restore, DeviceType: deviceType, DeviceID: deviceID}
		payload, _ := json.Marshal(meta)
		commandTime := time.Now()
		newCommands = append(newCommands, taskmodel.TaskCommand{
			CommandKey:      mainTask.MainTaskID + ":" + action,
			MainTaskID:      mainTask.MainTaskID,
			Stage:           taskmodel.TaskCommandStageCancel,
			Action:          action,
			TargetType:      target,
			TargetID:        targetID,
			IdempotencyCode: code,
			Payload:         string(payload),
			Status:          taskmodel.TaskCommandStatusPending,
			NextRetryAt:     commandTime,
			CreatedAt:       commandTime,
			UpdatedAt:       commandTime,
		})
		cancelMetas[action] = meta
	}

	if len(newCommands) > 0 {
		// command_key 唯一 + OnConflict DoNothing，重复中止不会产生重复取消命令。
		if err := svc.taskCommandRepo.CreateCommands(ctx, newCommands); err != nil {
			log.Logger.Errorf("Abort task %s: create cancel commands failed: %v", mainTask.MainTaskID, err)
			return
		}
	}

	// 故障侧锁 OFF；健康侧先保持 OFF，取消成功后由补偿重试循环恢复。
	if targetFaulty["roller"] {
		if err := svc.setDeviceEnabled(global.Roller, mainTask.RollerID, false); err != nil {
			log.Logger.Errorf("Abort task %s: lock roller %s failed: %v", mainTask.MainTaskID, mainTask.RollerID, err)
		}
	}
	if targetFaulty["tcs"] {
		if err := svc.setDeviceEnabled(mainTask.Caller, mainTask.DeviceID, false); err != nil {
			log.Logger.Errorf("Abort task %s: lock tcs device %s failed: %v", mainTask.MainTaskID, mainTask.DeviceID, err)
		}
	}
	for target, action := range cancelAction {
		meta, ok := cancelMetas[action]
		if !ok || !meta.RestoreEnable || targetFaulty[target] {
			continue
		}
		if err := svc.setDeviceEnabled(meta.DeviceType, meta.DeviceID, false); err != nil {
			log.Logger.Errorf("Abort task %s: hold device %s failed: %v", mainTask.MainTaskID, meta.DeviceID, err)
		}
	}

	svc.markSubtasksFailedForAbort(mainTask)

	// 未完成的正向命令标记 cancelled，避免继续发送。
	for _, command := range commands {
		if command.Stage != taskmodel.TaskCommandStageGenerate && command.Stage != taskmodel.TaskCommandStageDock {
			continue
		}
		switch command.Status {
		case taskmodel.TaskCommandStatusPending, taskmodel.TaskCommandStatusRetry, taskmodel.TaskCommandStatusProcessing:
			if err := svc.taskCommandRepo.MarkCommandCancelled(ctx, command.ID, reason); err != nil {
				log.Logger.Errorf("Abort task %s: cancel forward command %s failed: %v", mainTask.MainTaskID, command.Action, err)
			}
		}
	}

	if !svc.fireMainEvent(&mainTask, taskfsm.EvSubtaskCreateFailed, map[string]interface{}{"cancel_reason": reason}) {
		log.Logger.Errorf("Abort task %s: transition to %s failed", mainTask.MainTaskID, global.FailCreateSubTasks)
		return
	}
	if !svc.fireMainEvent(&mainTask, taskfsm.EvSubtaskCreateFailedResolved, nil) {
		log.Logger.Errorf("Abort task %s: transition to Failed failed", mainTask.MainTaskID)
	}
	if len(cancelMetas) == 0 && len(targetAttempted) == 0 {
		if ok := svc.ReleaseLock(mainTask); !ok {
			log.Logger.Errorf("Abort task %s: release lock failed", mainTask.MainTaskID)
		}
	}
}

func (svc *Service) markSubtasksFailedForAbort(mainTask taskmodel.MainTask) {
	tcsTask, _ := svc.tcsTaskRepo.GetTcsTaskByMainTaskID(mainTask.MainTaskID)
	if tcsTask.TcsTaskID != "" && tcsTask.PortTaskStatus != global.Failed {
		if !svc.fireTcsEvent(&tcsTask, taskfsm.EvCancelled, nil) {
			log.Logger.Errorf("Abort task %s: mark tcs task failed failed", mainTask.MainTaskID)
		}
	}
	rollerTask, _ := svc.rollerTaskRepo.GetRollerTaskByMainTaskID(mainTask.MainTaskID)
	if rollerTask.RollerTaskID != "" && rollerTask.RollerTaskStatus != global.Failed {
		if !svc.fireRollerEvent(&rollerTask, taskfsm.EvCancelled, nil) {
			log.Logger.Errorf("Abort task %s: mark roller task failed failed", mainTask.MainTaskID)
		}
	}
	agvTask, _ := svc.agvTaskRepo.GetAgvTaskByMainTaskID(mainTask.MainTaskID)
	if agvTask.AgvTaskID != "" && agvTask.TaskStatus != global.Failed {
		if err := svc.repair.AreaWithAgvUpdata(agvTask, taskfsm.EvCancelled, nil); err != nil {
			log.Logger.Errorf("Abort task %s: mark agv task failed failed: %v", mainTask.MainTaskID, err)
		}
	}
}
