package taskhandler

import (
	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/taskmodel"
	"pod2/log"
)

func (svc *Service) abortDockingTask(mainTask taskmodel.MainTask, rollerFailed, tcsFailed bool, reason string) {
	log.Logger.Warnf("Abort docking task %s: %s", mainTask.MainTaskID, reason)
	tcsCancelOK, rollerCancelOK, agvCancelOK := svc.cancelDockingSubtasks(mainTask)
	svc.lockFailedDockingDevices(mainTask, rollerFailed || !rollerCancelOK, tcsFailed || !tcsCancelOK)

	if !svc.fireMainEvent(&mainTask, taskfsm.EvSubtaskCreateFailed, map[string]interface{}{"cancel_reason": reason}) {
		log.Logger.Errorf("Abort docking task: transition main task %s to %s failed", mainTask.MainTaskID, global.FailCreateSubTasks)
		return
	}
	if !svc.fireMainEvent(&mainTask, taskfsm.EvSubtaskCreateFailedResolved, nil) {
		log.Logger.Errorf("Abort docking task: transition main task %s to Failed failed", mainTask.MainTaskID)
	}
	if agvCancelOK {
		if ok := svc.ReleaseLock(mainTask); !ok {
			log.Logger.Errorf("Abort docking task: release lock for main task %s failed", mainTask.MainTaskID)
		}
	} else {
		log.Logger.Errorf("Abort docking task: AGV task cancellation not confirmed, keep AGV and port locked for main task %s", mainTask.MainTaskID)
	}
}

func (svc *Service) cancelDockingSubtasks(mainTask taskmodel.MainTask) (tcsCancelOK, rollerCancelOK, agvCancelOK bool) {
	tcsCancelOK, rollerCancelOK, agvCancelOK = true, true, true
	tcsTask, _ := svc.tcsTaskRepo.GetTcsTaskByMainTaskID(mainTask.MainTaskID)
	if tcsTask.TcsTaskID != "" && tcsTask.PortTaskStatus != global.Failed {
		if svc.isTcsTaskDeviceOnline(tcsTask) {
			if err := svc.tcs.CancelTcsTask(mainTask); err != nil {
				log.Logger.Errorf("Abort docking task: cancel tcs task %s failed: %v", tcsTask.TcsTaskID, err)
				tcsCancelOK = false
			}
		} else {
			log.Logger.Errorf("Abort docking task: tcs device %s is offline, cancel tcs task %s not confirmed", tcsTask.DeviceID, tcsTask.TcsTaskID)
			tcsCancelOK = false
		}
		if !svc.fireTcsEvent(&tcsTask, taskfsm.EvCancelled, nil) {
			log.Logger.Errorf("Abort docking task: mark tcs task %s failed failed", tcsTask.TcsTaskID)
		}
	}

	rollerTask, _ := svc.rollerTaskRepo.GetRollerTaskByMainTaskID(mainTask.MainTaskID)
	if rollerTask.RollerTaskID != "" && rollerTask.RollerTaskStatus != global.Failed {
		roller, err := svc.rollerRepo.GetRollerByRollerID(mainTask.RollerID)
		if err == nil && roller.UsableStatus == 1 && roller.MidWareNetStatus == 1 && roller.PlcNetStatus == 1 {
			if err := svc.roller.CancelRollerTask(mainTask.RollerID); err != nil {
				log.Logger.Errorf("Abort docking task: cancel roller task %s failed: %v", rollerTask.RollerTaskID, err)
				rollerCancelOK = false
			}
		} else {
			log.Logger.Errorf("Abort docking task: roller %s is offline, cancel roller task %s not confirmed", mainTask.RollerID, rollerTask.RollerTaskID)
			rollerCancelOK = false
		}
		if !svc.fireRollerEvent(&rollerTask, taskfsm.EvCancelled, nil) {
			log.Logger.Errorf("Abort docking task: mark roller task %s failed failed", rollerTask.RollerTaskID)
		}
	}

	agvTask, _ := svc.agvTaskRepo.GetAgvTaskByMainTaskID(mainTask.MainTaskID)
	if agvTask.AgvTaskID != "" && agvTask.TaskStatus != global.Failed {
		if err := svc.rcs.CancelRcsTask(agvTask.AgvTaskID); err != nil {
			log.Logger.Errorf("Abort docking task: cancel agv task %s failed: %v", agvTask.AgvTaskID, err)
			agvCancelOK = false
		}
		if err := svc.repair.AreaWithAgvUpdata(agvTask, taskfsm.EvCancelled, nil); err != nil {
			log.Logger.Errorf("Abort docking task: mark agv task %s failed failed: %v", agvTask.AgvTaskID, err)
		}
	}
	return tcsCancelOK, rollerCancelOK, agvCancelOK
}

func (svc *Service) lockFailedDockingDevices(mainTask taskmodel.MainTask, rollerFailed, tcsFailed bool) {
	if rollerFailed {
		roller, err := svc.rollerRepo.GetRollerByRollerID(mainTask.RollerID)
		if err != nil {
			log.Logger.Errorf("Abort docking task: get roller %s failed: %v", mainTask.RollerID, err)
		} else {
			roller.EnableStatus = global.OFF
			if err := svc.rollerRepo.UpdateRollerTODB(roller); err != nil {
				log.Logger.Errorf("Abort docking task: lock roller %s failed: %v", mainTask.RollerID, err)
			}
		}
	}
	if !tcsFailed {
		return
	}

	switch mainTask.Caller {
	case global.Buffer:
		buffer, err := svc.bufferRepo.GetBufferByBufferID(mainTask.DeviceID)
		if err != nil {
			log.Logger.Errorf("Abort docking task: get buffer %s failed: %v", mainTask.DeviceID, err)
			return
		}
		buffer.EnableStatus = global.OFF
		if err := svc.bufferRepo.UpdateBufferStatus(buffer); err != nil {
			log.Logger.Errorf("Abort docking task: lock buffer %s failed: %v", mainTask.DeviceID, err)
		}
	case global.Lifter:
		lifter, err := svc.lifterRepo.GetLifterByLifterID(mainTask.DeviceID)
		if err != nil {
			log.Logger.Errorf("Abort docking task: get lifter %s failed: %v", mainTask.DeviceID, err)
			return
		}
		lifter.EnableStatus = global.OFF
		if err := svc.lifterRepo.UpdateLifterStatusByLifterID(lifter); err != nil {
			log.Logger.Errorf("Abort docking task: lock lifter %s failed: %v", mainTask.DeviceID, err)
		}
	}
}

func (svc *Service) isTcsTaskDeviceOnline(tcsTask taskmodel.TcsTask) bool {
	switch tcsTask.DeviceType {
	case global.Buffer:
		buffer, err := svc.bufferRepo.GetBufferByBufferID(tcsTask.DeviceID)
		if err != nil {
			return false
		}
		return buffer.UsableStatus == 1 && buffer.MidWareNetStatus == 1 && buffer.PlcNetStatus == 1
	case global.Lifter:
		lifter, err := svc.lifterRepo.GetLifterByLifterID(tcsTask.DeviceID)
		if err != nil {
			return false
		}
		return lifter.UsableStatus == 1 && lifter.MidWareNetStatus == 1 && lifter.PlcNetStatus == 1
	default:
		return false
	}
}
