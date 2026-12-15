package basedao

import (
	"pod2/db"
	"pod2/db/model/basemodel"
	"pod2/log"
	"time"

	"gorm.io/gorm"
)

type AgvDao struct {
	*gorm.DB
}

func NewAgvDao() *AgvDao {
	return &AgvDao{db.NewDB()}
}

func (agvDao *AgvDao) GetAllAgv() ([]basemodel.Agv, error) {
	var agv []basemodel.Agv
	result := agvDao.DB.Model(new(basemodel.Agv)).Find(&agv)
	if result.Error != nil {
		return []basemodel.Agv{}, result.Error
	}
	return agv, nil
}

func (agvDao *AgvDao) GetAllAgvID() ([]string, error) {
	var avs []string
	result := agvDao.DB.Model(new(basemodel.Agv)).Select("agv_id").Where("deleted_time is NULL").Find(&avs)
	if result.Error != nil {
		return nil, result.Error
	}
	return avs, nil
}

// GetAllEnableAgv 获得可用的所有Agv
func (agvDao *AgvDao) GetAllEnableAgv() ([]basemodel.Agv, error) {
	var agv []basemodel.Agv
	result := agvDao.DB.Model(new(basemodel.Agv)).Where("agv_status = ? AND online_status = ? AND battery > ? AND is_movable = ?", "0", "0", 20, "0").Find(&agv)
	if result.Error != nil {
		return []basemodel.Agv{}, result.Error
	}
	return agv, nil
}
func (agvDao *AgvDao) GetAgvByAgvID(AgvID string) (basemodel.Agv, error) {
	var agv basemodel.Agv
	result := agvDao.DB.Model(new(basemodel.Agv)).Where("agv_id = ?", AgvID).Find(&agv)
	if result.Error != nil {
		return agv, result.Error
	}
	return agv, nil
}

func (agvDao *AgvDao) GetAgvByAgvIP(AgvIP string) (basemodel.Agv, error) {
	var agv basemodel.Agv
	result := agvDao.DB.Model(new(basemodel.Agv)).Where("agv_ip = ?", AgvIP).Find(&agv)
	if result.Error != nil {
		return agv, result.Error
	}
	return agv, nil
}

func (agvDao *AgvDao) UpdateAgvStatus(agvObj basemodel.Agv) error {
	agvObj.UpdateTime = time.Now()
	result := agvDao.DB.Model(new(basemodel.Agv)).Where("agv_id = ?", agvObj.AgvID).Updates(agvObj)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func (agvDao *AgvDao) UpdateAgvLock(agvObj map[string]interface{}) error {
	log.Logger.Infof("Update the AGV status: ===== Update the lock!")
	log.Logger.Infof("Update the AGV table with the passed-in object. : %#v", agvObj)
	result := agvDao.DB.Model(new(basemodel.Agv)).Where("agv_id = ?", agvObj["AgvId"]).Updates(agvObj)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func (agvDao *AgvDao) UpdateAllAgvPositions(newPosition string) error {
	now := time.Now()
	result := agvDao.DB.Model(new(basemodel.Agv)).Updates(map[string]interface{}{
		"current_position": newPosition,
		"update_time":      now,
	})
	if result.Error != nil {
		return result.Error
	}
	return nil
}
