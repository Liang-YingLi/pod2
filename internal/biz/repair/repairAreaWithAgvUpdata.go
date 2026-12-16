package repair

import (
	"context"
	"errors"
	"fmt"

	"pod2/global"
	"pod2/internal/biz/repo"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/taskmodel"
)

type AgvTransitionRepo interface {
	AdvanceAgvTask(ctx context.Context, agvTask taskmodel.AgvTask, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error)
}

func TaskNumDelta(taskType, to string) int8 {
	if taskType != "DownNg" {
		return 0
	}
	switch to {
	case global.DeviceTaskStatus4Finished, global.Failed:
		return -1
	case global.AgvMoving:
		return 1
	default:
		return 0
	}
}

// AreaWithAgvUpdata applies an AGV transition and updates the DownNg repair-area counter atomically.
func (svc *Service) AreaWithAgvUpdata(agvTask taskmodel.AgvTask, event taskfsm.Event, fields map[string]interface{}) error {
	res, err := svc.agvTransitionRepo.AdvanceAgvTask(context.Background(), agvTask, event, fields)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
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
	return nil
}
