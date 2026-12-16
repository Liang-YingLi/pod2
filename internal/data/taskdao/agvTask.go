package taskdao

import (
	"fmt"
	"time"

	"pod2/internal/model/taskmodel"

	"gorm.io/gorm"
)

type Agvtaskdao struct {
	*gorm.DB
}

func NewAgvtaskdao(database *gorm.DB) *Agvtaskdao {
	return &Agvtaskdao{database}
}

func (agvtaskdao *Agvtaskdao) CreateAgvTask(agvTask taskmodel.AgvTask) error {
	//repairArea, _ := basedao.NewRepairAreaDao().GetRepairAreaByLocation(agvTask.ManualRepairPosition.PositionCode)
	//if agvTask.TaskType == "DownNg" && agvTask.TaskStatus == "AgvMoving" {
	//	// If the status is "AgvMoving", increase TaskNum
	//	repairArea.TaskNum = repairArea.TaskNum + 1
	//}
	//repairArea.UpdateTime = time.Now()
	//
	//// Update the repair area in the database
	//repairAreaUpdateResult := agvtaskdao.DB.Save(&repairArea)
	//if repairAreaUpdateResult.Error != nil {
	//	return repairAreaUpdateResult.Error
	//}
	if err := agvtaskdao.DB.Create(&agvTask).Error; err != nil {
		fmt.Println("err:", err)
		return err
	}

	return nil
}

func (agvtaskdao *Agvtaskdao) GetAgvTasksByUpdateTime(data time.Time) ([]taskmodel.AgvTask, error) {
	var agvTask []taskmodel.AgvTask
	if err := agvtaskdao.DB.Where("update_time > ?", data).Find(&agvTask).Error; err != nil {
		return agvTask, err
	}

	return agvTask, nil
}

func (agvtaskdao *Agvtaskdao) GetAgvTaskByTaskCode(taskCode string) (taskmodel.AgvTask, error) {
	var agvTask taskmodel.AgvTask
	if err := agvtaskdao.DB.Where("agv_task_id = ?", taskCode).Find(&agvTask).Error; err != nil {
		return agvTask, err
	}

	return agvTask, nil
}

func (agvtaskdao *Agvtaskdao) GetAgvTaskByMainTaskID(MainTaskID string) (taskmodel.AgvTask, error) {
	var agvTask taskmodel.AgvTask
	if err := agvtaskdao.DB.Where("main_task_id = ?", MainTaskID).Find(&agvTask).Error; err != nil {
		return agvTask, err
	}

	return agvTask, nil
}

func (agvtaskdao *Agvtaskdao) GetAgvTaskByAgvCode(agvCode string) ([]taskmodel.AgvTask, error) {
	var agvTasks []taskmodel.AgvTask
	if err := agvtaskdao.DB.Where("agv_code = ?", agvCode).Find(&agvTasks).Error; err != nil {
		return []taskmodel.AgvTask{}, err
	}

	return agvTasks, nil
}

func (agvtaskdao *Agvtaskdao) GetAgvTaskByAgvCodeAndTaskStatus(agvCode string, taskStatus string) (taskmodel.AgvTask, error) {
	var agvTask taskmodel.AgvTask
	if err := agvtaskdao.DB.Where("agv_code = ? and task_status = ?", agvCode, taskStatus).Find(&agvTask).Error; err != nil {
		return agvTask, err
	}

	return agvTask, nil
}

//func (agvtaskdao *Agvtaskdao) UpdateAgvTaskTODB(agvTask taskmodel.AgvTask) error {
//	agvTask.UpdateTime = time.Now()
//	result := agvtaskdao.DB.Model(&agvTask).Where("agv_task_id = ?", agvTask.AgvTaskID).Updates(agvTask)
//	if result.Error != nil {
//		panic(result.Error)
//	}
//	return nil
//}

func (agvtaskdao *Agvtaskdao) UpdateAgvTaskTODB(agvTask taskmodel.AgvTask) error {

	//// Step 1: Check for DownNg task and update TaskNum accordingly
	//if agvTask.TaskType == "DownNg" {
	//	repairArea, _ := basedao.NewRepairAreaDao().GetRepairAreaByLocation(agvTask.ManualRepairPosition.PositionCode)
	//	if agvTask.TaskStatus == "Finish" || agvTask.TaskStatus == "Failed" {
	//		// If the status is "Finish" or "Failed", decrease TaskNum
	//		repairArea.TaskNum = repairArea.TaskNum - 1
	//	} else if agvTask.TaskStatus == "AgvMoving" {
	//		// If the status is "AgvMoving", increase TaskNum
	//		repairArea.TaskNum = repairArea.TaskNum + 1
	//	}
	//	repairArea.UpdateTime = time.Now()
	//
	//	// Update the repair area in the database
	//	repairAreaUpdateResult := agvtaskdao.DB.Save(&repairArea)
	//	if repairAreaUpdateResult.Error != nil {
	//		return repairAreaUpdateResult.Error
	//	}
	//}

	agvTask.UpdateTime = time.Now()
	if err := agvtaskdao.DB.Model(&agvTask).
		Where("agv_task_id = ?", agvTask.AgvTaskID).
		Omit("TaskStatus").
		Updates(agvTask).Error; err != nil {
		return err
	}

	return nil
}
