package taskdao

import (
	"errors"
	"pod2/db"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"time"

	"gorm.io/gorm"
)

type WorkerDao struct {
	*gorm.DB
}

func NewWorkerDao() *WorkerDao {
	return &WorkerDao{db.NewDB()}
}

func (workerDao *WorkerDao) GetAllWorker() ([]taskmodel.Worker, error) {
	var workers []taskmodel.Worker
	find := workerDao.DB.Model(new(taskmodel.Worker)).Find(&workers)
	if find.Error != nil {
		return nil, find.Error
	}
	return workers, nil
}

func (workerDao *WorkerDao) GetAllWaitingWorker() ([]taskmodel.Worker, error) {
	var workers []taskmodel.Worker
	find := workerDao.DB.Model(new(taskmodel.Worker)).Where("status = ?", global.Waiting).Find(&workers)
	if find.Error != nil {
		return nil, find.Error
	}
	return workers, nil
}

// GetWorkerByScenarios 根据Scenario的类型获取Worker
func (workerDao *WorkerDao) GetWorkerByScenarios(scenarios string) ([]taskmodel.Worker, error) {
	var workers []taskmodel.Worker
	find := workerDao.DB.Model(new(taskmodel.Worker)).Where("scenario = ? AND is_delete = ?", scenarios, global.Undelete).Find(&workers)
	if find.Error != nil {
		return nil, find.Error
	}
	return workers, nil
}

func (workerDao *WorkerDao) GetWorkerByAgvID(agvID string) (taskmodel.Worker, error) {
	var workers taskmodel.Worker
	find := workerDao.DB.Model(new(taskmodel.Worker)).Where("agv_id = ?", agvID).Find(&workers)
	if find.Error != nil {
		return taskmodel.Worker{}, find.Error
	}
	return workers, nil
}

func (workerDao *WorkerDao) GetWorkerByWorkerID(workerID string) (taskmodel.Worker, error) {
	var worker taskmodel.Worker
	find := workerDao.DB.Model(new(taskmodel.Worker)).Where("worker_id = ?", workerID).Find(&worker)
	if find.Error != nil {
		return worker, find.Error
	}
	return worker, nil
}

func (workerDao *WorkerDao) CreateWorker(w taskmodel.Worker) error {
	create := workerDao.DB.Model(&w).Select("worker_id", "agv_id", "vehicles_id", "vehicles_type", "status", "task_type", "floors", "scenario", "is_delete", "create_time").Create(&w)
	if create.Error != nil {
		return create.Error
	}
	return nil
}

func (workerDao *WorkerDao) UpdateWorker(w taskmodel.Worker) error {
	w.UpdateTime = time.Now()
	updates := workerDao.DB.Model(&w).Where("worker_id = ?", w.WorkerID).Updates(&w)
	if updates.Error != nil {
		return updates.Error
	}
	return nil

}

// 软删除
func (workerDao *WorkerDao) DeleteWorker(w taskmodel.Worker) error {
	updates := workerDao.DB.Model(&w).Updates(&w)
	if updates.Error != nil {
		return updates.Error
	}
	return nil
}

// db.Unscoped().Delete(&order)  硬删除
func (workerDao *WorkerDao) Delete(worker taskmodel.Worker) error {
	DB := workerDao.DB.Unscoped().Delete(&worker)
	if DB.RowsAffected == 0 {
		return errors.New("删除失败")
	}
	return nil
}
