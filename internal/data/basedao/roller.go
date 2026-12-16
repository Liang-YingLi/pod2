package basedao

import (
	"time"

	"pod2/internal/model/basemodel"

	"gorm.io/gorm"
)

type RollerDao struct {
	*gorm.DB
}

func NewRollerDao(database *gorm.DB) *RollerDao {
	return &RollerDao{database}
}

// UpdateRollerTODB 更新 roller
func (rollerDao *RollerDao) UpdateRollerTODB(roller basemodel.Roller) error {
	roller.UpdateTime = time.Now()
	result := rollerDao.DB.Model(&basemodel.Roller{}).Where("roller_id = ?", roller.RollerID).Updates(roller)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (rollerDao *RollerDao) GetAnyOne() (basemodel.Roller, error) {
	var roller basemodel.Roller

	tx := rollerDao.DB.First(&roller)
	if tx.Error != nil {
		return roller, translateError(tx.Error)
	}

	return roller, nil
}

func (rollerDao *RollerDao) GetAllRoller() ([]basemodel.Roller, error) {
	var rollers []basemodel.Roller
	result := rollerDao.DB.Find(&rollers)
	if result.Error != nil {
		return rollers, result.Error
	}
	return rollers, nil
}

func (rollerDao *RollerDao) GetAllRollerIP() ([]string, error) {
	var RollerIP []string
	result := rollerDao.DB.Model(&basemodel.Roller{}).Select("roller_ip").Where("deleted_time is NULL ").Find(&RollerIP)
	if result.Error != nil {
		return RollerIP, result.Error
	}
	return RollerIP, nil
}

func (rollerDao *RollerDao) GetAllRollerID() ([]string, error) {
	var RollerID []string
	result := rollerDao.DB.Model(&basemodel.Roller{}).Select("roller_id").Where("deleted_time is NULL ").Find(&RollerID)
	if result.Error != nil {
		return RollerID, result.Error
	}
	return RollerID, nil
}

func (rollerDao *RollerDao) GetRollerIPByRollerID(RollerID string) (string, error) {
	var RollerIP string
	result := rollerDao.DB.Model(&basemodel.Roller{}).Select("roller_ip").Where("roller_id = ? AND deleted_time is NULL ", RollerID).Find(&RollerIP)
	if result.Error != nil {
		return RollerIP, result.Error
	}
	return RollerIP, nil
}

func (rollerDao *RollerDao) GetRollerByRollerID(RollerID string) (basemodel.Roller, error) {
	var roller basemodel.Roller
	result := rollerDao.DB.Where("roller_id = ?", RollerID).Find(&roller)
	if result.Error != nil {
		return roller, result.Error
	}
	return roller, nil
}

func (rollerDao *RollerDao) GetRollerByRollerIP(RollerIP string) (basemodel.Roller, error) {
	var roller basemodel.Roller
	result := rollerDao.DB.Where("roller_ip = ?", RollerIP).Find(&roller)
	if result.Error != nil {
		return roller, result.Error
	}
	return roller, nil
}

// GetRollerByAgvID 根据AgvId获取agv
func (rollerDao *RollerDao) GetRollerByAgvID(agvID string) (basemodel.Roller, error) {
	var roller basemodel.Roller
	result := rollerDao.DB.Where("bind_agv_id = ?", agvID).Find(&roller)
	if result.Error != nil {
		return roller, result.Error
	}
	return roller, nil
}

// UpdateRollerTaskStatusByID 根据指定的 RollerID 更新对应的滚筒任务状态为 Ready
func (rollerDao *RollerDao) UpdateUsableStatusByID(RollerID string, data string) error {
	result := rollerDao.DB.Model(&basemodel.Roller{}).Where("roller_id = ?", RollerID).Update("usable_status", data)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// UpdateTaskLimitNums  修改数据库中所有roller的bufferDownVulcanTaskLimitNum等
func (rollerDao *RollerDao) UpdateBufferVulcanTaskLimitNum(bufferVulcanTaskLimitNum int) error {
	result := rollerDao.DB.Model(&basemodel.Roller{}).
		Where("1 = 1").
		Updates(map[string]interface{}{
			"buffer_down_vulcan_task_limit_num": bufferVulcanTaskLimitNum,
		})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (rollerDao *RollerDao) UpdateBufferUmbrielTaskLimitNum(bufferUmbrielTaskLimitNum int) error {
	result := rollerDao.DB.Model(&basemodel.Roller{}).
		Where("1 = 1").
		Updates(map[string]interface{}{
			"buffer_down_umbriel_task_limit_num": bufferUmbrielTaskLimitNum,
		})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (rollerDao *RollerDao) UpdateLifterVulcanTaskLimitNum(lifterVulcanTaskLimitNum int) error {
	result := rollerDao.DB.Model(&basemodel.Roller{}).
		Where("1 = 1").
		Updates(map[string]interface{}{
			"lifter_down_vulcan_task_limit_num": lifterVulcanTaskLimitNum,
		})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (rollerDao *RollerDao) UpdateLifterUmbrielTaskLimitNum(lifterUmbrielTaskLimitNum int) error {
	result := rollerDao.DB.Model(&basemodel.Roller{}).
		Where("1 = 1").
		Updates(map[string]interface{}{
			"lifter_down_umbriel_task_limit_num": lifterUmbrielTaskLimitNum,
		})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// UpdateRollerMaterialTypeByRollerID 根据指定的 RollerID 更新对应的滚筒物料类型
func (rollerDao *RollerDao) UpdateMaterialTypeByID(RollerID string, data int8) error {
	result := rollerDao.DB.Model(&basemodel.Roller{}).Where("roller_id = ?", RollerID).Update("material_type_limit", data)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
