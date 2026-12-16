package rcs

import (
	stdctx "context"
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/global"
	"pod2/log"
	"pod2/service/repair"
	"pod2/service/taskfsm"
	"time"
)

// AgvCallbackParams 参考RCS1.4.2的接口文档
type AgvCallbackParams struct {
	AreaCode            string  `json:"areaCode" bson:"areaCode"`
	BerthCode           string  `json:"berthCode" bson:"berthCode"`
	CallCode            string  `json:"callCode" bson:"callCode"`
	CallTyp             string  `json:"callTyp" bson:"callTyp"`
	ClientCode          string  `json:"clientCode" bson:"clientCode"`
	CooX                float32 `json:"cooX" bson:"cooX"`
	CooY                float32 `json:"cooY" bson:"cooY"`
	CtnrCode            string  `json:"ctnrCode" bson:"ctnrCode"`
	CtnrTyp             string  `json:"ctnrTyp" bson:"ctnrTyp"`
	CurrentCallCode     string  `json:"currentCallCode" bson:"currentCallCode"`
	CurrentPositionCode string  `json:"currentPositionCode" bson:"currentPositionCode"`
	Data                string  `json:"data" bson:"data"`
	IndBind             string  `json:"indBind" bson:"indBind"`
	MapCode             string  `json:"mapCode" bson:"mapCode"`
	MapDataCode         string  `json:"mapDataCode" bson:"mapDataCode"`
	MapShortName        string  `json:"mapShortName" bson:"mapShortName"`
	MaterialLot         string  `json:"materialLot" bson:"materialLot"`
	Method              string  `json:"method" bson:"method"`
	OrgCode             string  `json:"orgCode" bson:"orgCode"`
	PodCode             string  `json:"podCode" bson:"podCode"`
	PodDir              string  `json:"podDir" bson:"podDir"`
	PodNum              string  `json:"podNum" bson:"podNum"`
	PodTyp              string  `json:"podTyp" bson:"podTyp"`
	ReqCode             string  `json:"reqCode" bson:"reqCode"`
	ReqTime             string  `json:"reqTime" bson:"reqTime"`
	RobotCode           string  `json:"robotCode" bson:"robotCode"`
	StgBinCode          string  `json:"stgBinCode" bson:"stgBinCode"`
	TaskCode            string  `json:"taskCode" bson:"taskCode"`
	TaskTyp             string  `json:"taskTyp" bson:"taskTyp"`
	TokenCode           string  `json:"tokenCode" bson:"tokenCode"`
	Username            string  `json:"username" bson:"username"`
	WbCode              string  `json:"wbCode" bson:"wbCode"`
}

