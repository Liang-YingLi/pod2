package taskdao

import (
	"errors"
	"log"
	"time"

	"gorm.io/gorm/clause"

	"pod2/global"
	"pod2/internal/model/taskmodel"

	"gorm.io/gorm"
)

type Maintaskdao struct {
	*gorm.DB
}

func NewMaintaskdao(database *gorm.DB) *Maintaskdao {
	return &Maintaskdao{database}
}

// CreateMainTask 把 mainTask 插入到数据库: 生成新任务
func (maintaskdao *Maintaskdao) CreateMainTask(mt taskmodel.MainTask) error {
	if err := maintaskdao.DB.Select("main_task_id", "status", "task_type", "port_id", "device_id", "priority", "port_floor", "floors", "caller", "repeat_count", "create_time", "dead_line").Create(&mt).Error; err != nil {
		return err
	}

	return nil
}

func (maintaskdao *Maintaskdao) GetDoingMainTask() ([]taskmodel.MainTask, error) {
	var mainTaskList []taskmodel.MainTask

	if err := maintaskdao.DB.Where("status not in (?, ?, ?, ?)", global.Failed, global.MainTaskFinished, global.MaintaskRCSCancel, global.MainTaskFrontCancel).Find(&mainTaskList).Error; err != nil {
		return mainTaskList, err
	}

	return mainTaskList, nil
}

func (maintaskdao *Maintaskdao) GetByStatus() ([]taskmodel.MainTask, error) {
	var mainTaskList []taskmodel.MainTask

	if err := maintaskdao.DB.Where("status not in (?, ?, ?, ?, ?)",
		global.Failed,
		global.MainTaskFinished,
		global.DockingTimeOut,
		global.AgvMovingToRepair,
		global.AgvArrivedInRepair,
	).Find(&mainTaskList).Error; err != nil {
		return mainTaskList, err
	}

	return mainTaskList, nil
}

func (maintaskdao *Maintaskdao) GetByStatusAndTaskCancelStatusAndCaller(status string, taskCancelStatus int, caller string) ([]taskmodel.MainTask, error) {
	var mainTaskList []taskmodel.MainTask

	if err := maintaskdao.DB.Where("status = ? and task_cancel_status = ? and caller = ?", status, taskCancelStatus, caller).Find(&mainTaskList).Error; err != nil {
		return mainTaskList, err
	}

	return mainTaskList, nil
}

func (maintaskdao *Maintaskdao) GetMainTaskByStatus(taskStatus string) ([]taskmodel.MainTask, error) {
	var tasks []taskmodel.MainTask

	if err := maintaskdao.DB.Where("status = ?", taskStatus).Find(&tasks).Error; err != nil {
		return tasks, err
	}

	return tasks, nil
}

func (maintaskdao *Maintaskdao) GetMainTaskIDsByStatus(taskStatus string) ([]string, error) {
	var taskIDs []string
	if err := maintaskdao.DB.Model(&taskmodel.MainTask{}).
		Where("status = ?", taskStatus).
		Pluck("main_task_id", &taskIDs).Error; err != nil {
		return nil, err
	}

	return taskIDs, nil
}

func (maintaskdao *Maintaskdao) GetByTaskTypeAndStatus(taskType string, taskStatus1 string, taskStatus2 string) ([]taskmodel.MainTask, error) {
	var taskList []taskmodel.MainTask

	if err := maintaskdao.DB.Where("task_type = ? and status != ? and status != ?", taskType, taskStatus1, taskStatus2).Find(&taskList).Error; err != nil {
		return taskList, err
	}

	return taskList, nil
}

// GetMainTaskByAgvTaskID 用agvTaskID获取mainTask
func (maintaskdao *Maintaskdao) GetMainTaskByAgvTaskID(agvTaskID string) (taskmodel.MainTask, error) {
	var mainTask taskmodel.MainTask
	if err := maintaskdao.DB.Where("agv_task_id = ?", agvTaskID).Find(&mainTask).Error; err != nil {
		return mainTask, err
	}

	return mainTask, nil
}

func (maintaskdao *Maintaskdao) GetByRollerID(rollerID string) ([]taskmodel.MainTask, error) {
	var mainTasks []taskmodel.MainTask
	if err := maintaskdao.DB.Where("roller_id = ?", rollerID).Find(&mainTasks).Error; err != nil {
		return mainTasks, err
	}

	return mainTasks, nil
}

func (maintaskdao *Maintaskdao) GetByStatusOfFinishedAndFailed(status1 string, status2 string) ([]taskmodel.MainTask, error) {
	var mainTaskList []taskmodel.MainTask

	if err := maintaskdao.DB.Where("status in (?, ?)", status1, status2).Find(&mainTaskList).Error; err != nil {
		return mainTaskList, err
	}

	return mainTaskList, nil
}

// GetMainTaskByRollerTaskID 用rollerTaskID获取mainTask
func (maintaskdao *Maintaskdao) GetMainTaskByRollerTaskID(rollerTaskID string) (taskmodel.MainTask, error) {
	var mainTask taskmodel.MainTask
	if err := maintaskdao.DB.Where("roller_task_id = ?", rollerTaskID).Find(&mainTask).Error; err != nil {
		return mainTask, err
	}

	return mainTask, nil
}

