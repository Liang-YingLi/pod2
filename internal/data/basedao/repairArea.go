package basedao

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"pod2/internal/biz/repo"
	"pod2/internal/model/basemodel"
)

type RepairAreaDao struct {
	*gorm.DB
}

func NewRepairAreaDao(database *gorm.DB) *RepairAreaDao {
	return &RepairAreaDao{database}
}

func (repairAreaDao *RepairAreaDao) GetAllRepairAreas() ([]basemodel.RepairArea, error) {
	var repairAreas []basemodel.RepairArea
	if err := repairAreaDao.DB.
		Where("deleted_time is NULL").
		Find(&repairAreas).Error; err != nil {
		return repairAreas, err
	}

	return repairAreas, nil
}

func (repairAreaDao *RepairAreaDao) GetRepairAreaWithMinTaskNum() (basemodel.RepairArea, error) {
	var repairArea basemodel.RepairArea
	if err := repairAreaDao.DB.
		Where("deleted_time is NULL").
		Order("task_num ASC").
		First(&repairArea).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repairArea, repo.ErrNotFound
		}
		return repairArea, err
	}

	return repairArea, nil
}

func (repairAreaDao *RepairAreaDao) GetRepairAreaByLocation(repairLocation string) (basemodel.RepairArea, error) {
	var repairArea basemodel.RepairArea
	if err := repairAreaDao.DB.
		Where("repair_location = ? AND deleted_time is NULL", repairLocation).
		First(&repairArea).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repairArea, repo.ErrNotFound
		}
		return repairArea, err
	}

	return repairArea, nil
}

//	func (repairAreaDao *RepairAreaDao) UpdateTaskNumByID(id uint, newTaskNum int8) error {
//		result := repairAreaDao.DB.Model(&basemodel.RepairArea{}).
//			Where("id = ? AND deleted_time IS NULL", id).
//			Update("task_num", newTaskNum)
//		if result.Error != nil {
//			return result.Error
//		}
//		return nil
//	}

func (repairAreaDao *RepairAreaDao) UpdateTaskNumByID(id uint, newTaskNum int8) error {
	currentTime := time.Now()

	if err := repairAreaDao.DB.Model(&basemodel.RepairArea{}).
		Where("id = ? AND deleted_time IS NULL", id).
		Updates(map[string]interface{}{
			"task_num":    newTaskNum,
			"update_time": currentTime,
		}).Error; err != nil {
		return err
	}

	return nil
}

//	func (repairAreaDao *RepairAreaDao) UpdateRepairLocationByID(id uint, newLocation string) error {
//		result := repairAreaDao.DB.Model(&basemodel.RepairArea{}).
//			Where("id = ? AND deleted_time IS NULL", id).
//			Update("repair_location", newLocation)
//		if result.Error != nil {
//			return result.Error
//		}
//		return nil
//	}

func (repairAreaDao *RepairAreaDao) UpdateRepairLocationByID(id uint, newLocation string) error {
	currentTime := time.Now()

	if err := repairAreaDao.DB.Model(&basemodel.RepairArea{}).
		Where("id = ? AND deleted_time IS NULL", id).
		Updates(map[string]interface{}{
			"repair_location": newLocation,
			"update_time":     currentTime,
		}).Error; err != nil {
		return err
	}

	return nil
}
