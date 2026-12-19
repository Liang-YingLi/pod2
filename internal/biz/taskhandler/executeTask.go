package taskhandler

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"pod2/internal/biz/repo"
	"pod2/internal/biz/roller"
	"pod2/internal/biz/tcs"
	"pod2/internal/model/vo"
	"pod2/log"
)

func (svc *Service) Execute(agvBody vo.AgvModelBody, rollerBody vo.RollerModelBody, portBody vo.TcsModelBody) (bool, vo.GenTaskErrInfo) {
	var (
		wg                   sync.WaitGroup
		rollerTaskStatus     bool
		updateRollerTaskData roller.UpdateRollerTask
		rollerErrInfo        vo.GenTaskErrInfo
		tcsTaskStatus        bool
		updateTcsTaskData    tcs.UpdateTcsTask
		tcsErrInfo           vo.GenTaskErrInfo
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		rollerTaskStatus, updateRollerTaskData, rollerErrInfo = svc.roller.GenRollerTask(rollerBody)
	}()
	go func() {
		defer wg.Done()
		tcsTaskStatus, updateTcsTaskData, tcsErrInfo = svc.tcs.GenTcsTask(portBody)
	}()
	wg.Wait()

	if !rollerTaskStatus {
		log.Logger.Errorf("-------------Failed to generate the Roller task-------------------")
		return false, rollerErrInfo
	}
	if !tcsTaskStatus {
		log.Logger.Errorf("-------------Failed to generate the Tcs task-------------------")
		return false, tcsErrInfo
	}

	agvTaskStatus, updateAgvTaskData, agvErrInfo := svc.rcs.GenAgvTask(agvBody)
	if !agvTaskStatus {
		log.Logger.Errorf("-------------Failed to generate the Agv task.-------------------")
		return false, agvErrInfo
	}

	svc.rcs.CancelIdleScheduleAgvTask(agvBody)

	// 子任务记录与主任务状态必须在同一个事务里落库，避免主任务流转被并发
	// 取消/重置拒绝后留下孤儿记录。
	err := svc.taskCommitRepo.CommitGeneratedSubtasks(context.Background(), repo.SubtaskCommitInput{
		MainTaskID: updateAgvTaskData.MainTaskID,
		Agv: repo.SubtaskAgvInput{
			AgvCode:              updateAgvTaskData.AgvCode,
			RcsStartTime:         updateAgvTaskData.RcsStartTime,
			AgvTaskID:            updateAgvTaskData.AgvTaskCodeForm,
			TaskType:             updateAgvTaskData.TaskType,
			Priority:             updateAgvTaskData.Priority,
			ManualRepairPosition: updateAgvTaskData.ManualRepairPosition,
			FromPosition:         updateAgvTaskData.FromPosition,
			ToPosition:           updateAgvTaskData.ToPosition,
			Path:                 updateAgvTaskData.Path,
			MainTaskID:           updateAgvTaskData.MainTaskID,
		},
		Roller: repo.SubtaskRollerInput{
			MainTaskID:    updateRollerTaskData.MainTaskID,
			RollerID:      updateRollerTaskData.RollerID,
			RollerTaskID:  updateRollerTaskData.RollerTaskCodeForm,
			TaskType:      updateRollerTaskData.TaskType,
			ExecuteFloors: updateRollerTaskData.ExecuteFloors,
			FinishFloors:  updateRollerTaskData.FinishFloors,
		},
		Tcs: repo.SubtaskTcsInput{
			MainTaskID:    updateTcsTaskData.MainTaskID,
			DeviceID:      updateTcsTaskData.DeviceID,
			DeviceType:    updateTcsTaskData.DeviceType,
			PortID:        updateTcsTaskData.PortID,
			TcsTaskID:     updateTcsTaskData.TcsTaskCodeForm,
			TaskType:      updateTcsTaskData.TaskType,
			ExecuteFloors: updateTcsTaskData.ExecuteFloors,
			FinishFloors:  updateTcsTaskData.FinishFloors,
		},
	})
	if err != nil {
		log.Logger.Errorf("Failed to persist generated subtasks: %v", err)
		var persistErr *repo.SubtaskPersistError
		if !errors.As(err, &persistErr) {
			return false, vo.GenTaskErrInfo{ErrInfo: err}
		}
		var errInfo error
		switch persistErr.Stage {
		case repo.SubtaskStageAgv:
			errInfo = fmt.Errorf("persist agv_task %s: %w", persistErr.TaskID, persistErr.Err)
		case repo.SubtaskStageRoller:
			errInfo = fmt.Errorf("persist roller_task %s: %w", persistErr.TaskID, persistErr.Err)
		case repo.SubtaskStageTcs:
			errInfo = fmt.Errorf("persist tcs_task %s: %w", persistErr.TaskID, persistErr.Err)
		default:
			errInfo = persistErr.Err
		}
		return false, vo.GenTaskErrInfo{ErrInfo: errInfo}
	}

	return true, vo.GenTaskErrInfo{}
}
