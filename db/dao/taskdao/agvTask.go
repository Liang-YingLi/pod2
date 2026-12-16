package taskdao

import (
	"fmt"
	"pod2/db"
	"pod2/db/model/taskmodel"
	"time"

	"gorm.io/gorm"
)

type Agvtaskdao struct {
	*gorm.DB
}

func NewAgvtaskdao() *Agvtaskdao {
	return &Agvtaskdao{db.NewDB()}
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
	result := agvtaskdao.DB.Create(&agvTask)
	if result.Error != nil {
		fmt.Println("result.Error:", result.Error)
		return result.Error
	}
	return nil
}

func (agvtaskdao *Agvtaskdao) GetAgvTasksByUpdateTime(data time.Time) ([]taskmodel.AgvTask, error) {
	var agvTask []taskmodel.AgvTask
	result := agvtaskdao.DB.Model(new(taskmodel.AgvTask)).Where("update_time > ?", data).Find(&agvTask) //不晓得可不可以这样写
	if result.Error != nil {
		return agvTask, result.Error
	}
	return agvTask, nil
}

func (agvtaskdao *Agvtaskdao) GetAgvTaskByTaskCode(taskCode string) (taskmodel.AgvTask, error) {
	var agvTask taskmodel.AgvTask
	result := agvtaskdao.DB.Model(new(taskmodel.AgvTask)).Where("agv_task_id = ?", taskCode).Find(&agvTask)
	if result.Error != nil {
		return agvTask, result.Error
	}
	return agvTask, nil
}

func (agvtaskdao *Agvtaskdao) GetAgvTaskByMainTaskID(MainTaskID string) (taskmodel.AgvTask, error) {
	var agvTask taskmodel.AgvTask
	result := agvtaskdao.DB.Model(new(taskmodel.AgvTask)).Where("main_task_id = ?", MainTaskID).Find(&agvTask)
	if result.Error != nil {
		return agvTask, result.Error
	}
	return agvTask, nil
}

func (agvtaskdao *Agvtaskdao) GetAgvTaskByAgvCode(agvCode string) ([]taskmodel.AgvTask, error) {
	var agvTasks []taskmodel.AgvTask
	find := agvtaskdao.DB.Model(new(taskmodel.AgvTask)).Where("agv_code = ?", agvCode).Find(&agvTasks)
	if find.Error != nil {
		return []taskmodel.AgvTask{}, find.Error
	}
	return agvTasks, nil
}

func (agvtaskdao *Agvtaskdao) GetAgvTaskByAgvCodeAndTaskStatus(agvCode string, taskStatus string) (taskmodel.AgvTask, error) {
	var agvTask taskmodel.AgvTask
	result := agvtaskdao.DB.Model(new(taskmodel.AgvTask)).Where("agv_code = ? and task_status = ?", agvCode, taskStatus).Find(&agvTask)
	if result.Error != nil {
		return agvTask, result.Error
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

	// Step 2: Update agvTask itself
	agvTask.UpdateTime = time.Now()
	result := agvtaskdao.DB.Model(&agvTask).
		Where("agv_task_id = ?", agvTask.AgvTaskID).
		Omit("TaskStatus").
		Updates(agvTask)

	if result.Error != nil {
		return result.Error
	}

	return nil
}
