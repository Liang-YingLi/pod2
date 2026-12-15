package manual

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/global"
	"pod2/log"
)

type TaskNextStationChangeDTO struct {
	ReqCode         string `json:"reqCode"`
	ReqTime         string `json:"reqTime"`
	DeviceType      string `json:"deviceType"`
	DeviceID        string `json:"deviceId"`
	Floor           string `json:"floor"`
	NextStationType string `json:"nextStationType"`
	MaterialType    string `json:"materialType"`
}

func TaskNextStationChange(c *gin.Context) {
	var taskNextStationChangeDTO TaskNextStationChangeDTO
	if err := c.ShouldBindJSON(&taskNextStationChangeDTO); err != nil {
		log.Logger.Errorf("%vThe received request parameters are incorrect:%v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"reqCode": taskNextStationChangeDTO.ReqCode,
			"code":    "-1",
			"message": "Error:" + err.Error(),
		})
		return
	}

	// 这种情况回复成功就行，仅仅只是判断mcs与pi是否有无断线而已
	// 至于让roller上的物料类型更新为None，所有状态改变那支api中已经有这功能了，就不重复实现了
	if taskNextStationChangeDTO.NextStationType == "0" {
		c.JSON(http.StatusOK, gin.H{
			"code":    "0",
			"message": "success",
			"reqCode": taskNextStationChangeDTO.ReqCode,
		})
		return
	}

	// 物料类型值转换
	var materialType string
	if taskNextStationChangeDTO.MaterialType == "1" {
		materialType = "Vulcan"
	} else if taskNextStationChangeDTO.MaterialType == "2" {
		materialType = "Umbriel"
	} else { // 如果传来的物料类型值异常为空(会有这种情况，原因不明)，或为其他值。总之就是不在规定的范围内的话，我们手动给值，因为roller同一时间只能做一种物料类型，可以实现
		roller, _ := basedao.NewRollerDao().GetRollerByRollerID(taskNextStationChangeDTO.DeviceID)
		if roller.MaterialTypeLimit == 1 { // 1：只做Vulcan 2：只做Umbriel
			materialType = "Vulcan"
		} else if roller.MaterialTypeLimit == 2 { // 1：只做Vulcan 2：只做Umbriel
			materialType = "Umbriel"
		} else { // 理论上，不会有这种情况，但还是保守写上来吧
			materialType = "error"
		}
	}

	roller, _ := basedao.NewRollerDao().GetRollerByRollerID(taskNextStationChangeDTO.DeviceID)
	if taskNextStationChangeDTO.NextStationType == "1" {
		for index := range roller.Floors {
			if roller.Floors[index].Floor == taskNextStationChangeDTO.Floor {
				roller.Floors[index].TaskCall = global.WaitTest
				roller.Floors[index].MaterialType = materialType
			}
		}
	}

	if taskNextStationChangeDTO.NextStationType == "2" {
		for index := range roller.Floors {
			if roller.Floors[index].Floor == taskNextStationChangeDTO.Floor {
				roller.Floors[index].TaskCall = global.TestOk
				roller.Floors[index].MaterialType = materialType
			}
		}
	}

	_ = basedao.NewRollerDao().UpdateRollerTODB(roller)

	c.JSON(http.StatusOK, gin.H{
		"code":    "0",
		"message": "success",
		"reqCode": taskNextStationChangeDTO.ReqCode,
	})
}
