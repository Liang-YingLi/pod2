package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/controller/webui/device/v1/vo"
	"pod2/db/dao/basedao"
	"pod2/db/model/basemodel"
	"pod2/global"
	"pod2/log"
	"strconv"
)

func (d *DeviceController) GetRollerList(c *gin.Context) {
	rollerList, err := d.Service.GetRollerList()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for _, Roller := range rollerList.RollerList {
		log.Logger.Infof("rollerList: %+v", *Roller)
	}

	var RollerVOList []*vo.RollerVO
	for _, roller := range rollerList.RollerList {
		rollerVO := getRollerListRespond(roller)
		RollerVOList = append(RollerVOList, rollerVO)
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": c.Query("reqCode"),
		"code":    "0",
		"message": "success",
		"data":    RollerVOList,
	})
}

func getRollerListRespond(roller *basemodel.Roller) *vo.RollerVO {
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

	agv, _ := basedao.NewAgvDao().GetAgvByAgvID(roller.BindAgvID)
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
