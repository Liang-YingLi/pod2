package taskdao

import (
	"time"

	"gorm.io/gorm"

	"pod2/internal/model/taskmodel"
)

type AgvIdleScheduleTaskDao struct {
	*gorm.DB
}

func NewAgvIdleScheduleTaskDao(database *gorm.DB) *AgvIdleScheduleTaskDao {
	return &AgvIdleScheduleTaskDao{database}
}

func (a *AgvIdleScheduleTaskDao) GetByAgvTaskID(agvTaskID string) (taskmodel.AgvIdleScheduleTask, error) {
	var agvIdleScheduleTask taskmodel.AgvIdleScheduleTask

	tx := a.DB.Where("agv_task_id = ?", agvTaskID).First(&agvIdleScheduleTask)
	if tx.Error != nil {
		return agvIdleScheduleTask, translateError(tx.Error)
	}

	return agvIdleScheduleTask, nil
}

func (a *AgvIdleScheduleTaskDao) GetByAgvCodeAndTaskStatus(agvCode string, taskStatus string) (taskmodel.AgvIdleScheduleTask, error) {
	var agvIdleScheduleTask taskmodel.AgvIdleScheduleTask

	tx := a.DB.Where("agv_code = ? and task_status = ?", agvCode, taskStatus).First(&agvIdleScheduleTask)
	if tx.Error != nil {
		return agvIdleScheduleTask, translateError(tx.Error)
	}

	return agvIdleScheduleTask, nil
}

func (a *AgvIdleScheduleTaskDao) Create(agvIdleScheduleTask taskmodel.AgvIdleScheduleTask) error {
	tx := a.DB.Create(&agvIdleScheduleTask)
	if tx.Error != nil {
		return tx.Error
	}

	return nil
}

// 永久删除
func (a *AgvIdleScheduleTaskDao) DeleteByAgvTaskID(agvTaskID string) error {
	tx := a.DB.Unscoped().Where("agv_task_id = ?", agvTaskID).Delete(&taskmodel.AgvIdleScheduleTask{})
	if tx.Error != nil {
		return tx.Error
	}

	return nil
}

func (a *AgvIdleScheduleTaskDao) UpdateByAgvTaskID(agvIdleScheduleTask taskmodel.AgvIdleScheduleTask) error {
	agvIdleScheduleTask.UpdateTime = time.Now()

	tx := a.DB.Model(&agvIdleScheduleTask).Where("agv_task_id = ?", agvIdleScheduleTask.AgvTaskID).Updates(agvIdleScheduleTask)
	if tx.Error != nil {
		return tx.Error
	}

	return nil
}
