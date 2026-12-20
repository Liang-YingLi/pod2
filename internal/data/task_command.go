package data

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"pod2/global"
	"pod2/internal/biz/repair"
	"pod2/internal/biz/repo"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/basemodel"
	"pod2/internal/model/taskmodel"
)

type SubtaskCommit struct {
	db *gorm.DB
}

func NewSubtaskCommitRepo(database *gorm.DB) repo.SubtaskCommitRepo {
	return &SubtaskCommit{db: database}
}

func (s *SubtaskCommit) CommitGeneratedSubtasks(ctx context.Context, input repo.SubtaskCommitInput) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := createAgvTask(tx, input.Agv); err != nil {
			return &repo.SubtaskPersistError{Stage: repo.SubtaskStageAgv, TaskID: input.Agv.AgvTaskID, Err: err}
		}
		if err := createRollerTask(tx, input.Roller); err != nil {
			return &repo.SubtaskPersistError{Stage: repo.SubtaskStageRoller, TaskID: input.Roller.RollerTaskID, Err: err}
		}
		if err := createTcsTask(tx, input.Tcs); err != nil {
			return &repo.SubtaskPersistError{Stage: repo.SubtaskStageTcs, TaskID: input.Tcs.TcsTaskID, Err: err}
		}
		result, err := fire(tx, taskfsm.EntityMain, input.MainTaskID, taskfsm.EvSubtasksGenerated, map[string]interface{}{
			"agv_task_id":      input.Agv.AgvTaskID,
			"roller_task_id":   input.Roller.RollerTaskID,
			"tcs_task_id":      input.Tcs.TcsTaskID,
			"rcs_uuid":         input.RcsUUID,
			"roller_task_from": input.RollerTaskFrom,
			"tcs_task_from":    input.TcsTaskFrom,
			"rcs_start_time":   time.Now(),
		})
		if err != nil {
			return &repo.SubtaskPersistError{Stage: repo.SubtaskStageTransition, TaskID: input.MainTaskID, Err: err}
		}
		if !result.Applied {
			return &repo.SubtaskPersistError{
				Stage:  repo.SubtaskStageTransition,
				TaskID: input.MainTaskID,
				Err:    fmt.Errorf("main task %s Dispatched->AgvMoving transition rejected: %+v", input.MainTaskID, result),
			}
		}
		return nil
	})
}

func createAgvTask(tx *gorm.DB, input repo.SubtaskAgvInput) error {
	if input.AgvTaskID == "" {
		return fmt.Errorf("empty agv task code")
	}
	var agvTask taskmodel.AgvTask
	agvTask.AgvCode = input.AgvCode
	agvTask.AgvTaskID = input.AgvTaskID
	agvTask.MainTaskID = input.MainTaskID
	agvTask = taskfsm.NewAgvTask(agvTask)
	agvTask.TaskType = input.TaskType
	agvTask.Priority = input.Priority
	agvTask.StartTime = input.RcsStartTime
	agvTask.ManualRepairPosition = input.ManualRepairPosition
	agvTask.FromPosition = input.FromPosition
	agvTask.ToPosition = input.ToPosition
	agvTask.Path = input.Path
	agvTask.CreateTime = time.Now()
	agvTask.UpdateTime = time.Now()

	var repairArea basemodel.RepairArea
	if err := tx.Where("repair_location = ? AND deleted_time is NULL", agvTask.ManualRepairPosition.PositionCode).First(&repairArea).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	} else {
		if delta := repair.TaskNumDelta(agvTask.TaskType, agvTask.TaskStatus); delta != 0 {
			if err := tx.Model(&basemodel.RepairArea{}).
				Where("id = ?", repairArea.ID).
				Updates(map[string]interface{}{
					"task_num":    gorm.Expr("task_num + ?", delta),
					"update_time": time.Now(),
				}).Error; err != nil {
				return err
			}
		}
	}

	if err := tx.Create(&agvTask).Error; err != nil {
		return err
	}

	if err := tx.Model(&basemodel.Agv{}).Where("agv_id = ?", input.AgvCode).Update("lock", global.LOCK).Error; err != nil {
		return err
	}

	return nil
}

func createRollerTask(tx *gorm.DB, input repo.SubtaskRollerInput) error {
	if input.RollerTaskID == "" {
		return fmt.Errorf("empty roller task code")
	}
	var existing taskmodel.RollerTask
	if err := tx.Where("roller_task_id = ?", input.RollerTaskID).First(&existing).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	} else {
		return nil
	}

	var rollerTask taskmodel.RollerTask
	rollerTask.RollerID = input.RollerID
	rollerTask.RollerTaskID = input.RollerTaskID
	rollerTask = taskfsm.NewRollerTask(rollerTask)
	rollerTask.RollerTaskType = input.TaskType
	rollerTask.MainTaskID = input.MainTaskID
	rollerTask.ExecuteFloors = input.ExecuteFloors
	rollerTask.FinishFloors = input.FinishFloors
	rollerTask.CreateTime = time.Now()
	rollerTask.UpdateTime = time.Now()
	if err := tx.Create(&rollerTask).Error; err != nil {
		return err
	}

	return nil
}

func createTcsTask(tx *gorm.DB, input repo.SubtaskTcsInput) error {
	if input.TcsTaskID == "" {
		return fmt.Errorf("empty tcs task code")
	}
	var tcsTask taskmodel.TcsTask
	tcsTask.PortID = input.PortID
	tcsTask.TcsTaskID = input.TcsTaskID
	tcsTask.DeviceID = input.DeviceID
	tcsTask.DeviceType = input.DeviceType
	tcsTask = taskfsm.NewTcsTask(tcsTask)
	tcsTask.PortTaskType = input.TaskType
	tcsTask.ExecuteFloors = input.ExecuteFloors
	tcsTask.FinishFloors = input.FinishFloors
	tcsTask.MainTaskID = input.MainTaskID
	tcsTask.CreateTime = time.Now()
	tcsTask.UpdateTime = time.Now()
	if err := tx.Create(&tcsTask).Error; err != nil {
		return err
	}

	return nil
}
