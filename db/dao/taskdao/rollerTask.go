package taskdao

import (
	"pod2/db"
	"pod2/db/model/taskmodel"
	"time"

	"gorm.io/gorm"
)

type Rollertaskdao struct {
	*gorm.DB
}

func NewRollertaskdao() *Rollertaskdao {
	return &Rollertaskdao{db.NewDB()}
}

func (rollertaskdao *Rollertaskdao) GetFirstRollerTask(rollerTaskID string) error {
	var rollerTask taskmodel.RollerTask
	result := rollertaskdao.DB.Model(new(taskmodel.RollerTask)).Where("roller_task_id = ?", rollerTaskID).First(&rollerTask)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (rollertaskdao *Rollertaskdao) GetRollerTaskStatusByrollerTaskID(rollerTaskID string) (string, error) {
	var rollerTask taskmodel.RollerTask
	result := rollertaskdao.DB.Model(new(taskmodel.RollerTask)).Where("roller_task_id = ?", rollerTaskID).Find(&rollerTask)
	if result.Error != nil {
		return rollerTask.RollerTaskStatus, result.Error
	}
	return rollerTask.RollerTaskStatus, nil
}

func (rollertaskdao *Rollertaskdao) GetRollerTaskByrollerTaskID(rollerTaskID string) (taskmodel.RollerTask, error) {
	var rollerTask taskmodel.RollerTask
	result := rollertaskdao.DB.Model(new(taskmodel.RollerTask)).Where("roller_task_id = ? ", rollerTaskID).Find(&rollerTask)
	if result.Error != nil {
		return rollerTask, result.Error
	}
	return rollerTask, nil
}

func (rollertaskdao *Rollertaskdao) GetMainTaskIDByTaskID(taskID string) (string, error) {
	var rollerTask taskmodel.RollerTask
	result := rollertaskdao.DB.Model(new(taskmodel.RollerTask)).Where("roller_task_id = ? ", taskID).Find(&rollerTask)
	if result.Error != nil {
		// log.Logger.Errorf("get rollerTask failed, %v", result.Error)
		return rollerTask.MainTaskID, result.Error
	}
	return rollerTask.MainTaskID, nil
}

func (rollertaskdao *Rollertaskdao) GetRollerTaskByMainTaskID(MainTaskID string) (taskmodel.RollerTask, error) {
	var rollerTask taskmodel.RollerTask
	result := rollertaskdao.DB.Model(new(taskmodel.RollerTask)).Where("main_task_id = ? ", MainTaskID).Find(&rollerTask)
	if result.Error != nil {
		// log.Logger.Errorf("get rollerTask failed, %v", result.Error)
		return rollerTask, result.Error
	}
	return rollerTask, nil
}
func (rollertaskdao *Rollertaskdao) CreateRollerTask(rollerTask taskmodel.RollerTask) error {
	result := rollertaskdao.DB.Create(&rollerTask)
	if result.Error != nil {
		// log.Logger.Errorf("create rollerTask failed, %v", result.Error)
		return nil
	}
	return result.Error
}

func (rollertaskdao *Rollertaskdao) UpdateRollerTaskTODB(rollerTask taskmodel.RollerTask) error {
	rollerTask.UpdateTime = time.Now()
	result := rollertaskdao.DB.Model(&rollerTask).Where("roller_task_id = ?", rollerTask.RollerTaskID).Omit("RollerTaskStatus").Updates(rollerTask)
	if result.Error != nil {
		// log.Logger.Errorf("update rollerTask failed, %v", result.Error)
		return result.Error
	}
	return nil
}