// {'action': ”, 'areaCode': ”, 'berthCode': ”, 'callCode': '030000EE030000', 'callTyp': ”, 'clientCode': ”, 'cooX': 34000.0, 'cooY': 30000.0, 'ctnrCode': ”, 'ctnrTyp': ”, 'currentCallCode': '034000EE030000', 'currentPositionCode': '034000EE030000', 'data': ”, 'indBind': ”, 'mapCode': 'EE', 'mapDataCode': '034000EE030000', 'mapShortName': ”, 'materialLot': ”, 'method': 'agvTaskCompelete', 'orgCode': ”, 'podCode': ”, 'podDir': ”, 'podNum': ”, 'podTyp': ”, 'reqCode': '18F12D73B7513JN', 'reqTime': '2024-04-24 18:20:46', 'robotCode': '2205', 'stgBinCode': ”, 'subTaskNum': ”, 'taskCode': '20240425822002', 'taskTyp': ”, 'tokenCode': ”, 'username': ”, 'wbCode': '030000EE030000'}
// AgvCallback AGV发送到位信号：通知MCS系统AGV已到达指定位置
func AgvCallback(context *gin.Context) {
	var params AgvCallbackParams
	if err := context.BindJSON(&params); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"code":    "-1",
			"message": "失败:" + err.Error(),
			"reqCode": params.ReqCode,
		})
		log.Logger.Errorf("RCS request failed: %v \n", err.Error())
		return
	}

	mainTask, _ := taskdao.NewMaintaskdao().GetMainTaskByAgvTaskID(params.TaskCode)
	agvTask, err := taskdao.NewAgvtaskdao().GetAgvTaskByTaskCode(params.TaskCode)
	if err != nil {
		log.Logger.Errorf("error: %v", err)
	}

	// FromPosition和ToPosition可能会是同一个坐标，所以得再判断RCS回传的 method 字段
	fromPositionCode := agvTask.FromPosition.PositionCode
	manualRepairPosition := agvTask.ManualRepairPosition.PositionCode
	toPosition := agvTask.ToPosition.PositionCode

	//agvtaskdao := taskdao.NewAgvtaskdao()
	// 根据小车的当前位置是否在fromPositionCode(即料口位置)上，来判断是通知AgvArrived，还是AgvContinue任务完成
	if params.CurrentPositionCode == fromPositionCode || params.CurrentPositionCode == toPosition || params.CurrentPositionCode == manualRepairPosition { // Agv到达料口、或维修后回到暂驻点
		if mainTask.Status == global.AgvMoving && agvTask.TaskStatus == global.AgvMoving {
			// 更新AgvTask状态
			// 必要先更新agvTask表，再mainTask表。否则任务恢复那边，会查到agvTask的到达时间为空，导致出问题
			arrivalTime := time.Now()
			err = repair.AreaWithAgvUpdata(agvTask, taskfsm.EvArrivedAtPort, map[string]interface{}{"arrival_time": &arrivalTime})
			if err != nil {
				log.Logger.Errorf(err.Error())
			}

			// 更新主任务状态
			res, fireErr := taskfsm.FireMain(stdctx.Background(), mainTask.MainTaskID, taskfsm.EvAgvArrived, nil)
			if fireErr != nil {
				err = fireErr
			}
			if err != nil {
				log.Logger.Errorf("Failed to update the main task status to AgvArrived.")
			} else if !res.Applied {
				log.Logger.Warnf("main task arrival transition ignored: %+v", res)
			}

			agv, _ := basedao.NewAgvDao().GetAgvByAgvID(mainTask.AgvID)
			agv.CurrentPosition = params.CurrentPositionCode
			_ = basedao.NewAgvDao().UpdateAgvStatus(agv)
		} else if mainTask.Status == global.AgvContinue && agvTask.TaskStatus == global.AgvContinue { // agv继续任务完成，修改主任务状态为 Finished
			// 更新主任务状态
			res, fireErr := taskfsm.FireMain(stdctx.Background(), mainTask.MainTaskID, taskfsm.EvContinueCompleted, nil)
			if fireErr != nil {
				log.Logger.Errorf("Failed to update the main task status to Finished: %v", fireErr)
			} else if !res.Applied {
				log.Logger.Warnf("main task completion transition ignored: %+v", res)
			} else {
				// 更新Port的最新状态,解锁Port
				if mainTask.TaskType != global.TestNgTaskDown { // 因为DownNg也共用"AgvContinue"，但又需要分开处理，不然"检查料口是否有任务"那边会锁住
					portObj, _ := basedao.NewPortDao().GetPortByPortID(mainTask.PortID)
					portObj.LOCK = global.UNLOCK
					result := basedao.NewPortDao().UpdatePortTODB(portObj)
					if result != nil {
						log.Logger.Errorf("Failed to update the Port status in the Port table to UNCALL after the task is completed")
					}
				}

				// 更新AgvTask中状态
				err = repair.AreaWithAgvUpdata(agvTask, taskfsm.EvContinueCompleted, nil)
				if err != nil {
					log.Logger.Errorf(err.Error())
				}
				log.Logger.Infof("Main Task Status: %s | AgvTask && MainTask Finished!\n", res.To)

				//TODO 继续任务完成后更新了MainTask和AgvTask 的任务状态之后，还要重置agv的状态信息
				//TODO 如果运行在任务在对接完成后就可以接新的任务，就要打断现有后续的任务，需要对先有任务状态进行更新确保正常结束，同时还要重新确定释放AGV的时机
				agv, getErr := basedao.NewAgvDao().GetAgvByAgvID(agvTask.AgvCode)
				if getErr != nil {
					log.Logger.Errorf("Failed to obtain the AGV information!")
				}
				agv.Lock = global.UNLOCK // 无任务
				if err = basedao.NewAgvDao().UpdateAgvStatus(agv); err != nil {
					log.Logger.Errorf("There is an exception in resetting the status information of the AGV! ")
				}
			}
		} else if mainTask.Status == global.AgvMovingToRepair && agvTask.TaskStatus == global.AgvMovingToRepair {
			// 更新agv的当前位置为维修区
			agv, _ := basedao.NewAgvDao().GetAgvByAgvID(mainTask.AgvID)
			agv.CurrentPosition = params.CurrentPositionCode
			_ = basedao.NewAgvDao().UpdateAgvStatus(agv)

			// 更新AgvTask状态
			err = repair.AreaWithAgvUpdata(agvTask, taskfsm.EvArrivedInRepair, nil)
			if err != nil {
				log.Logger.Errorf(err.Error())
			}

			// 更新mainTask状态为AgvArrivedRepairingArea
			res, fireErr := taskfsm.FireMain(stdctx.Background(), mainTask.MainTaskID, taskfsm.EvArrivedInRepair, nil)
			if fireErr != nil {
				err = fireErr
			}
			if err != nil {
				log.Logger.Errorf("Failed to update the main task status to AgvArrivedRepairingArea. err: %v \n", err)
			} else if !res.Applied {
				log.Logger.Warnf("main task repair-arrival transition ignored: %+v", res)
			}
		} else {
			log.Logger.Infof("The mainTask of this row is = %v | Error: The status of the main task is abnormal\n", mainTask)
		}
	}

	// 告诉RCS成功收到
	context.JSON(http.StatusOK, gin.H{
		"code":    "0",
		"message": "success",
		"reqCode": params.ReqCode,
		"data":    "响应成功",
	})

}
