package basedao

import (
	"gorm.io/gorm"
)

type MachineDao struct {
	*gorm.DB
}

func NewMachineDao(database *gorm.DB) *MachineDao {
	return &MachineDao{database}
}

// MachineLoading 机台上料:指定料口入料
//func (m *MachineDao) MachineLoading(PortID string) {
//	// 机台执行料口入料的功能
//	port, err := GetPortByPortID(PortID)
//	if err != nil {
//		log.Logger.Errorf("There is an error in retrieving the information of the material inlet according to the material inlet ID! ")
//	}
//
//	port.FeedingAction()
//
//	fmt.Printf("%s机台的%s执行入料动作\n", m.MachineID, PortID)
//}
//
//// MachineUnLoading 机台下料:指定料口出料
//func (m *MachineDao) MachineUnLoading(PortID string) {
//	// 机台执行料口出料的功能
//	port, err := GetPortByPortID(PortID)
//	if err != nil {
//		log.Logger.Errorf("There is an error in retrieving the information of the material inlet according to the material inlet ID!")
//	}
//
//	port.UnFeedingAction()
//
//	fmt.Printf("%s机台的%s执行出料动作\n", m.MachineID, PortID)
//}
