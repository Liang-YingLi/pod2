package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/controller/webui/device/v1/vo"
	"pod2/db/dao/basedao"
	"pod2/db/model/basemodel"
	"pod2/global"
	"strconv"
)

func (d *DeviceController) GetLifterList(c *gin.Context) {
	lifterList, err := d.Service.GetLiferList()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var lifterVOList []*vo.LifterVO
	for _, lifter := range lifterList.LifterList {
		lifterVO := getLifterListRespond(lifter)
		lifterVOList = append(lifterVOList, lifterVO)
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": c.Query("reqCode"),
		"code":    "0",
		"message": "success",
		"data":    lifterVOList,
	})
}

func getLifterListRespond(lifter *basemodel.Lifter) *vo.LifterVO {
	var machineName string
	if len(lifter.UnloadPortList) != 0 {
		machineName = "FG-L0" + lifter.LifterID
	} else {
		machineName = "PK-L0" + lifter.LifterID
	}

	var plcNetStatus string //删除
	if lifter.PlcNetStatus == 1 {
		plcNetStatus = "connected"
	} else {
		plcNetStatus = "disconnected"
	}

	var agvMode string
	if lifter.UsableStatus == 1 {
		agvMode = "yes"
	} else if lifter.UsableStatus == 2 {
		agvMode = "no"
	}

	var midwareRunning string
	if lifter.MidWareNetStatus == 1 {
		midwareRunning = "yes"
	} else if lifter.MidWareNetStatus == 2 {
		midwareRunning = "no"
	}

	var requestForInput string
	var productType = "None"
	var addressCode string
	if len(lifter.LoadPortList) == 0 {
		requestForInput = "NA"
	} else {
		productType = "AllProducts"
		for _, loadPort := range lifter.LoadPortList {
			port, _ := basedao.NewPortDao().GetPortByPortID(loadPort)
			addressCode = port.PortLocation
			for _, floorStatus := range port.Floors {
				if floorStatus.TaskCall == global.TestNone {
					requestForInput = "no"
				} else {
					requestForInput = "yes"
					break
				}
			}
		}
	}

	var requestForOutput string
	if len(lifter.UnloadPortList) == 0 {
		requestForOutput = "NA"
	} else {
		for _, unloadPort := range lifter.UnloadPortList {
			port, _ := basedao.NewPortDao().GetPortByPortID(unloadPort)
			addressCode = port.PortLocation
			for _, floorStatus := range port.Floors {
				if floorStatus.MaterialType == global.MaterialVulcan {
					productType = floorStatus.MaterialType
				}
				if floorStatus.MaterialType == global.MaterialUmbriel {
					productType = floorStatus.MaterialType
				}
				if floorStatus.TaskCall == global.TestNone {
					requestForOutput = "no"
				} else {
					requestForOutput = "yes"
					break
				}
			}
		}
	}

	var lifterVO = vo.LifterVO{
		MachineName:      machineName,
		AgvMode:          agvMode,
		IP:               lifter.LifterIP,
		MidwareRunning:   midwareRunning,
		EnableStatus:     strconv.Itoa(int(lifter.EnableStatus)),
		RequestForInput:  requestForInput,
		RequestForOutput: requestForOutput,
		PlcNetStatus:     plcNetStatus,
		ProductType:      productType,
		AddressCode:      addressCode,
	}

	return &lifterVO
}
