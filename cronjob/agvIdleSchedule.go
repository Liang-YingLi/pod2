package cronjob

import (
	"fmt"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/taskmodel"
	"pod2/db/model/vo"
	"pod2/global"
	"pod2/log"
	"pod2/service/rcs"
	"pod2/utils"
	"time"
)

func AgvIdleSchedule() {
	workerList, _ := taskdao.NewWorkerDao().GetAllWorker()

	for _, workerObj := range workerList {
		worker, _ := taskdao.NewWorkerDao().GetWorkerByWorkerID(workerObj.WorkerID) // 重新获取
		roller, _ := basedao.NewRollerDao().GetRollerByRollerID(worker.VehiclesID)
		agv, _ := basedao.NewAgvDao().GetAgvByAgvID(worker.AgvID)

		var materialCount int8
		var testOkCount int8
		var waitTestCount int8
		for _, FloorStatus := range roller.Floors {
			if FloorStatus.TaskCall != global.TestNone {
				materialCount++
			}

			if FloorStatus.TaskCall == global.TestOk {
				testOkCount++
			}

			if FloorStatus.TaskCall == global.WaitTest {
				waitTestCount++
			}
		}

		// 判断：worker不空闲就不调度
		if worker.Status != global.Waiting {
			continue
		}

		// 去对应的暂驻点
		// 创建agv空闲移动任务表
		// 更新agv表
		var agvBody = vo.AgvModelBody{
			AgvCode:    worker.AgvID,
			MainTaskID: fmt.Sprintf("%v%v", utils.GenReqCode(), "123"),
			TaskType:   global.IdleMove,
			Priority:   1,
			ToPosition: taskmodel.PositionCodePath{
				PositionCode: agv.StayPointA, // 先初始化为StayPointA
				Type:         "00",
			},
		}

		/*
			0层有料
				一半去暂驻区A、一半去暂驻区C
			1层有料 WaitTest 或 TestOk
				WaitTest:	去暂驻区A
				TestOk:		去暂驻区B
			2层有料：都vulcan、都Umbriel、一个vulcan一个Umbriel
				都WaitTest				去暂驻区A
				都TestOk				去暂驻区B
				1层WaitTest、1层TestOk	去暂驻区B
		*/
		var stayPoint int // 1是去A、2是去B、3是去C、
		if materialCount == 0 {
			for _, StayPointA := range global.AgvForStayPointA {
				agvBody.ToPosition = taskmodel.PositionCodePath{ // 默认去区域C
					PositionCode: agv.StayPointC,
					Type:         "00",
				}
				stayPoint = 3

				if agv.AgvID == StayPointA { // 如果是StayPointA的agv，就改为去区域A
					agvBody.ToPosition = taskmodel.PositionCodePath{
						PositionCode: agv.StayPointA,
						Type:         "00",
					}
					stayPoint = 1
					break
				}
			}
		} else {
			agvBody.ToPosition = taskmodel.PositionCodePath{
				PositionCode: agv.StayPointA,
				Type:         "00",
			}
			stayPoint = 1

			if testOkCount != 0 { // 只要有testOk物料，就去StayPointB
				agvBody.ToPosition = taskmodel.PositionCodePath{
					PositionCode: agv.StayPointB,
					Type:         "00",
				}
				stayPoint = 2
			}
		}

		// (1)agv已经在要调度到的暂驻点，那就不调度，跳出循环
		// (2)如果放料上去，拿料下来，会生成两单。按最后一单为主，前面那单取消
		agvIdleScheduleTaskBefore, _ := taskdao.NewAgvIdleScheduleTaskDao().GetByAgvCodeAndTaskStatus(agv.AgvID, global.AgvMoving)

		if stayPoint == 1 {
			if agv.CurrentPosition == agvBody.ToPosition.PositionCode || agvIdleScheduleTaskBefore.ToPosition == agvBody.ToPosition.PositionCode {
				continue
			}
		}
		if stayPoint == 2 {
			if agv.CurrentPosition == agvBody.ToPosition.PositionCode || agvIdleScheduleTaskBefore.ToPosition == agvBody.ToPosition.PositionCode {
				continue
			}
		}
		if stayPoint == 3 {
			if agv.CurrentPosition == agvBody.ToPosition.PositionCode || agvIdleScheduleTaskBefore.ToPosition == agvBody.ToPosition.PositionCode {
				continue
			}
		}

		// 生成其任务前，如果该agv之前有一单空闲任务，就取消【优化：放料上去，又马上拿料下来时，直接按最后一单为准】
		if agvIdleScheduleTaskBefore.AgvTaskID != "" {
			if err := rcs.CancelRcsTask(agvIdleScheduleTaskBefore.AgvTaskID); err != nil {
				// 不加return false的限制了，取消不成功就是没有这单任务，失败了也不要紧。加了限制反而现场出问题了
				log.Logger.Errorf("rcs.CancelRcsTask err: %v", err)
			}
			log.Logger.Infof("The AGV has other idle scheduling tasks. Cancel the previous idle scheduling task.agv: %+v", agv)

			_ = taskdao.NewAgvIdleScheduleTaskDao().DeleteByAgvTaskID(agvIdleScheduleTaskBefore.AgvTaskID)
		}

		isOk, agvTask, _ := rcs.GenAgvTask(agvBody)
		if !isOk {
			log.Logger.Errorf("-------------Failed to generate the AGV task-------------------")
			continue
		}

		var agvIdleScheduleTask = taskmodel.AgvIdleScheduleTask{
			AgvTaskID:  agvTask.AgvTaskCodeForm,
			AgvCode:    agvTask.AgvCode,
			TaskStatus: global.AgvMoving,
			TaskType:   agvTask.TaskType,
			ToPosition: agvTask.ToPosition.PositionCode,
			CreateTime: time.Now(),
			UpdateTime: time.Now(),
		}
		_ = taskdao.NewAgvIdleScheduleTaskDao().Create(agvIdleScheduleTask)

		agv.IsIdleSchedule = 1
		_ = basedao.NewAgvDao().UpdateAgvStatus(agv)
	}

}
