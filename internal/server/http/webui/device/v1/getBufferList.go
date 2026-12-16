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

func (d *DeviceController) GetBufferList(c *gin.Context) (string, any, error) {
	bufferList, err := d.Service.GetBufferList()
	if err != nil {
		return c.Query("reqCode"), nil, apperr.Internal(err)
	}

	for _, buffer := range bufferList.BufferList {
		log.Logger.Infof("buffer: %+v", *buffer)
	}

	var bufferVOList []*vo.BufferVO
	for _, buffer := range bufferList.BufferList {
		bufferVO := d.getBufferListRespond(buffer)
		bufferVOList = append(bufferVOList, bufferVO)
	}

	return c.Query("reqCode"), bufferVOList, nil
}

func (d *DeviceController) getBufferListRespond(buffer *basemodel.Buffer) *vo.BufferVO {
	var agvMode string
	if buffer.UsableStatus == 1 {
		agvMode = "yes"
	} else if buffer.UsableStatus == 2 {
		agvMode = "no"
	}

	var plcNetStatus string //删除
	if buffer.PlcNetStatus == 1 {
		plcNetStatus = "connected"
	} else {
		plcNetStatus = "disconnected"
	}

	var midwareRunning string
	if buffer.MidWareNetStatus == 1 {
		midwareRunning = "yes"
	} else if buffer.MidWareNetStatus == 2 {
		midwareRunning = "no"
	}

	var upperLeftRequestForInput string
	var lowerLeftRequestForInput string
	var productType = global.MaterialNone
	var loadPortAddressCode string
	var unloadPortAddressCode string
	var fAUnloadAddressCode string
	for _, loadPortID := range buffer.LoadPortList {
		port, _ := d.Service.GetPortByID(loadPortID)
		loadPortAddressCode = port.PortLocation
		for _, floorStatus := range port.Floors {
			if floorStatus.Floor == "2" {
				if floorStatus.MaterialType == global.MaterialVulcan && productType != global.MaterialVulcan {
					productType = floorStatus.MaterialType
				}
				if floorStatus.MaterialType == global.MaterialUmbriel && productType != global.MaterialUmbriel {
					productType = floorStatus.MaterialType
				}
				if floorStatus.TaskCall == global.TestNone {
					upperLeftRequestForInput = "no"
				} else {
					upperLeftRequestForInput = "yes"
				}

			}

			if floorStatus.Floor == "1" {
				if floorStatus.MaterialType == global.MaterialVulcan && productType != global.MaterialVulcan {
					productType = floorStatus.MaterialType
				}
				if floorStatus.MaterialType == global.MaterialUmbriel && productType != global.MaterialUmbriel {
					productType = floorStatus.MaterialType
				}
				if floorStatus.TaskCall == global.TestNone {
					lowerLeftRequestForInput = "no"
				} else {
					lowerLeftRequestForInput = "yes"
				}
			}
		}
	}

	var upperRightRequestForOutput string
	var lowerRightRequestForOutput string
	for _, unloadPortID := range buffer.UnloadPortList {
		port, _ := d.Service.GetPortByID(unloadPortID)
		unloadPortAddressCode = port.PortLocation
		fAUnloadAddressCode = port.RepairLocation
		for _, floorStatus := range port.Floors {
			if floorStatus.Floor == "2" {
				if floorStatus.MaterialType == global.MaterialVulcan && productType != global.MaterialVulcan {
					productType = floorStatus.MaterialType
				}
				if floorStatus.MaterialType == global.MaterialUmbriel && productType != global.MaterialUmbriel {
					productType = floorStatus.MaterialType
				}
				if floorStatus.TaskCall == global.TestNone {
					upperRightRequestForOutput = "no"
				} else {
					upperRightRequestForOutput = "yes"
				}

			}

			if floorStatus.Floor == "1" {
				if floorStatus.MaterialType == global.MaterialVulcan && productType != global.MaterialVulcan {
					productType = floorStatus.MaterialType
				}
				if floorStatus.MaterialType == global.MaterialUmbriel && productType != global.MaterialUmbriel {
					productType = floorStatus.MaterialType
				}
				if floorStatus.TaskCall == global.TestNone {
					lowerRightRequestForOutput = "no"
				} else {
					lowerRightRequestForOutput = "yes"
				}
			}
		}
	}

	var bufferVO = vo.BufferVO{
		MachineName:                buffer.BufferID,
		AgvMode:                    agvMode,
		IP:                         buffer.BufferIP,
		MidwareRunning:             midwareRunning,
		EnableStatus:               strconv.Itoa(int(buffer.EnableStatus)),
		UpperLeftRequestForInput:   upperLeftRequestForInput,
		LowerLeftRequestForInput:   lowerLeftRequestForInput,
		UpperRightRequestForOutput: upperRightRequestForOutput,
		LowerRightRequestForOutput: lowerRightRequestForOutput,

		PlcNetStatus:          plcNetStatus,
		ProductType:           productType,
		LoadPortAddressCode:   loadPortAddressCode,
		UnLoadPortAddressCode: unloadPortAddressCode,
		FAUnLoadAddressCode:   fAUnloadAddressCode,
	}

	return &bufferVO
}
