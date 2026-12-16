package rcs

import (
	"pod2/internal/model/basemodel"
	"pod2/log"
)

func (svc *Service) RecoverAgvPosition() {
	agvIDs, _ := svc.agvRepo.GetAllAgvID()
	newPosition := "123456DD654321"
	for _, agvID := range agvIDs {
		// 创建一个 Agv 对象，设置 AgvID 和新的当前位置
		agvdao := basemodel.Agv{
			AgvID:           agvID,
			CurrentPosition: newPosition,
		}

		if err := svc.agvRepo.UpdateAgvStatus(agvdao); err != nil {
			log.Logger.Errorf("Failed to reset the current position of the AGV!")
		}
	}
}
