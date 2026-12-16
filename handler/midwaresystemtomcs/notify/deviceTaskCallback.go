package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/basemodel"
	"pod2/db/model/commonmodel"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/log"
	"pod2/service/taskfsm"

	"github.com/gin-gonic/gin"
	// "pod2/service/taskHandler"
)

type DeviceTaskCallbackDTO struct {
	ReqCode    string                 `json:"reqCode"`
	ReqTime    string                 `json:"reqTime"`
	DeviceType string                 `json:"deviceType"`
	DeviceID   string                 `json:"deviceId"`
	Param      map[string]interface{} `json:"param"` // 不同设备可能有不同info，之后再分别解析
}

type RollerTaskCallbackDTO struct {
	Floor         string `json:"floor"`
	LoadType      string `json:"loadType"`
	TaskCode      string `json:"taskCode"`
	TaskStatus    string `json:"taskStatus"`
	ProductStatus string `json:"productStatus"`
}

type BufferTaskCallbackDTO struct {
	TaskCode   string `json:"taskCode"`
	PortID     string `json:"portId"`
	Floor      string `json:"floor"`
	AgvID      string `json:"agvId"`
	TaskStatus string `json:"taskStatus"`
}

type LifterTaskCallbackDTO struct {
	TaskCode   string `json:"taskCode"`
	TaskStatus string `json:"taskStatus"`
}

type ResponseData struct {
	TaskStatus string `json:"taskStatus"` //任务状态，传给MCS什么，就返回什么
}

