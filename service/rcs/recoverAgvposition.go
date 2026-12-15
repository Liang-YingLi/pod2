package rcs

import (
	"pod2/db/dao/basedao"
	"pod2/db/model/basemodel"
	"pod2/log"
)

func RecoverAgvPosition() {
	agvIDs, _ := basedao.NewAgvDao().GetAllAgvID()
	newPosition := "123456DD654321"
	for _, agvID := range agvIDs {
		// 创建一个 Agv 对象，设置 AgvID 和新的当前位置
		agvdao := basemodel.Agv{
			AgvID:           agvID,
			CurrentPosition: newPosition,
		}

		if err := basedao.NewAgvDao().UpdateAgvStatus(agvdao); err != nil {
			log.Logger.Errorf("Failed to reset the current position of the AGV!")
		}
	}
}
