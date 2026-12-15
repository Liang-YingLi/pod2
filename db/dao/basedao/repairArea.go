package basedao

import (
	"gorm.io/gorm"
	"pod2/db"
	"pod2/db/model/basemodel"
	"time"
)

type RepairAreaDao struct {
	*gorm.DB
}

func NewRepairAreaDao() *RepairAreaDao {
	return &RepairAreaDao{db.NewDB()}
}

func (repairAreaDao *RepairAreaDao) GetAllRepairAreas() ([]basemodel.RepairArea, error) {
	var repairAreas []basemodel.RepairArea
	result := repairAreaDao.DB.Model(new(basemodel.RepairArea)).
		Where("deleted_time is NULL").
		Find(&repairAreas)
	if result.Error != nil {
		return repairAreas, result.Error
	}
	return repairAreas, nil
}

func (repairAreaDao *RepairAreaDao) GetRepairAreaWithMinTaskNum() (basemodel.RepairArea, error) {
	var repairArea basemodel.RepairArea
	result := repairAreaDao.DB.Model(new(basemodel.RepairArea)).
		Where("deleted_time is NULL").
		Order("task_num ASC"). // 按照 TaskNum 升序排序
		First(&repairArea)     // 只获取排序后的第一条记录
	if result.Error != nil {
		return repairArea, result.Error
	}
	return repairArea, nil
}

func (repairAreaDao *RepairAreaDao) GetRepairAreaByLocation(repairLocation string) (basemodel.RepairArea, error) {
	var repairArea basemodel.RepairArea
	result := repairAreaDao.DB.Model(new(basemodel.RepairArea)).
		Where("repair_location = ? AND deleted_time is NULL", repairLocation).
		First(&repairArea) // 只获取匹配的第一条记录
	if result.Error != nil {
		return repairArea, result.Error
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
	// 获取当前时间
	currentTime := time.Now()

	// 更新 task_num 和 update_time
	result := repairAreaDao.DB.Model(&basemodel.RepairArea{}).
		Where("id = ? AND deleted_time IS NULL", id).
		Updates(map[string]interface{}{
			"task_num":    newTaskNum,
			"update_time": currentTime, // 更新更新时间
		})

	if result.Error != nil {
		return result.Error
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
	// 获取当前时间
	currentTime := time.Now()

	// 更新 repair_location 和 update_time
	result := repairAreaDao.DB.Model(&basemodel.RepairArea{}).
		Where("id = ? AND deleted_time IS NULL", id).
		Updates(map[string]interface{}{
			"repair_location": newLocation,
			"update_time":     currentTime, // 更新更新时间
		})

	if result.Error != nil {
		return result.Error
	}
	return nil
}
