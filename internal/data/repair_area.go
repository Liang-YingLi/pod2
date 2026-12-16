package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"pod2/internal/biz/repair"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/basemodel"
	"pod2/internal/model/taskmodel"
)

type AgvTransition struct {
	db *gorm.DB
}

func NewAgvTransitionRepo(database *gorm.DB) repair.AgvTransitionRepo {
	return &AgvTransition{db: database}
}

func (s *AgvTransition) AdvanceAgvTask(ctx context.Context, agvTask taskmodel.AgvTask, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	var result taskfsm.Result
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		result, err = fire(tx, taskfsm.AgvMachine(), agvTask.AgvTaskID, event, fields)
		if err != nil {
			return err
		}
		if !result.Applied {
			return nil
		}

		delta := repair.TaskNumDelta(agvTask.TaskType, result.To)
		if delta == 0 {
			return nil
		}
		var repairArea basemodel.RepairArea
		if err := tx.Where("repair_location = ? AND deleted_time is NULL", agvTask.ManualRepairPosition.PositionCode).First(&repairArea).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}

		repairArea.TaskNum += delta
		if err := tx.Model(&basemodel.RepairArea{}).
			Where("id = ?", repairArea.ID).
			Updates(map[string]interface{}{
				"task_num":    repairArea.TaskNum,
				"update_time": time.Now(),
			}).Error; err != nil {
			return err
		}

		return nil
	})
	return result, err
}
