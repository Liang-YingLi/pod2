// Package data implements persistence adapters.
package data

import (
	"context"

	"gorm.io/gorm"

	taskbiz "pod2/internal/biz/task"
	"pod2/internal/model/taskmodel"
)

type mainTaskRepo struct {
	db *gorm.DB
}

func NewMainTaskRepo(db *gorm.DB) taskbiz.MainTaskRepo {
	return &mainTaskRepo{db: db}
}

func (r *mainTaskRepo) ListMainTasks(ctx context.Context, taskID string, agvID string) ([]*taskbiz.MainTask, error) {
	var models []*taskmodel.MainTask

	query := r.db.WithContext(ctx)
	switch {
	case taskID != "" && agvID != "":
		query = query.Where("main_task_id = ? AND agv_id = ?", taskID, agvID)
	case taskID != "" || agvID != "":
		query = query.Where("main_task_id = ? OR agv_id = ?", taskID, agvID)
	}

	if err := query.
		Order("CASE WHEN status = 'raw' THEN 0 ELSE 1 END ASC, rcs_start_time DESC").
		Find(&models).Error; err != nil {
		return nil, err
	}

	tasks := make([]*taskbiz.MainTask, 0, len(models))
	for _, model := range models {
		tasks = append(tasks, toMainTask(model))
	}
	return tasks, nil
}

func toMainTask(model *taskmodel.MainTask) *taskbiz.MainTask {
	floors := make([]taskbiz.Floor, 0, len(model.ExecuteFloors))
	for _, floor := range model.ExecuteFloors {
		floors = append(floors, taskbiz.Floor{Floor: floor.Floor})
	}

	return &taskbiz.MainTask{
		MainTaskID:     model.MainTaskID,
		Status:         model.Status,
		CancelReason:   model.CancelReason,
		TaskType:       model.TaskType,
		DeviceID:       model.DeviceID,
		PortID:         model.PortID,
		AgvID:          model.AgvID,
		RollerID:       model.RollerID,
		Caller:         model.Caller,
		ExecuteFloors:  floors,
		RcsUUID:        model.RcsUUID,
		RollerTaskFrom: model.RollerTaskFrom,
		TcsTaskFrom:    model.TcsTaskFrom,
		RcsStartTime:   model.RcsStartTime,
	}
}
