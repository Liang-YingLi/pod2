package basedao

import (
	"time"

	"pod2/internal/model/basemodel"
	"pod2/log"

	"gorm.io/gorm"
)

type AgvDao struct {
	*gorm.DB
}

func NewAgvDao(database *gorm.DB) *AgvDao {
	return &AgvDao{database}
}

func (agvDao *AgvDao) GetAllAgv() ([]basemodel.Agv, error) {
	var agv []basemodel.Agv
	if err := agvDao.DB.Find(&agv).Error; err != nil {
		return []basemodel.Agv{}, err
	}

	return agv, nil
}

func (agvDao *AgvDao) GetAllAgvID() ([]string, error) {
	var avs []string
	if err := agvDao.DB.Model(&basemodel.Agv{}).Select("agv_id").Where("deleted_time is NULL").Find(&avs).Error; err != nil {
		return nil, err
	}

	return avs, nil
}

// GetAllEnableAgv 获得可用的所有Agv
func (agvDao *AgvDao) GetAllEnableAgv() ([]basemodel.Agv, error) {
	var agv []basemodel.Agv
	if err := agvDao.DB.Where("agv_status = ? AND online_status = ? AND battery > ? AND is_movable = ?", "0", "0", 20, "0").Find(&agv).Error; err != nil {
		return []basemodel.Agv{}, err
	}

	return agv, nil
}

func (agvDao *AgvDao) GetAgvByAgvID(AgvID string) (basemodel.Agv, error) {
	var agv basemodel.Agv
	if err := agvDao.DB.Where("agv_id = ?", AgvID).Find(&agv).Error; err != nil {
		return agv, err
	}

	return agv, nil
}

func (agvDao *AgvDao) GetAgvByAgvIP(AgvIP string) (basemodel.Agv, error) {
	var agv basemodel.Agv
	if err := agvDao.DB.Where("agv_ip = ?", AgvIP).Find(&agv).Error; err != nil {
		return agv, err
	}

	return agv, nil
}

func (agvDao *AgvDao) UpdateAgvStatus(agvObj basemodel.Agv) error {
	agvObj.UpdateTime = time.Now()
	if err := agvDao.DB.Model(&basemodel.Agv{}).Where("agv_id = ?", agvObj.AgvID).Updates(agvObj).Error; err != nil {
		return err
	}

	return nil
}

func (agvDao *AgvDao) UpdateAgvLock(agvObj map[string]interface{}) error {
	log.Logger.Infof("Update the AGV status: ===== Update the lock!")
	log.Logger.Infof("Update the AGV table with the passed-in object. : %#v", agvObj)
	if err := agvDao.DB.Model(&basemodel.Agv{}).Where("agv_id = ?", agvObj["AgvId"]).Updates(agvObj).Error; err != nil {
		return err
	}

	return nil
}

func (agvDao *AgvDao) UpdateAllAgvPositions(newPosition string) error {
	now := time.Now()
	if err := agvDao.DB.Model(&basemodel.Agv{}).Updates(map[string]interface{}{
		"current_position": newPosition,
		"update_time":      now,
	}).Error; err != nil {
		return err
	}

	return nil
}