func (maintaskdao *Maintaskdao) GetMainTaskID(idType string, data string) (string, error) {
	var mainTask taskmodel.MainTask
	switch idType {
	case "agvId":
		if err := maintaskdao.DB.Where("agv_id = ? AND status = ?", data, global.AgvDispatched).Find(&mainTask).Error; err != nil {
			return mainTask.MainTaskID, err
		}

	case "portId":
		if err := maintaskdao.DB.Where("port_id = ? AND status = ?", data, global.AgvMoving).Find(&mainTask).Error; err != nil {
			return mainTask.MainTaskID, err
		}

	case "RollerId":
		if err := maintaskdao.DB.Where("roller_id = ? AND status = ?", data, global.AgvMoving).Find(&mainTask).Error; err != nil {
			return mainTask.MainTaskID, err
		}

	default:
		return "", errors.New("更新失败")
	}

	return mainTask.MainTaskID, nil
}

// GetStatusByMainTaskID 根据MainTaskID获取任务状态
func (maintaskdao *Maintaskdao) GetStatusByMainTaskID(taskID string) string {
	var taskStatus string
	if err := maintaskdao.DB.Model(&taskmodel.MainTask{}).Where("main_task_id = ?", taskID).Find(&taskStatus).Error; err != nil {
		panic(err)
	}

	return taskStatus
}

func (maintaskdao *Maintaskdao) GetMainTaskByID(MainTaskID string) (taskmodel.MainTask, error) {
	var tasks taskmodel.MainTask
	if err := maintaskdao.DB.Where("main_task_id = ?", MainTaskID).Find(&tasks).Error; err != nil {
		return tasks, err
	}

	return tasks, nil
}

func (maintaskdao *Maintaskdao) GetMainTaskByTcsTaskID(tcsTaskID string) (taskmodel.MainTask, error) {
	var tasks taskmodel.MainTask
	if err := maintaskdao.DB.Where("tcs_task_id = ?", tcsTaskID).Find(&tasks).Error; err != nil {
		return tasks, err
	}

	return tasks, nil
}

func (maintaskdao *Maintaskdao) GetMainTasksByPortID(PortID string) ([]taskmodel.MainTask, error) {
	var mainTasks []taskmodel.MainTask
	if err := maintaskdao.DB.Where("port_id = ? AND deleted_time is NULL", PortID).Find(&mainTasks).Error; err != nil {
		return nil, err
	}

	return mainTasks, nil
}

func (maintaskdao *Maintaskdao) GetMainTasksByPortIDForUpdate(portID string) ([]taskmodel.MainTask, error) {
	// 使用 FOR UPDATE 锁定查询的记录
	var mainTasks []taskmodel.MainTask
	if err := maintaskdao.DB.
		Where("port_id = ?", portID).
		Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}). // 使用悲观锁 FOR UPDATE
		Find(&mainTasks).Error; err != nil {
		return nil, err
	}

	return mainTasks, nil
}

// UpdateMainTaskTODB 通过主任务id更新，而非id
func (maintaskdao *Maintaskdao) UpdateMainTaskTODB(mainTask taskmodel.MainTask) error {
	mainTask.UpdateTime = time.Now()
	// 生命周期状态由 taskfsm.FireMain 维护，这里更新其他字段时不能覆盖状态。
	if err := maintaskdao.DB.Model(&mainTask).Where("main_task_id = ?", mainTask.MainTaskID).Omit("Status").Updates(mainTask).Error; err != nil {
		return err
	}

	return nil
}

func (maintaskdao *Maintaskdao) UpdateMainTaskRepeatCount(mainTaskID string, repeatCount int) error {
	if err := maintaskdao.DB.Model(&taskmodel.MainTask{}).
		Where("main_task_id = ?", mainTaskID).
		Updates(map[string]interface{}{
			"repeat_count": repeatCount,
			"update_time":  time.Now(),
		}).Error; err != nil {
		return err
	}

	return nil
}

// db.Unscoped().Delete(&order)  硬删除
func (maintaskdao *Maintaskdao) Delete(mainTask taskmodel.MainTask) error {
	result := maintaskdao.DB.Unscoped().Delete(&mainTask)
	if err := result.Error; err != nil {
		return err
	}

	if result.RowsAffected == 0 {
		return errors.New("删除失败")
	}

	return nil
}

// CheckMainTaskExistByID 检查任务是否存在且状态为 "Raw"
func (maintaskdao *Maintaskdao) CheckMainTaskExistByID(MainTaskID string) (bool, error) {
	var tasks taskmodel.MainTask
	// 执行查询，检查任务是否存在且状态为 "Raw"，并且没有被删除
	if err := maintaskdao.DB.
		Where("main_task_id = ? AND status = ? AND deleted_time IS NULL", MainTaskID, "Raw").
		First(&tasks).Error; err != nil {
		// 如果是记录不存在的错误，返回 false，而不是其他错误
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("Task with main_task_id %s not found or not in 'Raw' status", MainTaskID)
			return false, nil
		}
		// 其他错误返回
		log.Printf("Error while querying task: %v", err)
		return false, err
	}

	// 如果查询到记录且符合条件，返回 true
	return true, nil
}

// GetTaskIDsWithRawStatus 获取所有状态为 "Raw" 的任务 ID 列表
func (maintaskdao *Maintaskdao) GetTaskIDsWithRawStatus() ([]string, error) {
	var taskIDs []string
	// 查询所有状态为 "Raw" 的任务 ID
	if err := maintaskdao.DB.Model(&taskmodel.MainTask{}).
		Where("status = ?", "Raw").
		Pluck("main_task_id", &taskIDs).Error; err != nil {
		// 如果查询发生错误，返回错误
		return nil, err
	}

	// 返回任务 ID 列表
	return taskIDs, nil
}
