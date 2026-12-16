package data

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"pod2/global"
	"pod2/internal/biz/repo"
	"pod2/internal/model/basemodel"
	"pod2/internal/model/taskmodel"
)

type PortDemand struct {
	db *gorm.DB
}

func NewPortDemandRepo(database *gorm.DB) repo.PortDemandRepo {
	return &PortDemand{db: database}
}

func (s *PortDemand) UpdatePortDemand(ctx context.Context, port basemodel.Port) (bool, error) {
	changed := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var mainTasks []taskmodel.MainTask
		if err := tx.
			Where("port_id = ?", port.PortID).
			Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
			Find(&mainTasks).Error; err != nil {
			return err
		}

		for _, mainTask := range mainTasks {
			if mainTask.Status != global.Raw {
				continue
			}
			mainTask.Floors = port.Floors
			mainTask.UpdateTime = time.Now()
			if err := tx.Model(&mainTask).
				Where("main_task_id = ?", mainTask.MainTaskID).
				Omit("Status").
				Updates(mainTask).Error; err != nil {
				return err
			}

			changed = true
		}
		return nil
	})
	return changed, err
}
