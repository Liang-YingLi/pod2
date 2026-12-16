package taskdao

import (
	"errors"
	"time"

	"pod2/global"
	"pod2/internal/model/taskmodel"

	"gorm.io/gorm"
)

type WorkerDao struct {
	*gorm.DB
}

func NewWorkerDao(database *gorm.DB) *WorkerDao {
	return &WorkerDao{database}
}

func (workerDao *WorkerDao) GetAllWorker() ([]taskmodel.Worker, error) {
	var workers []taskmodel.Worker
	if err := workerDao.DB.Find(&workers).Error; err != nil {
		return nil, err
	}

	return workers, nil
}

func (workerDao *WorkerDao) GetAllWaitingWorker() ([]taskmodel.Worker, error) {
	var workers []taskmodel.Worker
	if err := workerDao.DB.Where("status = ?", global.Waiting).Find(&workers).Error; err != nil {
		return nil, err
	}

	return workers, nil
}

// GetWorkerByScenarios 根据Scenario的类型获取Worker
func (workerDao *WorkerDao) GetWorkerByScenarios(scenarios string) ([]taskmodel.Worker, error) {
	var workers []taskmodel.Worker
	if err := workerDao.DB.Where("scenario = ? AND is_delete = ?", scenarios, global.Undelete).Find(&workers).Error; err != nil {
		return nil, err
	}

	return workers, nil
}

func (workerDao *WorkerDao) GetWorkerByAgvID(agvID string) (taskmodel.Worker, error) {
	var workers taskmodel.Worker
	if err := workerDao.DB.Where("agv_id = ?", agvID).Find(&workers).Error; err != nil {
		return taskmodel.Worker{}, err
	}

	return workers, nil
}

func (workerDao *WorkerDao) GetWorkerByWorkerID(workerID string) (taskmodel.Worker, error) {
	var worker taskmodel.Worker
	if err := workerDao.DB.Where("worker_id = ?", workerID).Find(&worker).Error; err != nil {
		return worker, err
	}

	return worker, nil
}

func (workerDao *WorkerDao) CreateWorker(w taskmodel.Worker) error {
	if err := workerDao.DB.Select("worker_id", "agv_id", "vehicles_id", "vehicles_type", "status", "task_type", "floors", "scenario", "is_delete", "create_time").Create(&w).Error; err != nil {
		return err
	}

	return nil
}

func (workerDao *WorkerDao) UpdateWorker(w taskmodel.Worker) error {
	w.UpdateTime = time.Now()
	if err := workerDao.DB.Model(&w).Where("worker_id = ?", w.WorkerID).Updates(&w).Error; err != nil {
		return err
	}

	return nil

}

// 软删除
func (workerDao *WorkerDao) DeleteWorker(w taskmodel.Worker) error {
	if err := workerDao.DB.Model(&w).Updates(&w).Error; err != nil {
		return err
	}

	return nil
}

// db.Unscoped().Delete(&order)  硬删除
func (workerDao *WorkerDao) Delete(worker taskmodel.Worker) error {
	result := workerDao.DB.Unscoped().Delete(&worker)
	if err := result.Error; err != nil {
		return err
	}

	if result.RowsAffected == 0 {
		return errors.New("删除失败")
	}

	return nil
}