func DeviceTaskCallback(c *gin.Context) {
	var deviceTaskCallbackDTO DeviceTaskCallbackDTO
	if err := c.ShouldBindJSON(&deviceTaskCallbackDTO); err != nil {
		log.Logger.Errorf("Failed to parse the request parameters: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"reqCode": deviceTaskCallbackDTO.ReqCode,
			"code":    "-1",
			"message": "失败:" + err.Error(),
		})
		return
	}

	switch deviceTaskCallbackDTO.DeviceType {
	case "01": // roller
		param, marshalErr := json.Marshal(deviceTaskCallbackDTO.Param)
		if marshalErr != nil {
			log.Logger.Errorf("json.Marshal() Error : %v", marshalErr)
		}

		var rollerTaskInfo RollerTaskCallbackDTO
		if err := json.Unmarshal(param, &rollerTaskInfo); err != nil {
			log.Logger.Errorf("json.Unmarshal() Error : %v", err)
		}

		rollerTask, err := taskdao.NewRollertaskdao().GetRollerTaskByrollerTaskID(rollerTaskInfo.TaskCode)
		if err != nil {
			log.Logger.Errorf("asdasdads")
		}
		if rollerTask.RollerTaskID == "" {
			log.Logger.Errorf("The task number sent by roller is empty, rollerTaskInfo = %v", rollerTaskInfo)
		}

		// 任务状态=7时，才更新数据库
		if rollerTaskInfo.TaskStatus == "7" {
			// 判断上下料完，roller上是否有料
			if rollerTaskInfo.LoadType == "1" { // 如果roller是下料，那要有产品
				if rollerTaskInfo.ProductStatus != "1" {
					return
				}
			} else if rollerTaskInfo.LoadType == "2" { // 如果roller是上料，那不能有产品
				if rollerTaskInfo.ProductStatus != "2" {
					return
				}
			}

			// 更新rollerTask其层数对应的完成状态
			for index := range rollerTask.FinishFloors {
				if rollerTask.FinishFloors[index].Floor == rollerTaskInfo.Floor {
					rollerTask.FinishFloors[index].FinishStatus = global.RollerFinishStatus4Finish
				}
			}

			if err = taskdao.NewRollertaskdao().UpdateRollerTaskTODB(rollerTask); err != nil {
				log.Logger.Errorf("Failed to update the FinishFloors of rollerTask: %v \n", err)
			}

			//更新Roller的Floors状态
			roller, _ := basedao.NewRollerDao().GetRollerByRollerID(rollerTask.RollerID)
			floors := GetRollerFloorsByMainTask(rollerTask, roller, rollerTaskInfo)
			roller.Floors = floors
			_ = basedao.NewRollerDao().UpdateRollerTODB(roller)
		}

		// 当派遣的层数都完成时，才算任务完成
		finishFlag := true
		for _, rollerTaskFFs := range rollerTask.FinishFloors {
			if rollerTaskFFs.FinishStatus != global.RollerFinishStatus4Finish {
				finishFlag = false
			}
		}
		if finishFlag {
			if res, fireErr := taskfsm.FireRoller(context.Background(), rollerTask.RollerTaskID, taskfsm.EvAllFloorsFinished, nil); fireErr != nil {
				log.Logger.Errorf("update roller task status to DockingCompleted failed: %v", fireErr)
			} else if !res.Applied {
				log.Logger.Warnf("roller docking-completed transition ignored: %+v", res)
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"reqCode": deviceTaskCallbackDTO.ReqCode,
			"code":    "0",
			"message": "success",
			"data":    ResponseData{TaskStatus: rollerTaskInfo.TaskStatus},
		})
	case "02": // buffer
		param, err := json.Marshal(deviceTaskCallbackDTO.Param)
		if err != nil {
			log.Logger.Errorf("json.Marshal() Error : %v", err)
		}

		var bufferTaskInfo BufferTaskCallbackDTO
		if err = json.Unmarshal(param, &bufferTaskInfo); err != nil {
			log.Logger.Errorf("json.Unmarshal() Error : %v", err)
		}

		bufferTask, err := taskdao.NewTcstaskdao().GetTcsTaskByTcsTaskID(bufferTaskInfo.TaskCode)
		if err != nil {
			log.Logger.Errorf("The buffer task order number is not queried. Procedure")
		}
		if bufferTask.MainTaskID == "" {
			log.Logger.Errorf("The buffer task order number is not queried. Procedure, bufferTaskInfo= %v", bufferTaskInfo)
		}

		// 判断任务状态，只有状态值为7时才更新任务状态为 DockingCompleted
		if bufferTaskInfo.TaskStatus == "7" {
			// 更新其层数对应的完成状态
			for index := range bufferTask.FinishFloors {
				if bufferTask.FinishFloors[index].Floor == bufferTaskInfo.Floor {
					bufferTask.FinishFloors[index].FinishStatus = "finish"
				}
			}

			if err = taskdao.NewTcstaskdao().UpdateTcsTaskTODB(bufferTask); err != nil {
				log.Logger.Errorf("update bufferTask.FinishFloors failed: %v \n", err)
			}
		}

		// 当派遣的层数都完成时，才算任务完成
		finishFlag := true
		for _, bufferTaskFFs := range bufferTask.FinishFloors {
			if bufferTaskFFs.FinishStatus != "finish" {
				finishFlag = false
			}
		}
		if finishFlag {
			if res, fireErr := taskfsm.FireTcs(context.Background(), bufferTask.TcsTaskID, taskfsm.EvAllFloorsFinished, nil); fireErr != nil {
				log.Logger.Errorf("update buffer task status to DockingCompleted failed: %v", fireErr)
			} else if !res.Applied {
				log.Logger.Warnf("buffer docking-completed transition ignored: %+v", res)
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"code":    "0",
			"message": "success",
			"reqCode": deviceTaskCallbackDTO.ReqCode,
			"data":    ResponseData{TaskStatus: bufferTaskInfo.TaskStatus},
		})
	case "03": // lifter
		info, err := json.Marshal(deviceTaskCallbackDTO.Param)
		if err != nil {
			log.Logger.Errorf("json.Marshal() Error : %v", err)
		}

		var lifterTaskInfo LifterTaskCallbackDTO
		if err = json.Unmarshal(info, &lifterTaskInfo); err != nil {
			log.Logger.Errorf("json.Unmarshal() Error : %v", err)
		}

		lifterTask, err := taskdao.NewTcstaskdao().GetTcsTaskByTcsTaskID(lifterTaskInfo.TaskCode)
		if err != nil {
			log.Logger.Errorf("The TaskCode of lifterTaskInfo is empty,lifterTaskInfo = %v", lifterTaskInfo)
		}
		if lifterTask.MainTaskID == "" {
			log.Logger.Errorf("The TaskCode of lifterTaskInfo is empty,lifterTaskInfo = %v", lifterTaskInfo)
		}

		// 更新lifterTask.TaskStatus
		if err = taskdao.NewTcstaskdao().UpdateTcsDeviceTaskStatus(lifterTask.TcsTaskID, lifterTaskInfo.TaskStatus); err != nil {
			log.Logger.Errorf("update lifterTask.TaskStatus failed: %v \n", err)
		}

		if lifterTaskInfo.TaskStatus == "7" {
			// 更新其层数对应的完成状态
			for index := range lifterTask.FinishFloors {
				lifterTask.FinishFloors[index].FinishStatus = "finish"
			}
			if err = taskdao.NewTcstaskdao().UpdateTcsFinishFloors(lifterTask.TcsTaskID, lifterTask.FinishFloors); err != nil {
				log.Logger.Errorf("update lifterTask.FinishFloors failed: %v", err)
			}
			if res, fireErr := taskfsm.FireTcs(context.Background(), lifterTask.TcsTaskID, taskfsm.EvAllFloorsFinished, nil); fireErr != nil {
				log.Logger.Errorf("update lifter task status to DockingCompleted failed: %v", fireErr)
			} else if !res.Applied {
				log.Logger.Warnf("lifter docking-completed transition ignored: %+v", res)
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"code":    "0",
			"message": "success",
			"reqCode": deviceTaskCallbackDTO.ReqCode,
			"data":    ResponseData{TaskStatus: lifterTaskInfo.TaskStatus},
		})
	}
}

