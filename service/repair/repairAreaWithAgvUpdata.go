package repair

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"pod2/db/dao/basedao"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/log"
	"pod2/service/taskfsm"
	"time"
)

// AreaWithAgvUpdata is the single place that applies an AGV subtask state
// transition and maintains the DownNg repair-area counter in the same call.
func AreaWithAgvUpdata(agvTask taskmodel.AgvTask, event taskfsm.Event, fields map[string]interface{}) error {
	res, err := taskfsm.FireAgv(context.Background(), agvTask.AgvTaskID, event, fields)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	if !res.Applied {
		if res.Ignored && taskfsm.IsIgnoredNoop(event, res.From) {
			return nil
		}
		return fmt.Errorf("agv task %s transition %s rejected: %+v", agvTask.AgvTaskID, event, res)
	}

	// Step 1: Check for DownNg task and update TaskNum accordingly
	if agvTask.TaskType == "DownNg" {
		repairArea, _ := basedao.NewRepairAreaDao().GetRepairAreaByLocation(agvTask.ManualRepairPosition.PositionCode)
		if res.To == global.DeviceTaskStatus4Finished || res.To == global.Failed {
			// If the status is "Finish" or "Failed", decrease TaskNum
			repairArea.TaskNum = repairArea.TaskNum - 1
		} else if res.To == global.AgvMoving {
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
	return nil
}
