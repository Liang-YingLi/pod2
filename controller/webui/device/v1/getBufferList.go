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

func (d *DeviceController) GetBufferList(c *gin.Context) {
	bufferList, err := d.Service.GetBufferList()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for _, buffer := range bufferList.BufferList {
		log.Logger.Infof("buffer: %+v", *buffer)
	}

	var bufferVOList []*vo.BufferVO
	for _, buffer := range bufferList.BufferList {
		bufferVO := getBufferListRespond(buffer)
		bufferVOList = append(bufferVOList, bufferVO)
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": c.Query("reqCode"),
		"code":    "0",
		"message": "success",
		"data":    bufferVOList,
	})
}

func getBufferListRespond(buffer *basemodel.Buffer) *vo.BufferVO {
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
		port, _ := basedao.NewPortDao().GetPortByPortID(loadPortID)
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
		port, _ := basedao.NewPortDao().GetPortByPortID(unloadPortID)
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