func GetRollerFloorsByMainTask(rollerTask taskmodel.RollerTask, roller basemodel.Roller, rollerTaskCallbackDTO RollerTaskCallbackDTO) commonmodel.Floors {
	if rollerTask.RollerTaskType == global.Feeding { // 上料
		// 上完料，roller.Floors对应那层就是为None
		for index := range roller.Floors {
			if roller.Floors[index].Floor == rollerTaskCallbackDTO.Floor {
				roller.Floors[index].TaskCall = global.TestNone
				roller.Floors[index].MaterialType = global.MaterialNone
			}
		}
	} else if rollerTask.RollerTaskType == global.UnFeeding { // 下料
		for index := range roller.Floors {
			if roller.Floors[index].Floor == rollerTaskCallbackDTO.Floor {
				for index1 := range rollerTask.ExecuteFloors {
					if rollerTask.ExecuteFloors[index1].Floor == rollerTaskCallbackDTO.Floor {
						roller.Floors[index].TaskCall = rollerTask.ExecuteFloors[index1].TaskCall
						roller.Floors[index].MaterialType = rollerTask.ExecuteFloors[index1].MaterialType
					}
				}
			}
		}
	} else if rollerTask.RollerTaskType == global.TestNgTaskDown { // 下ng料
		for index := range roller.Floors {
			if roller.Floors[index].Floor == rollerTaskCallbackDTO.Floor {
				for index1 := range rollerTask.ExecuteFloors {
					if rollerTask.ExecuteFloors[index1].Floor == rollerTaskCallbackDTO.Floor {
						roller.Floors[index].TaskCall = rollerTask.ExecuteFloors[index1].TaskCall
						roller.Floors[index].MaterialType = rollerTask.ExecuteFloors[index1].MaterialType
					}
				}
			}
		}
	} else { // mainTask的任务类型异常，不知道mainTask的任务类型
		log.Logger.Errorf("rollerTask.RollerTaskType = %v err. Not down, not give, not down_ng", rollerTask.RollerTaskType)

		// 异常情况：既不是上料，也不是下料的话，就全置None吧
		for index := range roller.Floors {
			roller.Floors[index].TaskCall = global.TestNone
			roller.Floors[index].MaterialType = global.MaterialNone
		}
	}

	return roller.Floors
}
