package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"pod2/global"
	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/vo"
	"pod2/log"
)

func (d *DeviceController) GetRollerList(c *gin.Context) (string, any, error) {
	rollerList, err := d.Service.GetRollerList()
	if err != nil {
		return c.Query("reqCode"), nil, apperr.Internal(err)
	}

	for _, Roller := range rollerList.RollerList {
		log.Logger.Infof("rollerList: %+v", *Roller)
	}

	var RollerVOList []*vo.RollerVO
	for _, roller := range rollerList.RollerList {
		rollerVO := d.getRollerListRespond(roller)
		RollerVOList = append(RollerVOList, rollerVO)
	}

	return c.Query("reqCode"), RollerVOList, nil
}

func (d *DeviceController) getRollerListRespond(roller *basemodel.Roller) *vo.RollerVO {
	//判断Roller是否在线
	var rollerStatus string
	if roller.UsableStatus == 1 {
		rollerStatus = "yes"
	} else if roller.UsableStatus == 2 {
		rollerStatus = "no"
	}
	////判断Roller是否启用
	//var activate string
	//if roller.EnableStatus == 1 {
	//	activate = "yes"
	//} else if roller.EnableStatus == -1 {
	//	activate = "no"
	//}

	var material string
	if roller.MaterialTypeLimit == 1 {
		material = "Vulcan"
	} else if roller.MaterialTypeLimit == 2 {
		material = "Umbriel"
	}

	var upperFloorStatus string
	var lowerFloorStatus string
	var lowerFloorProductType = global.MaterialNone
	var upperFloorProductType = global.MaterialNone
	for _, floorStatus := range roller.Floors {
		if floorStatus.Floor == "1" {
			//传入物料类型
			if floorStatus.MaterialType != global.MaterialNone {
				lowerFloorProductType = floorStatus.MaterialType
			}
			//判断TaskCall
			if floorStatus.TaskCall == global.TestNone {
				lowerFloorStatus = "None"
			}

			if floorStatus.TaskCall == global.WaitTest {
				lowerFloorStatus = floorStatus.MaterialType + " to test"
			}

			if floorStatus.TaskCall == global.TestOk {
				lowerFloorStatus = floorStatus.MaterialType + " to pack"
			}

			if floorStatus.TaskCall == global.TestNg {
				lowerFloorStatus = floorStatus.MaterialType + " to fa"
			}
		}

		if floorStatus.Floor == "2" {
			//传入物料类型
			if floorStatus.MaterialType != global.MaterialNone {
				upperFloorProductType = floorStatus.MaterialType
			}
			//判断TaskCall
			if floorStatus.TaskCall == global.TestNone {
				upperFloorStatus = "None"
			}

			if floorStatus.TaskCall == global.WaitTest {
				upperFloorStatus = floorStatus.MaterialType + " to test"
			}

			if floorStatus.TaskCall == global.TestOk {
				upperFloorStatus = floorStatus.MaterialType + " to pack"
			}

			if floorStatus.TaskCall == global.TestNg {
				upperFloorStatus = floorStatus.MaterialType + " to fa"
			}
		}
	}
	//传入AGV暂住点
	var standByPointArea1 string
	var standByPointArea2 string
	var standByPointArea3 string

	agv, _ := d.Service.GetAgvByID(roller.BindAgvID)
	standByPointArea1 = agv.StayPointA
	standByPointArea2 = agv.StayPointB
	standByPointArea3 = agv.StayPointC

	var rollerVO = vo.RollerVO{
		BindAgv:               roller.BindAgvID,
		IPMachine:             roller.RollerIP,
		RollerID:              roller.RollerID,
		RollerStatus:          rollerStatus,
		MaterialType:          material,
		UpperStatus:           upperFloorStatus,
		LowerStatus:           lowerFloorStatus,
		UpperFloorProductType: upperFloorProductType,
		LowerFloorProductType: lowerFloorProductType,
		EnableStatus:          strconv.Itoa(int(roller.EnableStatus)),
		StandByPointArea1:     standByPointArea1,
		StandByPointArea2:     standByPointArea2,
		StandByPointArea3:     standByPointArea3, // 只能先转int再转string，否则会乱码
	}

	return &rollerVO
}
