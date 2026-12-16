package basedao

import (
	"errors"
	"time"

	"pod2/internal/biz/repo"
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
	if err := rollerDao.DB.Model(&basemodel.Roller{}).Where("roller_id = ?", roller.RollerID).Updates(roller).Error; err != nil {
		return err
	}

	return nil
}

func (rollerDao *RollerDao) GetAnyOne() (basemodel.Roller, error) {
	var roller basemodel.Roller

	if err := rollerDao.DB.First(&roller).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return roller, repo.ErrNotFound
		}
		return roller, err
	}

	return roller, nil
}

func (rollerDao *RollerDao) GetAllRoller() ([]basemodel.Roller, error) {
	var rollers []basemodel.Roller
	if err := rollerDao.DB.Find(&rollers).Error; err != nil {
		return rollers, err
	}

	return rollers, nil
}

func (rollerDao *RollerDao) GetAllRollerIP() ([]string, error) {
	var RollerIP []string
	if err := rollerDao.DB.Model(&basemodel.Roller{}).Select("roller_ip").Where("deleted_time is NULL ").Find(&RollerIP).Error; err != nil {
		return RollerIP, err
	}

	return RollerIP, nil
}

func (rollerDao *RollerDao) GetAllRollerID() ([]string, error) {
	var RollerID []string
	if err := rollerDao.DB.Model(&basemodel.Roller{}).Select("roller_id").Where("deleted_time is NULL ").Find(&RollerID).Error; err != nil {
		return RollerID, err
	}

	return RollerID, nil
}

func (rollerDao *RollerDao) GetRollerIPByRollerID(RollerID string) (string, error) {
	var RollerIP string
	if err := rollerDao.DB.Model(&basemodel.Roller{}).Select("roller_ip").Where("roller_id = ? AND deleted_time is NULL ", RollerID).Find(&RollerIP).Error; err != nil {
		return RollerIP, err
	}

	return RollerIP, nil
}

func (rollerDao *RollerDao) GetRollerByRollerID(RollerID string) (basemodel.Roller, error) {
	var roller basemodel.Roller
	if err := rollerDao.DB.Where("roller_id = ?", RollerID).Find(&roller).Error; err != nil {
		return roller, err
	}

	return roller, nil
}

func (rollerDao *RollerDao) GetRollerByRollerIP(RollerIP string) (basemodel.Roller, error) {
	var roller basemodel.Roller
	if err := rollerDao.DB.Where("roller_ip = ?", RollerIP).Find(&roller).Error; err != nil {
		return roller, err
	}

	return roller, nil
}

// GetRollerByAgvID 根据AgvId获取agv
func (rollerDao *RollerDao) GetRollerByAgvID(agvID string) (basemodel.Roller, error) {
	var roller basemodel.Roller
	if err := rollerDao.DB.Where("bind_agv_id = ?", agvID).Find(&roller).Error; err != nil {
		return roller, err
	}

	return roller, nil
}

// UpdateRollerTaskStatusByID 根据指定的 RollerID 更新对应的滚筒任务状态为 Ready
func (rollerDao *RollerDao) UpdateUsableStatusByID(RollerID string, data string) error {
	if err := rollerDao.DB.Model(&basemodel.Roller{}).Where("roller_id = ?", RollerID).Update("usable_status", data).Error; err != nil {
		return err
	}

	return nil
}

// UpdateTaskLimitNums  修改数据库中所有roller的bufferDownVulcanTaskLimitNum等
func (rollerDao *RollerDao) UpdateBufferVulcanTaskLimitNum(bufferVulcanTaskLimitNum int) error {
	if err := rollerDao.DB.Model(&basemodel.Roller{}).
		Where("1 = 1").
		Updates(map[string]interface{}{
			"buffer_down_vulcan_task_limit_num": bufferVulcanTaskLimitNum,
		}).Error; err != nil {
		return err
	}

	return nil
}

func (rollerDao *RollerDao) UpdateBufferUmbrielTaskLimitNum(bufferUmbrielTaskLimitNum int) error {
	if err := rollerDao.DB.Model(&basemodel.Roller{}).
		Where("1 = 1").
		Updates(map[string]interface{}{
			"buffer_down_umbriel_task_limit_num": bufferUmbrielTaskLimitNum,
		}).Error; err != nil {
		return err
	}

	return nil
}

func (rollerDao *RollerDao) UpdateLifterVulcanTaskLimitNum(lifterVulcanTaskLimitNum int) error {
	if err := rollerDao.DB.Model(&basemodel.Roller{}).
		Where("1 = 1").
		Updates(map[string]interface{}{
			"lifter_down_vulcan_task_limit_num": lifterVulcanTaskLimitNum,
		}).Error; err != nil {
		return err
	}

	return nil
}

func (rollerDao *RollerDao) UpdateLifterUmbrielTaskLimitNum(lifterUmbrielTaskLimitNum int) error {
	if err := rollerDao.DB.Model(&basemodel.Roller{}).
		Where("1 = 1").
		Updates(map[string]interface{}{
			"lifter_down_umbriel_task_limit_num": lifterUmbrielTaskLimitNum,
		}).Error; err != nil {
		return err
	}

	return nil
}

// UpdateRollerMaterialTypeByRollerID 根据指定的 RollerID 更新对应的滚筒物料类型
func (rollerDao *RollerDao) UpdateMaterialTypeByID(RollerID string, data int8) error {
	if err := rollerDao.DB.Model(&basemodel.Roller{}).Where("roller_id = ?", RollerID).Update("material_type_limit", data).Error; err != nil {
		return err
	}

	return nil
}
