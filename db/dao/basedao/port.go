package basedao

import (
	"pod2/db"
	"pod2/db/model/basemodel"
	"pod2/log"
	"time"

	"gorm.io/gorm"
)

type PortDao struct {
	*gorm.DB
}

func NewPortDao() *PortDao {
	return &PortDao{db.NewDB()}
}

func (portDao *PortDao) GetPortByPortID(PortID string) (basemodel.Port, error) {
	var port basemodel.Port
	result := portDao.DB.Model(new(basemodel.Port)).Where("port_id = ?", PortID).Find(&port)
	if result.Error != nil {
		return port, result.Error
	}
	return port, nil
}

func (portDao *PortDao) GetPortPositionByPortID(PortID string) (string, error) {
	var locationID string
	result := portDao.DB.Model(new(basemodel.Port)).Select("location_id").Where("port_id = ?", PortID).Find(&locationID)
	if result.Error != nil {
		return "", result.Error
	}
	return locationID, nil
}

// UpdatePortTODB 更新port状态到db
func (portDao *PortDao) UpdatePortTODB(port basemodel.Port) error {
	port.UpdateTime = time.Now()
	result := portDao.DB.Model(new(basemodel.Port)).Where("port_id = ?", port.PortID).Updates(port)
	if result.Error != nil {
		return result.Error
	}
	log.Logger.Infof("[portModel] Update port | PortID :%#v\n", port.PortID)
	return nil
}

// UpdatePortLocationTODB 更新portLocation状态到db
func (portDao *PortDao) UpdatePortLocationTODB(portID string, portLocation string) error {
	result := portDao.DB.Model(new(basemodel.Port)).
		Where("port_id = ?", portID).
		Update("port_location", portLocation)
	if result.Error != nil {
		return result.Error
	}
	log.Logger.Infof("[portModel] Update port location | PortID :%#v, New Location :%#v\n", portID, portLocation)
	return nil
}

// UpdateFALocationTODB 更新FALocation状态到db
func (portDao *PortDao) UpdateFALocationTODB(portID string, portLocation string) error {
	result := portDao.DB.Model(new(basemodel.Port)).
		Where("port_id = ?", portID).
		Update("repair_location", portLocation)
	if result.Error != nil {
		return result.Error
	}
	log.Logger.Infof("[portModel] Update port location | PortID :%#v, New Location :%#v\n", portID, portLocation)
	return nil
}

// // UpdatePortTODB 更新port状态到db
// func (portDao *PortDao) UpdatePort(port map[string]interface{}) error {
// 	port.UpdateTime = time.Now()
// 	result := portDao.DB.Model(new(basemodel.Port)).Where("port_id = ?", port.PortID).Updates(port)
// 	if result.Error != nil {
// 		return result.Error
// 	}
// 	log.Logger.Infof("[portModel] Update port | PortID :%#v\n", port.PortID)
// 	return nil
// }
