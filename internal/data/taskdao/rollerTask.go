package taskdao

import (
	"errors"
	"time"

	"pod2/internal/biz/repo"
	"pod2/internal/model/taskmodel"

	"gorm.io/gorm"
)

type Rollertaskdao struct {
	*gorm.DB
}

func NewRollertaskdao(database *gorm.DB) *Rollertaskdao {
	return &Rollertaskdao{database}
}

func (rollertaskdao *Rollertaskdao) GetFirstRollerTask(rollerTaskID string) error {
	var rollerTask taskmodel.RollerTask
	if err := rollertaskdao.DB.Where("roller_task_id = ?", rollerTaskID).First(&rollerTask).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repo.ErrNotFound
		}
		return err
	}

	return nil
}

func (rollertaskdao *Rollertaskdao) GetRollerTaskStatusByrollerTaskID(rollerTaskID string) (string, error) {
	var rollerTask taskmodel.RollerTask
	if err := rollertaskdao.DB.Where("roller_task_id = ?", rollerTaskID).Find(&rollerTask).Error; err != nil {
		return rollerTask.RollerTaskStatus, err
	}

	return rollerTask.RollerTaskStatus, nil
}

func (rollertaskdao *Rollertaskdao) GetRollerTaskByrollerTaskID(rollerTaskID string) (taskmodel.RollerTask, error) {
	var rollerTask taskmodel.RollerTask
	if err := rollertaskdao.DB.Where("roller_task_id = ? ", rollerTaskID).Find(&rollerTask).Error; err != nil {
		return rollerTask, err
	}

	return rollerTask, nil
}

func (rollertaskdao *Rollertaskdao) GetMainTaskIDByTaskID(taskID string) (string, error) {
	var rollerTask taskmodel.RollerTask
	if err := rollertaskdao.DB.Where("roller_task_id = ? ", taskID).Find(&rollerTask).Error; err != nil {
		return rollerTask.MainTaskID, err
	}

	return rollerTask.MainTaskID, nil
}

func (rollertaskdao *Rollertaskdao) GetRollerTaskByMainTaskID(MainTaskID string) (taskmodel.RollerTask, error) {
	var rollerTask taskmodel.RollerTask
	if err := rollertaskdao.DB.Where("main_task_id = ? ", MainTaskID).Find(&rollerTask).Error; err != nil {
		return rollerTask, err
	}

	return rollerTask, nil
}

func (rollertaskdao *Rollertaskdao) CreateRollerTask(rollerTask taskmodel.RollerTask) error {
	if err := rollertaskdao.DB.Create(&rollerTask).Error; err != nil {
		return err
	}

	return nil
}

func (rollertaskdao *Rollertaskdao) UpdateRollerTaskTODB(rollerTask taskmodel.RollerTask) error {
	rollerTask.UpdateTime = time.Now()
	if err := rollertaskdao.DB.Model(&rollerTask).Where("roller_task_id = ?", rollerTask.RollerTaskID).Omit("RollerTaskStatus").Updates(rollerTask).Error; err != nil {
		return err
	}

	return nil
}
