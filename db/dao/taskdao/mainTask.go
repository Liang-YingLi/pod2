package taskdao

import (
	"errors"
	"gorm.io/gorm/clause"
	"log"
	"pod2/db"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"time"

	"gorm.io/gorm"
)

type Maintaskdao struct {
	*gorm.DB
}

func NewMaintaskdao() *Maintaskdao {
	return &Maintaskdao{db.NewDB()}
}

// CreateMainTask 把 mainTask 插入到数据库: 生成新任务
func (maintaskdao *Maintaskdao) CreateMainTask(mt taskmodel.MainTask) error {
	result := maintaskdao.DB.Select("main_task_id", "status", "task_type", "port_id", "device_id", "priority", "port_floor", "floors", "caller", "repeat_count", "create_time", "dead_line").Create(&mt)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (maintaskdao *Maintaskdao) GetDoingMainTask() ([]taskmodel.MainTask, error) {
	var mainTaskList []taskmodel.MainTask

	tx := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("status not in (?, ?, ?, ?)", global.Failed, global.MainTaskFinished, global.MaintaskRCSCancel, global.MainTaskFrontCancel).Find(&mainTaskList)
	if tx.Error != nil {
		return mainTaskList, tx.Error
	}

	return mainTaskList, nil
}

func (maintaskdao *Maintaskdao) GetByStatus() ([]taskmodel.MainTask, error) {
	var mainTaskList []taskmodel.MainTask

	tx := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("status not in (?, ?, ?, ?, ?)",
		global.Failed,
		global.MainTaskFinished,
		global.DockingTimeOut,
		global.AgvMovingToRepair,
		global.AgvArrivedInRepair,
	).Find(&mainTaskList)
	if tx.Error != nil {
		return mainTaskList, tx.Error
	}

	return mainTaskList, nil
}

func (maintaskdao *Maintaskdao) GetByStatusAndTaskCancelStatusAndCaller(status string, taskCancelStatus int, caller string) ([]taskmodel.MainTask, error) {
	var mainTaskList []taskmodel.MainTask

	tx := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("status = ? and task_cancel_status = ? and caller = ?", status, taskCancelStatus, caller).Find(&mainTaskList)
	if tx.Error != nil {
		return mainTaskList, tx.Error
	}

	return mainTaskList, nil
}

func (maintaskdao *Maintaskdao) GetMainTaskByStatus(taskStatus string) ([]taskmodel.MainTask, error) {
	var tasks []taskmodel.MainTask

	result := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("status = ?", taskStatus).Find(&tasks)
	if result.Error != nil {
		return tasks, result.Error
	}

	return tasks, nil
}

func (maintaskdao *Maintaskdao) GetByTaskTypeAndStatus(taskType string, taskStatus1 string, taskStatus2 string) ([]taskmodel.MainTask, error) {
	var taskList []taskmodel.MainTask

	tx := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("task_type = ? and status != ? and status != ?", taskType, taskStatus1, taskStatus2).Find(&taskList)
	if tx.Error != nil {
		return taskList, tx.Error
	}

	return taskList, nil
}

// GetMainTaskByAgvTaskID 用agvTaskID获取mainTask
func (maintaskdao *Maintaskdao) GetMainTaskByAgvTaskID(agvTaskID string) (taskmodel.MainTask, error) {
	var mainTask taskmodel.MainTask
	result := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("agv_task_id = ?", agvTaskID).Find(&mainTask)
	if result.Error != nil {
		return mainTask, result.Error
	}
	return mainTask, nil
}

func (maintaskdao *Maintaskdao) GetByRollerID(rollerID string) ([]taskmodel.MainTask, error) {
	var mainTasks []taskmodel.MainTask
	result := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("roller_id = ?", rollerID).Find(&mainTasks)
	if result.Error != nil {
		return mainTasks, result.Error
	}
	return mainTasks, nil
}

func (maintaskdao *Maintaskdao) GetByStatusOfFinishedAndFailed(status1 string, status2 string) ([]taskmodel.MainTask, error) {
	var mainTaskList []taskmodel.MainTask

	result := maintaskdao.DB.Model(&taskmodel.MainTask{}).Where("status in (?, ?)", status1, status2).Find(&mainTaskList)
	if result.Error != nil {
		return mainTaskList, result.Error
	}

	return mainTaskList, nil
}

// GetMainTaskByRollerTaskID 用rollerTaskID获取mainTask
func (maintaskdao *Maintaskdao) GetMainTaskByRollerTaskID(rollerTaskID string) (taskmodel.MainTask, error) {
	var mainTask taskmodel.MainTask
	result := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("roller_task_id = ?", rollerTaskID).Find(&mainTask)
	if result.Error != nil {
		return mainTask, result.Error
	}
	return mainTask, nil
}

func (maintaskdao *Maintaskdao) GetMainTaskID(idType string, data string) (string, error) {
	var mainTask taskmodel.MainTask
	var result *gorm.DB
	switch idType {
	case "agvId":
		result = maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("agv_id = ? AND status = ?", data, global.AgvDispatched).Find(&mainTask) //直接拿对象就行?
	case "portId":
		result = maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("port_id = ? AND status = ?", data, global.AgvMoving).Find(&mainTask)
	case "RollerId":
		result = maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("roller_id = ? AND status = ?", data, global.AgvMoving).Find(&mainTask)
	default:
		return "", errors.New("更新失败")
	}
	if result.Error != nil {
		return mainTask.MainTaskID, result.Error
	}
	return mainTask.MainTaskID, nil
}

// GetStatusByMainTaskID 根据MainTaskID获取任务状态
func (maintaskdao *Maintaskdao) GetStatusByMainTaskID(taskID string) string {
	var taskStatus string
	result := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("main_task_id = ?", taskID).Find(&taskStatus)
	if result.Error != nil {
		panic(result.Error)
	}
	return taskStatus
}

func (maintaskdao *Maintaskdao) GetMainTaskByID(MainTaskID string) (taskmodel.MainTask, error) {
	var tasks taskmodel.MainTask
	result := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("main_task_id = ?", MainTaskID).Find(&tasks)

	if result.Error != nil {
		return tasks, result.Error
	}
	return tasks, nil
}

func (maintaskdao *Maintaskdao) GetMainTaskByTcsTaskID(tcsTaskID string) (taskmodel.MainTask, error) {
	var tasks taskmodel.MainTask
	if result := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("tcs_task_id = ?", tcsTaskID).Find(&tasks); result.Error != nil {
		return tasks, result.Error
	}
	return tasks, nil
}

func (maintaskdao *Maintaskdao) GetMainTasksByPortID(PortID string) ([]taskmodel.MainTask, error) {
	var mainTasks []taskmodel.MainTask
	result := maintaskdao.DB.Model(new(taskmodel.MainTask)).Where("port_id = ? AND deleted_time is NULL", PortID).Find(&mainTasks)
	if result.Error != nil {
		return nil, result.Error
	}
	return mainTasks, nil
}

func (maintaskdao *Maintaskdao) GetMainTasksByPortIDForUpdate(portID string) ([]taskmodel.MainTask, error) {
	// 使用 FOR UPDATE 锁定查询的记录
	var mainTasks []taskmodel.MainTask
	err := maintaskdao.DB.Model(&taskmodel.MainTask{}).
		Where("port_id = ?", portID).
		Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}). // 使用悲观锁 FOR UPDATE
		Find(&mainTasks).Error
	if err != nil {
		return nil, err
	}
	return mainTasks, nil
}

