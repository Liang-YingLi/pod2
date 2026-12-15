package repair

import (
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/log"
	"time"
)

func AreaWithAgvUpdata(agvTask taskmodel.AgvTask) error {
	// Step 1: Check for DownNg task and update TaskNum accordingly
	if agvTask.TaskType == "DownNg" {
		repairArea, _ := basedao.NewRepairAreaDao().GetRepairAreaByLocation(agvTask.ManualRepairPosition.PositionCode)
		if agvTask.TaskStatus == global.DeviceTaskStatus4Finished || agvTask.TaskStatus == "Failed" {
			// If the status is "Finish" or "Failed", decrease TaskNum
			repairArea.TaskNum = repairArea.TaskNum - 1
		} else if agvTask.TaskStatus == "AgvMoving" {
			// If the status is "AgvMoving", increase TaskNum
			repairArea.TaskNum = repairArea.TaskNum + 1
		}
		repairArea.UpdateTime = time.Now()

		// Update the repair area in the database
		repairAreaUpdateResult := basedao.NewRepairAreaDao().DB.Save(&repairArea)
		if repairAreaUpdateResult.Error != nil {
			log.Logger.Errorf("error: %v", repairAreaUpdateResult.Error)
		}
	}
	err := taskdao.NewAgvtaskdao().UpdateAgvTaskTODB(agvTask)
	if err != nil {
		log.Logger.Errorf(err.Error())
		return err
	}
	return nil
}
