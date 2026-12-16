package taskhandler

import (
	"context"
	"errors"

	"pod2/internal/biz/repo"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/taskmodel"
	"pod2/log"
)

// fireMainEvent applies a main-task transition and keeps the caller's local
// copy in sync. It returns false when the transition was rejected or conflicted.
func (svc *Service) fireMainEvent(task *taskmodel.MainTask, event taskfsm.Event, fields map[string]interface{}) bool {
	res, err := svc.taskFSM.FireMain(context.Background(), task.MainTaskID, event, fields)
	if err != nil {
		log.Logger.Errorf("main task %s transition %s failed: %v", task.MainTaskID, event, err)
		return false
	}
	if !res.Applied {
		log.Logger.Debugf("main task %s transition %s ignored: %+v", task.MainTaskID, event, res)
		return false
	}
	res.ApplyMain(task)
	return true
}

func (svc *Service) fireTcsEvent(task *taskmodel.TcsTask, event taskfsm.Event, fields map[string]interface{}) bool {
	res, err := svc.taskFSM.FireTcs(context.Background(), task.TcsTaskID, event, fields)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return true
		}
		log.Logger.Errorf("tcs task %s transition %s failed: %v", task.TcsTaskID, event, err)
		return false
	}
	if !res.Applied {
		if res.Ignored && taskfsm.IsIgnoredNoop(event, res.From) {
			return true
		}
		log.Logger.Debugf("tcs task %s transition %s ignored: %+v", task.TcsTaskID, event, res)
		return false
	}
	res.ApplyTcs(task)
	return true
}

func (svc *Service) fireRollerEvent(task *taskmodel.RollerTask, event taskfsm.Event, fields map[string]interface{}) bool {
	res, err := svc.taskFSM.FireRoller(context.Background(), task.RollerTaskID, event, fields)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return true
		}
		log.Logger.Errorf("roller task %s transition %s failed: %v", task.RollerTaskID, event, err)
		return false
	}
	if !res.Applied {
		if res.Ignored && taskfsm.IsIgnoredNoop(event, res.From) {
			return true
		}
		log.Logger.Debugf("roller task %s transition %s ignored: %+v", task.RollerTaskID, event, res)
		return false
	}
	res.ApplyRoller(task)
	return true
}

func (svc *Service) fireAgvEvent(task *taskmodel.AgvTask, event taskfsm.Event, fields map[string]interface{}) bool {
	if err := svc.repair.AreaWithAgvUpdata(*task, event, fields); err != nil {
		log.Logger.Errorf("agv task %s transition %s failed: %v", task.AgvTaskID, event, err)
		return false
	}
	return true
}
