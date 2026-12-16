package notify

import (
	"context"
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"

	"pod2/internal/server/http/callback/midwaresystemtomcs/notify/dto"

	"github.com/gin-gonic/gin"

	"pod2/global"
	"pod2/internal/model/basemodel"
	"pod2/internal/model/commonmodel"
	"pod2/log"
)

// DeviceCallRequest 设备呼叫任务
func (svc *Handler) DeviceCallRequest(c *gin.Context) {
	var deviceCallRequestDTO dto.DeviceCallRequestDTO
	if err := c.ShouldBindJSON(&deviceCallRequestDTO); err != nil {
		log.Logger.Errorf("%vThe received request parameters are incorrect.%v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"reqCode": deviceCallRequestDTO.ReqCode,
			"code":    "-1",
			"message": "Error:" + err.Error(),
		})
		return
	}

	switch deviceCallRequestDTO.DeviceType {
	case "02": // Buffer
		param, err := json.Marshal(deviceCallRequestDTO.Param)
		if err != nil {
			log.Logger.Errorf("json.Marshal() Error : %v", err)
		}

		var callParam commonmodel.CallList
		if err = json.Unmarshal(param, &callParam); err != nil {
			log.Logger.Errorf("json.Unmarshal() Error : %v", err)
		}

		// 更新Port
		for _, call := range callParam {
			portObj, daoErr := svc.portRepo.GetPortByPortID(call.PortID)
			if daoErr != nil {
				log.Logger.Errorf("Failed to query the Port table according to the PortID. %v", daoErr)
				c.JSON(http.StatusInternalServerError, gin.H{
					"reqCode": deviceCallRequestDTO.ReqCode,
					"code":    "-1",
					"message": "Error:" + err.Error(),
				})
				return
			}

			//默认Vulcan物料
			for index, floors := range call.Floors {
				if floors.MaterialType == "" {
					if floors.TaskCall == global.TestNone {
						call.Floors[index].MaterialType = global.TestNone // 设置默认物料类型为空
					} else {
						call.Floors[index].MaterialType = global.MaterialVulcan // 设置默认物料类型Vulcan
					}
				}
			}

			// 判断当前Floors中的物料状态TaskCall是否均为 "None"
			// 1:有叫料
			callStatus := -1
			for _, cpf := range call.Floors {
				if cpf.TaskCall != "None" {
					callStatus = 1
					break
				}
			}

			portObj.Status = int8(callStatus)
			portObj.LoadType = call.LoadType
			portObj.Floors = call.Floors

			if err := svc.handleTaskUpdate(portObj); err != nil {
				log.Logger.Errorf("handleTaskUpdate err: %v", err)
			}

			if err := svc.portRepo.UpdatePortTODB(portObj); err != nil {
				log.Logger.Errorf("Failed to update the status conditions for task generation in the Port table. %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{
					"reqCode": deviceCallRequestDTO.ReqCode,
					"code":    "-1",
					"message": "Error:" + err.Error(),
				})
				return
			}

		}
	case "03": // lifter
		info, err := json.Marshal(deviceCallRequestDTO.Param)
		if err != nil {
			log.Logger.Errorf("json.Marshal() Error : %v", err)
		}

		var lifterCall commonmodel.LifterCall
		if err := json.Unmarshal(info, &lifterCall); err != nil {
			log.Logger.Errorf("json.Unmarshal() Error : %v", err)
		}

		var MaterialType string
		if lifterCall.MaterialType == "2" {
			MaterialType = global.MaterialUmbriel
		} else if lifterCall.MaterialType == "1" {
			MaterialType = global.MaterialVulcan
		} else if lifterCall.MaterialType == "0" {
			MaterialType = global.MaterialNone
		} else {
			MaterialType = global.MaterialVulcan
		}

		// 参数校验 ???
		if lifterCall.CallFloor != "1" && lifterCall.CallFloor != "2" && lifterCall.LoadType != "1" && lifterCall.LoadType != "2" {
			log.Logger.Errorf("lifterCall.CallFloor  Error : %v", lifterCall.CallFloor)
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    "-1",
				"message": "Parameter Error: callFloor != '1' and '2'",
				"reqCode": deviceCallRequestDTO.ReqCode,
			})
			return
		}

		// lifterCall.CallFloor转为Port.Floors：根据叫料层数，随机分配1、2层的agv
		// 先生成默认值的commonModel.Floors对象
		var floors = commonmodel.Floors{
			commonmodel.FloorStatus{
				Floor:        "1",
				TaskCall:     global.TestNone,
				MaterialType: global.MaterialNone,
			},
			commonmodel.FloorStatus{
				Floor:        "2",
				TaskCall:     global.TestNone,
				MaterialType: global.MaterialNone,
			},
		}

		// 根据叫料类型，赋值不同StuffType	【1：lifter下料、 2：lifter上料】
		randNum := strconv.Itoa(rand.Intn(2) + 1)
		if lifterCall.CallFloor == "1" && lifterCall.LoadType == "1" { // 下料叫料1层，随机更新1或2层为叫料状态
			if lifterCall.MaterialType == global.MaterialVulcan {
				for i, floor := range floors {
					if floor.Floor == randNum {
						floors[i].TaskCall = global.WaitTest  // 下待测试物料
						floors[i].MaterialType = MaterialType // 物料类型
					}
				}
			} else {
				for i, floor := range floors {
					if floor.Floor == "2" {
						floors[i].TaskCall = global.WaitTest  // 上TestOk物料
						floors[i].MaterialType = MaterialType // 物料类型
					}
				}
			}
		} else if lifterCall.CallFloor == "1" && lifterCall.LoadType == "2" { // 上料叫料1层，随机更新1或2层为叫料状态
			var floorTaskCount = map[string]int{"1": 0, "2": 0} // 用来统计每层的任务数量
			waitingWorker, _ := svc.workerRepo.GetAllWaitingWorker()
			for _, worker := range waitingWorker {
				// 统计每一层的任务数量
				for _, floor := range worker.Floors {
					if floor.TaskCall == global.TestOk { // 如果层已有任务
						floorTaskCount[floor.Floor]++
					}
				}
			}
			// 根据任务数选择任务多的层
			var targetFloor string
			if floorTaskCount["1"] > floorTaskCount["2"] {
				targetFloor = "1" // 选择任务数少的层
			} else {
				targetFloor = "2"
			}

			// 更新任务到目标层
			for i, floor := range floors {
				if floor.Floor == targetFloor { // 只更新没有任务的层
					floors[i].TaskCall = global.TestOk
					floors[i].MaterialType = MaterialType // 上待测试物料
					break                                 // 找到任务少的层后，就跳出循环
				}
			}

		} else if lifterCall.CallFloor == "2" && lifterCall.LoadType == "1" { // 下料叫料2层，更新1和2层为叫料状态
			for index := range floors {
				floors[index].TaskCall = global.WaitTest // 下两层待测试物料
				floors[index].MaterialType = MaterialType
			}
		} else if lifterCall.CallFloor == "2" && lifterCall.LoadType == "2" { // 上料叫料2层，更新1和2层为叫料状态
			for index := range floors {
				floors[index].TaskCall = global.TestOk // 上两层TestOk物料
				floors[index].MaterialType = MaterialType
			}
		}

		// 判断当前Floors中的物料状态TaskCall是否均为 "None"
		// 1:有叫料
		callStatus := -1
		if lifterCall.CallFloor != "0" {
			callStatus = 1
		}
		// 更新port
		var portObj = basemodel.Port{
			PortID:   lifterCall.PortID,
			Status:   int8(callStatus),    // 1表示呼叫任务
			LoadType: lifterCall.LoadType, // 任务类型：上料还是下料
			Floors:   floors,
		}

		if err := svc.portRepo.UpdatePortTODB(portObj); err != nil {
			log.Logger.Errorf("Failed to update the status conditions for task generation in the Port table.  %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"reqCode": deviceCallRequestDTO.ReqCode,
				"code":    "-1",
				"message": "Error:" + err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    "0",
		"message": "成功!",
		"reqCode": deviceCallRequestDTO.ReqCode,
	})
}

func (svc *Handler) handleTaskUpdate(portObj basemodel.Port) error {
	changed, err := svc.portDemandRepo.UpdatePortDemand(context.Background(), portObj)
	if err != nil {
		log.Logger.Errorf("Error updating port demand: %v", err)
		return err
	}
	if changed {
		if err := svc.bountyRepo.ClearAllBountyMissions(context.Background()); err != nil {
			log.Logger.Errorf("Error clearing bounty missions: %v", err)
		}
	}
	return nil
}
