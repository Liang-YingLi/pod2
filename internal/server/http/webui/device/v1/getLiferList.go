package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"pod2/global"
	"pod2/internal/model/basemodel"
	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/vo"
)

func (d *DeviceController) GetLifterList(c *gin.Context) (string, any, error) {
	lifterList, err := d.Service.GetLiferList()
	if err != nil {
		return c.Query("reqCode"), nil, apperr.Internal(err)
	}

	var lifterVOList []*vo.LifterVO
	for _, lifter := range lifterList.LifterList {
		lifterVO := d.getLifterListRespond(lifter)
		lifterVOList = append(lifterVOList, lifterVO)
	}

	return c.Query("reqCode"), lifterVOList, nil
}

func (d *DeviceController) getLifterListRespond(lifter *basemodel.Lifter) *vo.LifterVO {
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
			port, _ := d.Service.GetPortByID(loadPort)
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
			port, _ := d.Service.GetPortByID(unloadPort)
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
