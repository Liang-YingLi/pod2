package notify

import (
	"context"
	"encoding/json"
	"net/http"

	"pod2/internal/server/http/callback/midwaresystemtomcs/notify/dto"

	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/basemodel"
	"pod2/internal/model/commonmodel"
	"pod2/internal/model/taskmodel"
	"pod2/internal/pkg/httpresp"
	"pod2/log"

	"github.com/gin-gonic/gin"
	// "pod2/service/taskHandler"
)

func (svc *Handler) DeviceTaskCallback(c *gin.Context) {
	var deviceTaskCallbackDTO dto.DeviceTaskCallbackDTO
	if err := c.ShouldBindJSON(&deviceTaskCallbackDTO); err != nil {
		log.Logger.Errorf("Failed to parse the request parameters: %v", err)
		httpresp.Failure(c, http.StatusBadRequest, "参数解析错误: "+err.Error())
		return
	}

	switch deviceTaskCallbackDTO.DeviceType {
	case "01": // roller
		param, marshalErr := json.Marshal(deviceTaskCallbackDTO.Param)
		if marshalErr != nil {
			log.Logger.Errorf("json.Marshal() Error : %v", marshalErr)
		}

		var rollerTaskInfo dto.RollerTaskCallbackDTO
		if err := json.Unmarshal(param, &rollerTaskInfo); err != nil {
			log.Logger.Errorf("json.Unmarshal() Error : %v", err)
		}

		rollerTask, err := svc.rollerTaskRepo.GetRollerTaskByrollerTaskID(rollerTaskInfo.TaskCode)
		if err != nil {
			log.Logger.Errorf("asdasdads")
		}
		if rollerTask.RollerTaskID == "" {
			log.Logger.Errorf("The task number sent by roller is empty, rollerTaskInfo = %v", rollerTaskInfo)
		}
		if rollerTask.RollerTaskID == "" || !svc.canHandleDeviceCallback(rollerTask.MainTaskID, rollerTask.RollerTaskStatus) {
			log.Logger.Warnf("ignore roller task callback: task=%s status=%s main=%s",
				rollerTask.RollerTaskID, rollerTask.RollerTaskStatus, rollerTask.MainTaskID)
			httpresp.Success(c, dto.ResponseData{TaskStatus: rollerTaskInfo.TaskStatus})
			return
		}

		// 任务状态=7时，才更新数据库
		if rollerTaskInfo.TaskStatus == "7" {
			// 判断上下料完，roller上是否有料
			if rollerTaskInfo.LoadType == "1" { // 如果roller是下料，那要有产品
				if rollerTaskInfo.ProductStatus != "1" {
					httpresp.Success(c, nil)
					return
				}
			} else if rollerTaskInfo.LoadType == "2" { // 如果roller是上料，那不能有产品
				if rollerTaskInfo.ProductStatus != "2" {
					httpresp.Success(c, nil)
					return
				}
			}

			// 更新rollerTask其层数对应的完成状态
			for index := range rollerTask.FinishFloors {
				if rollerTask.FinishFloors[index].Floor == rollerTaskInfo.Floor {
					rollerTask.FinishFloors[index].FinishStatus = global.RollerFinishStatus4Finish
				}
			}

			if err = svc.rollerTaskRepo.UpdateRollerTaskTODB(rollerTask); err != nil {
				log.Logger.Errorf("Failed to update the FinishFloors of rollerTask: %v \n", err)
			}

			//更新Roller的Floors状态
			roller, _ := svc.rollerRepo.GetRollerByRollerID(rollerTask.RollerID)
			floors := svc.GetRollerFloorsByMainTask(rollerTask, roller, rollerTaskInfo)
			roller.Floors = floors
			_ = svc.rollerRepo.UpdateRollerTODB(roller)
		}

		// 当派遣的层数都完成时，才算任务完成
		finishFlag := true
		for _, rollerTaskFFs := range rollerTask.FinishFloors {
			if rollerTaskFFs.FinishStatus != global.RollerFinishStatus4Finish {
				finishFlag = false
			}
		}
		if finishFlag {
			if res, fireErr := svc.taskFSM.FireRoller(context.Background(), rollerTask.RollerTaskID, taskfsm.EvAllFloorsFinished, nil); fireErr != nil {
				log.Logger.Errorf("update roller task status to DockingCompleted failed: %v", fireErr)
			} else if !res.Applied {
				log.Logger.Warnf("roller docking-completed transition ignored: %+v", res)
			}
		}

		httpresp.Success(c, dto.ResponseData{TaskStatus: rollerTaskInfo.TaskStatus})
	case "02": // buffer
		param, err := json.Marshal(deviceTaskCallbackDTO.Param)
		if err != nil {
			log.Logger.Errorf("json.Marshal() Error : %v", err)
		}

		var bufferTaskInfo dto.BufferTaskCallbackDTO
		if err = json.Unmarshal(param, &bufferTaskInfo); err != nil {
			log.Logger.Errorf("json.Unmarshal() Error : %v", err)
		}

		bufferTask, err := svc.tcsTaskRepo.GetTcsTaskByTcsTaskID(bufferTaskInfo.TaskCode)
		if err != nil {
			log.Logger.Errorf("The buffer task order number is not queried. Procedure")
		}
		if bufferTask.MainTaskID == "" {
			log.Logger.Errorf("The buffer task order number is not queried. Procedure, bufferTaskInfo= %v", bufferTaskInfo)
		}
		if bufferTask.TcsTaskID == "" || !svc.canHandleDeviceCallback(bufferTask.MainTaskID, bufferTask.PortTaskStatus) {
			log.Logger.Warnf("ignore buffer task callback: task=%s status=%s main=%s",
				bufferTask.TcsTaskID, bufferTask.PortTaskStatus, bufferTask.MainTaskID)
			httpresp.Success(c, dto.ResponseData{TaskStatus: bufferTaskInfo.TaskStatus})
			return
		}

		// 判断任务状态，只有状态值为7时才更新任务状态为 DockingCompleted
		if bufferTaskInfo.TaskStatus == "7" {
			// 更新其层数对应的完成状态
			for index := range bufferTask.FinishFloors {
				if bufferTask.FinishFloors[index].Floor == bufferTaskInfo.Floor {
					bufferTask.FinishFloors[index].FinishStatus = "finish"
				}
			}

			if err = svc.tcsTaskRepo.UpdateTcsTaskTODB(bufferTask); err != nil {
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
			if res, fireErr := svc.taskFSM.FireTcs(context.Background(), bufferTask.TcsTaskID, taskfsm.EvAllFloorsFinished, nil); fireErr != nil {
				log.Logger.Errorf("update buffer task status to DockingCompleted failed: %v", fireErr)
			} else if !res.Applied {
				log.Logger.Warnf("buffer docking-completed transition ignored: %+v", res)
			}
		}

		httpresp.Success(c, dto.ResponseData{TaskStatus: bufferTaskInfo.TaskStatus})
	case "03": // lifter
		info, err := json.Marshal(deviceTaskCallbackDTO.Param)
		if err != nil {
			log.Logger.Errorf("json.Marshal() Error : %v", err)
		}

		var lifterTaskInfo dto.LifterTaskCallbackDTO
		if err = json.Unmarshal(info, &lifterTaskInfo); err != nil {
			log.Logger.Errorf("json.Unmarshal() Error : %v", err)
		}

		lifterTask, err := svc.tcsTaskRepo.GetTcsTaskByTcsTaskID(lifterTaskInfo.TaskCode)
		if err != nil {
			log.Logger.Errorf("The TaskCode of lifterTaskInfo is empty,lifterTaskInfo = %v", lifterTaskInfo)
		}
		if lifterTask.MainTaskID == "" {
			log.Logger.Errorf("The TaskCode of lifterTaskInfo is empty,lifterTaskInfo = %v", lifterTaskInfo)
		}
		if lifterTask.TcsTaskID == "" || !svc.canHandleDeviceCallback(lifterTask.MainTaskID, lifterTask.PortTaskStatus) {
			log.Logger.Warnf("ignore lifter task callback: task=%s status=%s main=%s",
				lifterTask.TcsTaskID, lifterTask.PortTaskStatus, lifterTask.MainTaskID)
			httpresp.Success(c, dto.ResponseData{TaskStatus: lifterTaskInfo.TaskStatus})
			return
		}

		// 更新lifterTask.TaskStatus
		if err = svc.tcsTaskRepo.UpdateTcsDeviceTaskStatus(lifterTask.TcsTaskID, lifterTaskInfo.TaskStatus); err != nil {
			log.Logger.Errorf("update lifterTask.TaskStatus failed: %v \n", err)
		}

		if lifterTaskInfo.TaskStatus == "7" {
			// 更新其层数对应的完成状态
			for index := range lifterTask.FinishFloors {
				lifterTask.FinishFloors[index].FinishStatus = "finish"
			}
			if err = svc.tcsTaskRepo.UpdateTcsFinishFloors(lifterTask.TcsTaskID, lifterTask.FinishFloors); err != nil {
				log.Logger.Errorf("update lifterTask.FinishFloors failed: %v", err)
			}
			if res, fireErr := svc.taskFSM.FireTcs(context.Background(), lifterTask.TcsTaskID, taskfsm.EvAllFloorsFinished, nil); fireErr != nil {
				log.Logger.Errorf("update lifter task status to DockingCompleted failed: %v", fireErr)
			} else if !res.Applied {
				log.Logger.Warnf("lifter docking-completed transition ignored: %+v", res)
			}
		}

		httpresp.Success(c, dto.ResponseData{TaskStatus: lifterTaskInfo.TaskStatus})
	default:
		httpresp.Failure(c, http.StatusBadRequest, "未知设备类型")
	}
}

func (svc *Handler) GetRollerFloorsByMainTask(rollerTask taskmodel.RollerTask, roller basemodel.Roller, rollerTaskCallbackDTO dto.RollerTaskCallbackDTO) commonmodel.Floors {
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

func (svc *Handler) canHandleDeviceCallback(mainTaskID, taskStatus string) bool {
	if mainTaskID == "" {
		return false
	}
	mainTask, err := svc.mainTaskRepo.GetMainTaskByID(mainTaskID)
	if err != nil || mainTask.MainTaskID == "" {
		return false
	}
	if !taskfsm.AcceptsDeviceDocking(mainTask.Status) {
		return false
	}
	return taskStatus == global.DeviceTaskStatus4Ready || taskStatus == global.Docking
}
