package taskdao

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"pod2/internal/biz/repo"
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

	if err := a.DB.Where("agv_task_id = ?", agvTaskID).First(&agvIdleScheduleTask).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return agvIdleScheduleTask, repo.ErrNotFound
		}
		return agvIdleScheduleTask, err
	}

	return agvIdleScheduleTask, nil
}

func (a *AgvIdleScheduleTaskDao) GetByAgvCodeAndTaskStatus(agvCode string, taskStatus string) (taskmodel.AgvIdleScheduleTask, error) {
	var agvIdleScheduleTask taskmodel.AgvIdleScheduleTask

	if err := a.DB.Where("agv_code = ? and task_status = ?", agvCode, taskStatus).First(&agvIdleScheduleTask).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return agvIdleScheduleTask, repo.ErrNotFound
		}
		return agvIdleScheduleTask, err
	}

	return agvIdleScheduleTask, nil
}

func (a *AgvIdleScheduleTaskDao) Create(agvIdleScheduleTask taskmodel.AgvIdleScheduleTask) error {
	if err := a.DB.Create(&agvIdleScheduleTask).Error; err != nil {
		return err
	}

	return nil
}

// 永久删除
func (a *AgvIdleScheduleTaskDao) DeleteByAgvTaskID(agvTaskID string) error {
	if err := a.DB.Unscoped().Where("agv_task_id = ?", agvTaskID).Delete(&taskmodel.AgvIdleScheduleTask{}).Error; err != nil {
		return err
	}

	return nil
}

func (a *AgvIdleScheduleTaskDao) UpdateByAgvTaskID(agvIdleScheduleTask taskmodel.AgvIdleScheduleTask) error {
	agvIdleScheduleTask.UpdateTime = time.Now()

	if err := a.DB.Model(&agvIdleScheduleTask).Where("agv_task_id = ?", agvIdleScheduleTask.AgvTaskID).Updates(agvIdleScheduleTask).Error; err != nil {
		return err
	}

	return nil
}