// UpdateMainTaskTODB 通过主任务id更新，而非id
func (maintaskdao *Maintaskdao) UpdateMainTaskTODB(mainTask taskmodel.MainTask) error {
	mainTask.UpdateTime = time.Now()
	result := maintaskdao.DB.Model(&mainTask).Where("main_task_id = ?", mainTask.MainTaskID).Updates(mainTask)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// UpdateMainTaskStatus 只更新主任务状态和时间
func (maintaskdao *Maintaskdao) UpdateMainTaskStatus(mainTask taskmodel.MainTask) error {
	mainTask.UpdateTime = time.Now()
	result := maintaskdao.DB.Model(&mainTask).Where("main_task_id = ?", mainTask.MainTaskID).Select("status", "update_time").Updates(mainTask)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (maintaskdao *Maintaskdao) UpdateDockingStart(mainTask taskmodel.MainTask) error {
	result := maintaskdao.DB.Model(&mainTask).Select("status", "docking_start", "update_time").Updates(mainTask)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// db.Unscoped().Delete(&order)  硬删除
func (maintaskdao *Maintaskdao) Delete(mainTask taskmodel.MainTask) error {
	DB := maintaskdao.DB.Unscoped().Delete(&mainTask)
	if DB.RowsAffected == 0 {
		return errors.New("删除失败")
	}
	return nil
}

// CheckMainTaskExistByID 检查任务是否存在且状态为 "Raw"
func (maintaskdao *Maintaskdao) CheckMainTaskExistByID(MainTaskID string) (bool, error) {
	var tasks taskmodel.MainTask
	// 执行查询，检查任务是否存在且状态为 "Raw"，并且没有被删除
	result := maintaskdao.DB.Model(new(taskmodel.MainTask)).
		Where("main_task_id = ? AND status = ? AND deleted_time IS NULL", MainTaskID, "Raw").
		First(&tasks)
	// 如果查询发生错误，检查是否是记录不存在的错误
	if result.Error != nil {
		// 如果是记录不存在的错误，返回 false，而不是其他错误
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Printf("Task with main_task_id %s not found or not in 'Raw' status", MainTaskID)
			return false, nil
		}
		// 其他错误返回
		log.Printf("Error while querying task: %v", result.Error)
		return false, result.Error
	}
	// 如果查询到记录且符合条件，返回 true
	return true, nil
}

// GetTaskIDsWithRawStatus 获取所有状态为 "Raw" 的任务 ID 列表
func (maintaskdao *Maintaskdao) GetTaskIDsWithRawStatus() ([]string, error) {
	var taskIDs []string
	// 查询所有状态为 "Raw" 的任务 ID
	result := maintaskdao.DB.Model(new(taskmodel.MainTask)).
		Where("status = ?", "Raw").
		Pluck("main_task_id", &taskIDs)
	if result.Error != nil {
		// 如果查询发生错误，返回错误
		return nil, result.Error
	}
	// 返回任务 ID 列表
	return taskIDs, nil
}
