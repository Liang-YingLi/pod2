package taskhandler

import (
	"context"
	"errors"
	"fmt"

	"pod2/internal/biz/repo"
	"pod2/internal/model/vo"
	"pod2/log"
)

func (svc *Service) Execute(agvBody vo.AgvModelBody, rollerBody vo.RollerModelBody, portBody vo.TcsModelBody) (bool, vo.GenTaskErrInfo) {
	// 1 生成 Roller任务, 向 roller_task 数据库新增 ,并设置状态：Ready。返回成功与否
	var genTaskErrInfo vo.GenTaskErrInfo
	rollerTaskStatus, updateRollerTaskData, genTaskErrInfo := svc.roller.GenRollerTask(rollerBody)
	if !rollerTaskStatus {
		log.Logger.Errorf("-------------Failed to generate the Roller task-------------------")
		return false, genTaskErrInfo
	}

	// 2 生成 Tcs任务, , 向 tcs_task 新增，并设置状态：Ready。返回成功与否
	tcsTaskStatus, updateTcsTaskData, genTaskErrInfo := svc.tcs.GenTcsTask(portBody)
	if !tcsTaskStatus {
		log.Logger.Errorf("-------------Failed to generate the Tcs task-------------------")
		return false, genTaskErrInfo
	}

	// 3 判断当前分配的AGV是否可移动 生成 AGV任务，返回成功与否
	agvTaskStatus, updateAgvTaskData, genTaskErrInfo := svc.rcs.GenAgvTask(agvBody)
	if !agvTaskStatus {
		log.Logger.Errorf("-------------Failed to generate the Agv task.-------------------")
		return false, genTaskErrInfo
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

	return true, genTaskErrInfo
}
