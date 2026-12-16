package notify

import (
	"context"
	"net/http"

	"pod2/internal/server/http/callback/midwaresystemtomcs/notify/dto"

	"github.com/gin-gonic/gin"

	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/log"
)

// LeaveRepairArea 离开人工维修区确认
func (svc *Handler) LeaveRepairArea(c *gin.Context) {
	var leaveRepairAreaDTO dto.LeaveRepairAreaDTO
	if err := c.ShouldBindJSON(&leaveRepairAreaDTO); err != nil {
		log.Logger.Errorf("Failed to parse the request parameters of leaveRepairAreaDTO: %v", err)
		return
	}

	// 只会是上层有料，下层没料
	if !(leaveRepairAreaDTO.ReadProductStatus.UpperFloor == "2" && leaveRepairAreaDTO.ReadProductStatus.LowerFloor == "2") {
		return
	}

	roller, err := svc.rollerRepo.GetRollerByRollerID(leaveRepairAreaDTO.DeviceID)
	if err != nil {
		log.Logger.Errorf("GetRollerIPByRollerID err: %v", err)
		return
	}

	// 不在维修区，就不执行下面逻辑
	// 找到agvTask.TaskType = TestNgTaskDown，且 agvTask.TaskStatus =AgvArrivedRepairingArea
	agvTask, _ := svc.agvTaskRepo.GetAgvTaskByAgvCodeAndTaskStatus(roller.BindAgvID, global.AgvArrivedInRepair)
	if agvTask.TaskStatus == "" { // 找不到agvTask就证明没到RepairingArea，不执行下面逻辑
		log.Logger.Infof("a----------")
		return
	}
	log.Logger.Infof("Find the task ticket number leaving the maintenance area. \n  MainTaskID = %v, \n AgvTaskID = %v", agvTask.MainTaskID, agvTask.AgvTaskID)

	// 更新AgvTask状态
	err = svc.repair.AreaWithAgvUpdata(agvTask, taskfsm.EvLeaveRepair, nil)
	if err != nil {
		log.Logger.Errorf("Failed to update the AGV task status (AgvMoving) via snCodeScan. Error: %v", err)
		return
	}

	// 更新mainTask状态为AgvMoving
	mainTask, _ := svc.mainTaskRepo.GetMainTaskByAgvTaskID(agvTask.AgvTaskID)
	res, fireErr := svc.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvLeaveRepair, nil)
	if fireErr != nil {
		log.Logger.Errorf("Failed to update the main task status to AgvMoving via snCodeScan err: %v \n", fireErr)
	} else if !res.Applied {
		log.Logger.Warnf("leave repair main transition ignored: %+v", res)
	} else {
		// 发送RCS，让agvContinue
		status, message := svc.rcs.RecoverTask(agvTask.AgvTaskID)
		if !status {
			log.Logger.Errorf("In repair area, send RCS for leave err: %v \n", message)
			return
		}
		log.Logger.Infof("/LeaveRepairArea api execution completed")
	}

	c.JSON(http.StatusOK, gin.H{
		"reqCode": leaveRepairAreaDTO.ReqCode,
		"code":    "0",
		"message": "success",
	})
}
