package taskdao

import (
	"time"

	"pod2/internal/model/taskmodel"
	"pod2/log"

	"gorm.io/gorm"
)

type Tcstaskdao struct {
	*gorm.DB
}

func NewTcstaskdao(database *gorm.DB) *Tcstaskdao {
	return &Tcstaskdao{database}
}

func (tcstaskdao *Tcstaskdao) GetTcsTaskStatusByTcsTaskID(tcsTaskID string) (string, error) {
	var tcsTask taskmodel.TcsTask
	if err := tcstaskdao.DB.Where("tcs_task_id = ? ", tcsTaskID).Find(&tcsTask).Error; err != nil {
		return tcsTask.PortTaskStatus, err
	}

	return tcsTask.PortTaskStatus, nil
}

func (tcstaskdao *Tcstaskdao) GetTcsTaskByTcsTaskID(tcsTaskID string) (taskmodel.TcsTask, error) {
	var tcsTask taskmodel.TcsTask
	if err := tcstaskdao.DB.Where("tcs_task_id = ? ", tcsTaskID).Find(&tcsTask).Error; err != nil {
		return tcsTask, err
	}

	return tcsTask, nil
}

func (tcstaskdao *Tcstaskdao) CreateTcsTask(tcsTask taskmodel.TcsTask) error {
	if err := tcstaskdao.DB.Create(&tcsTask).Error; err != nil {
		return err
	}

	return nil
}

func (tcstaskdao *Tcstaskdao) GetTcsTaskByMainTaskID(MainTaskID string) (taskmodel.TcsTask, error) {
	var tcsTask taskmodel.TcsTask
	if err := tcstaskdao.DB.Where("main_task_id = ? ", MainTaskID).Find(&tcsTask).Error; err != nil {
		return tcsTask, err
	}

	return tcsTask, nil
}

func (tcstaskdao *Tcstaskdao) GetMainTaskIDByTaskID(taskID string) (string, error) {
	var tcsTask taskmodel.TcsTask
	if err := tcstaskdao.DB.Where("tcs_task_id = ? ", taskID).Find(&tcsTask).Error; err != nil {
		return tcsTask.MainTaskID, err
	}

	return tcsTask.MainTaskID, nil
}

func (tcstaskdao *Tcstaskdao) UpdateTcsTaskTODB(tcsTask taskmodel.TcsTask) error {
	tcsTask.UpdateTime = time.Now()
	log.Logger.Infof("The task information passed in:%#v", tcsTask)
	// PortTaskStatus is the managed lifecycle field and is only written by
	// taskfsm. TaskStatus is raw device status and remains updatable here.
	if err := tcstaskdao.DB.Model(&tcsTask).Where("tcs_task_id = ?", tcsTask.TcsTaskID).Omit("PortTaskStatus").Updates(tcsTask).Error; err != nil {
		return err
	}

	return nil
}

// UpdateTcsDeviceTaskStatus updates the raw status reported by the device.
// This is not the managed lifecycle status (PortTaskStatus).
func (tcstaskdao *Tcstaskdao) UpdateTcsDeviceTaskStatus(tcsTaskID, taskStatus string) error {
	if err := tcstaskdao.DB.Model(&taskmodel.TcsTask{}).
		Where("tcs_task_id = ?", tcsTaskID).
		Updates(map[string]interface{}{"task_status": taskStatus, "update_time": time.Now()}).Error; err != nil {
		return err
	}

	return nil
}

// UpdateTcsFinishFloors updates only per-floor completion progress. It must
// not touch raw device status or lifecycle status.
func (tcstaskdao *Tcstaskdao) UpdateTcsFinishFloors(tcsTaskID string, floors taskmodel.FinishFloors) error {
	if err := tcstaskdao.DB.Model(&taskmodel.TcsTask{}).
		Where("tcs_task_id = ?", tcsTaskID).
		Updates(map[string]interface{}{"finish_floors": floors, "update_time": time.Now()}).Error; err != nil {
		return err
	}

	return nil
}

/*func UpdatePortTaskStatusById(PortID string, data string) error {
	// 更新指定PortID的 料口状态
	result := DB.Model(new(TcsTask)).Where("PortID = ?", PortID).Update("portTaskStatus", data)
	if result.Error != nil {
		return result.Error
	}
	return nil
}*/
