package taskhandler

import (
	"context"
	"fmt"

	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/model/taskmodel"
	"pod2/internal/model/vo"
	"pod2/log"
)

func (svc *Service) CheckAndGenMidWareTask() {
	mainTaskList, _ := svc.mainTaskRepo.GetMainTaskByStatus(global.AgvDispatched)
	if len(mainTaskList) <= 0 {
		return
	}

	for _, mainTask := range mainTaskList {
		portObj, _ := svc.portRepo.GetPortByPortID(mainTask.PortID)
		repairArea, _ := svc.repairAreaRepo.GetRepairAreaWithMinTaskNum()

		//根据任务不同生成不同参数
		var AgvTaskParam vo.AgvModelBody
		var RollerTaskParam vo.RollerModelBody
		var TcsTaskParam vo.TcsModelBody
		fromPosition := taskmodel.PositionCodePath{
			PositionCode: portObj.PortLocation,
			Type:         "00", //00 表示：位置编号【参考RCS接口文档】
		}
		manualRepairPosition := taskmodel.PositionCodePath{
			//PositionCode: portObj.RepairLocation,
			PositionCode: repairArea.RepairLocation,
			Type:         "00", //00 表示：位置编号
		}

		// 初始化RollerTask、TcsTask的finishFloors
		var finishFloors taskmodel.FinishFloors
		for _, mainTaskEF := range mainTask.ExecuteFloors {
			finishFloors = append(finishFloors, taskmodel.FinishFloor{
				Floor:        mainTaskEF.Floor,
				FinishStatus: "none",
			})
		}

		switch mainTask.TaskType {
		case global.Feeding: // 上料
			AgvTaskParam = vo.AgvModelBody{ // 注意： FromPosition和ToPosition 都是 fromPosition
				MainTaskID:           mainTask.MainTaskID,
				FromPosition:         fromPosition,
				ManualRepairPosition: manualRepairPosition,
				ToPosition:           fromPosition, // 注意这，不一样
				AgvCode:              mainTask.AgvID,
				TaskType:             mainTask.TaskType,
				Priority:             mainTask.Priority,
				ExecuteFloors:        mainTask.ExecuteFloors,
			}
			RollerTaskParam = vo.RollerModelBody{
				MainTaskID:    mainTask.MainTaskID,
				RollerID:      mainTask.RollerID,
				Floor:         mainTask.PortFloor,
				TaskType:      mainTask.TaskType,
				ExecuteFloors: mainTask.ExecuteFloors,
				FinishFloors:  finishFloors,
			}
			TcsTaskParam = vo.TcsModelBody{
				MainTaskID:    mainTask.MainTaskID,
				DeviceID:      mainTask.DeviceID,
				DeviceType:    mainTask.Caller,
				PortID:        mainTask.PortID,
				Floor:         mainTask.PortFloor,
				TaskType:      mainTask.TaskType,
				ExecuteFloors: mainTask.ExecuteFloors,
				FinishFloors:  finishFloors,
			}
		case global.UnFeeding: //  下料
			AgvTaskParam = vo.AgvModelBody{ // 注意： FromPosition和ToPosition 都是 fromPosition
				MainTaskID:           mainTask.MainTaskID,
				FromPosition:         fromPosition,
				ManualRepairPosition: manualRepairPosition,
				ToPosition:           fromPosition, // 注意这，不一样
				AgvCode:              mainTask.AgvID,
				TaskType:             mainTask.TaskType,
				Priority:             mainTask.Priority,
				ExecuteFloors:        mainTask.ExecuteFloors,
			}
			RollerTaskParam = vo.RollerModelBody{
				MainTaskID:    mainTask.MainTaskID,
				RollerID:      mainTask.RollerID,
				Floor:         mainTask.PortFloor,
				TaskType:      mainTask.TaskType,
				ExecuteFloors: mainTask.ExecuteFloors,
				FinishFloors:  finishFloors,
			}
			TcsTaskParam = vo.TcsModelBody{
				MainTaskID:    mainTask.MainTaskID,
				DeviceID:      mainTask.DeviceID,
				DeviceType:    mainTask.Caller,
				PortID:        mainTask.PortID,
				TaskType:      mainTask.TaskType,
				Floor:         mainTask.PortFloor,
				ExecuteFloors: mainTask.ExecuteFloors,
				FinishFloors:  finishFloors,
			}
		case global.TestNgTaskDown: //  buffer下ng料
			AgvTaskParam = vo.AgvModelBody{
				MainTaskID:           mainTask.MainTaskID,
				FromPosition:         fromPosition,
				ManualRepairPosition: manualRepairPosition,
				ToPosition:           manualRepairPosition,
				AgvCode:              mainTask.AgvID,
				TaskType:             mainTask.TaskType,
				Priority:             mainTask.Priority,
				ExecuteFloors:        mainTask.ExecuteFloors,
			}
			RollerTaskParam = vo.RollerModelBody{
				MainTaskID:    mainTask.MainTaskID,
				RollerID:      mainTask.RollerID,
				Floor:         mainTask.PortFloor,
				TaskType:      mainTask.TaskType,
				ExecuteFloors: mainTask.ExecuteFloors,
				FinishFloors:  finishFloors,
			}
			TcsTaskParam = vo.TcsModelBody{
				MainTaskID:    mainTask.MainTaskID,
				DeviceID:      mainTask.DeviceID,
				DeviceType:    mainTask.Caller,
				PortID:        mainTask.PortID,
				Floor:         mainTask.PortFloor,
				TaskType:      mainTask.TaskType,
				ExecuteFloors: mainTask.ExecuteFloors,
				FinishFloors:  finishFloors,
			}
		}

		// 生成midware任务
		genTaskStatus, genTaskErrInfo := svc.Execute(AgvTaskParam, RollerTaskParam, TcsTaskParam)

		mainTask.RepeatCount = mainTask.RepeatCount + 1
		if !genTaskStatus {
			if mainTask.RepeatCount > global.RepeatCount { // 重发3次后,更新主任务状态为子任务创建失败
				// 取消子任务
				if flag := svc.CancelSubtasks(mainTask); !flag {
					log.Logger.Errorf("CancelSubtasks err: Cancel subtask failed!")
				}

				res, fireErr := svc.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvSubtaskCreateFailed, nil)
				if fireErr != nil {
					log.Logger.Errorf("After resending six times, update the status of the main task to Subtask Creation Failed :%s\n", fireErr.Error())
				} else if !res.Applied {
					log.Logger.Warnf("subtask creation failure transition ignored: %+v", res)
				}

				mainTask.CancelReason = fmt.Sprintf("Abnormal status, automatically cancel the main task: mainTask.Status = %v。%v", global.FailCreateSubTasks, genTaskErrInfo.ErrInfo)
				if err := svc.mainTaskRepo.UpdateMainTaskTODB(mainTask); err != nil {
					log.Logger.Errorf("After resending six times, update the status of the main task to Subtask Creation Failed: %s\n", err.Error())
				}
				res, fireErr = svc.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvSubtaskCreateFailedResolved, nil)
				if fireErr != nil {
					log.Logger.Errorf("After resending six times, update the status of the main task to Failed: %s\n", fireErr.Error())
				} else if !res.Applied {
					log.Logger.Warnf("subtask creation failure resolve ignored: %+v", res)
				}

				if genTaskErrInfo.ObjectType == global.Roller {
					roller, _ := svc.rollerRepo.GetRollerByRollerID(genTaskErrInfo.ObjectID)
					roller.EnableStatus = global.OFF
					_ = svc.rollerRepo.UpdateRollerTODB(roller)
				} else if genTaskErrInfo.ObjectType == global.Agv {
					if mainTask.Caller == global.Buffer {
						buffer, _ := svc.bufferRepo.GetBufferByBufferID(mainTask.DeviceID)
						buffer.EnableStatus = global.OFF
						_ = svc.bufferRepo.UpdateBufferStatus(buffer)
					}

					if mainTask.Caller == global.Lifter {
						lifter, _ := svc.lifterRepo.GetLifterByLifterID(mainTask.DeviceID)
						lifter.EnableStatus = global.OFF
						_ = svc.lifterRepo.UpdateLifterStatusByLifterID(lifter)
					}
				} else if genTaskErrInfo.ObjectType == global.Buffer {
					buffer, _ := svc.bufferRepo.GetBufferByBufferID(genTaskErrInfo.ObjectID)
					buffer.EnableStatus = global.OFF
					_ = svc.bufferRepo.UpdateBufferStatus(buffer)
				} else if genTaskErrInfo.ObjectType == global.Lifter {
					lifter, _ := svc.lifterRepo.GetLifterByLifterID(genTaskErrInfo.ObjectID)
					lifter.EnableStatus = global.OFF
					_ = svc.lifterRepo.UpdateLifterStatusByLifterID(lifter)
				}

				//释放锁agv和Port的锁
				if ok := svc.ReleaseLock(mainTask); !ok {
					log.Logger.Errorf("ReleaseLock err")
				}
			}

			if err := svc.mainTaskRepo.UpdateMainTaskTODB(mainTask); err != nil {
				log.Logger.Errorf("The subtask creation failed, and the operation to update the resend count in the database also failed:%s\n", err.Error())
			}
		}
	}
}
