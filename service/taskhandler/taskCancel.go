package taskhandler

import (
	"fmt"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/basemodel"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/log"
	"pod2/service/rcs"
	"pod2/service/repair"
	"pod2/service/roller"
	"pod2/service/tcs"
	"strconv"
	"time"
)

func ConvertToDuration(rawAndDispatched string) (time.Duration, error) {
	rawAndDispatchedInt, err := strconv.Atoi(rawAndDispatched)
	if err != nil {
		return 0, fmt.Errorf("failed to convert rawAndDispatched to int: %v", err)
	}
	return time.Duration(rawAndDispatchedInt) * time.Minute, nil

}

func AutoTaskCancel() {
	mainTaskList, _ := taskdao.NewMaintaskdao().GetByStatus()

	for _, mainTask := range mainTaskList {
		if mainTask.Status == global.Failed || mainTask.Status == global.MainTaskFinished {
			continue
		}

		// DockingTimeOut由设备摁键触发，不在这转为Failed
		// 去维修区、暂驻在维修区，不做超时限制
		if mainTask.Status == global.DockingTimeOut ||
			mainTask.Status == global.AgvMovingToRepair || mainTask.Status == global.AgvArrivedInRepair {
			continue
		}

		// 获取 timeLimitForRawAndDispatched
		rawAndDispatched, err := basedao.NewTimeLimitDao().GetTimeLimitForRawAndDispatched()
		if err != nil {
			log.Logger.Errorf("Error getting timeLimitForRawAndDispatched: %v", err)
			return
		}

		RawAndAgvDispatchedTimeOut, dErr := ConvertToDuration(rawAndDispatched)
		if dErr != nil {
			log.Logger.Errorf("Error: %v", dErr)
			return
		}

		if mainTask.Status == global.Raw || mainTask.Status == global.AgvDispatched {
			if time.Since(mainTask.CreateTime) <= RawAndAgvDispatchedTimeOut { // 超时30分钟，才执行下面逻辑
				continue
			}
			log.Logger.Infof("Task:%v timed out! Cancel subtask, Main task, Unlock agv and port", mainTask)

			// 取消子任务
			if flag := CancelSubtasks(mainTask); !flag {
				log.Logger.Errorf("CancelSubtasks err: Cancel subtask failed!")
				continue
			}

			//更新主任务状态
			mainTask.CancelReason = fmt.Sprintf("Timeout, Automatically cancel the main task: mainTask.Status = %v", mainTask.Status)
			mainTask.Status = global.Failed
			if err = taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask); err != nil {
				log.Logger.Errorf(err.Error())
				continue
			}

			//释放锁agv和Port的锁
			if ok := ReleaseLock(mainTask); !ok {
				log.Logger.Errorf("ReleaseLock err")
				continue
			}
		}

		agvMoving, err := basedao.NewTimeLimitDao().GetTimeLimitForAgvMoving()
		if err != nil {
			log.Logger.Errorf("Error getting timeLimitForRawAndDispatched: %v", err)
			return
		}
		AgvMovingTimeOut, aErr := ConvertToDuration(agvMoving)
		if aErr != nil {
			log.Logger.Errorf("Error: %v", aErr)
			return
		}

		if mainTask.Status == global.AgvMoving {
			if time.Since(mainTask.RcsStartTime) <= AgvMovingTimeOut { // 超过数据库设定时间，才执行下面逻辑
				continue
			}

			log.Logger.Infof("Task:%v timed out! Cancel subtask, main task, unlock port only", mainTask)

			agvTask, _ := taskdao.NewAgvtaskdao().GetAgvTaskByMainTaskID(mainTask.MainTaskID)
			if agvTask.TaskStatus != global.Failed { // 取消RCS任务
				if err = rcs.CancelRcsTask(mainTask.AgvTaskID); err != nil {
					// 不加return false的限制了，取消不成功就是没有这单任务，失败了也不要紧。加了限制反而现场出问题了
					log.Logger.Errorf("Automatic cancellation, AGV task cancellation failed =>| " + err.Error())
				}
			}
			if agvTask.TaskStatus != global.Failed { // 取消子任务
				if flag := CancelSubtasks(mainTask); !flag {
					log.Logger.Errorf("CancelSubtasks err: CancelSubtasks err!")
					continue
				}
			}

			// 给roller发送报警
			if err = roller.SendRollerWarningAlarm(mainTask.RollerID, "0000000000000010", "0000000000000000"); err != nil {
				log.Logger.Errorf("An alarm for AGV movement timeout has been sent err: %v \n ", err)
				continue
			}

			//更新主任务状态
			if mainTask.Status == global.MaintaskRCSCancel { // 和RCS任务取消那边有并发问题，这里和RCS任务取消那边都做一下限制
				mainTask.CancelReason = fmt.Sprintf("Timeout, automatically cancel the main task: mainTask.Status = %v", mainTask.Status)
				mainTask.Status = global.Failed
				if err = taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask); err != nil {
					log.Logger.Errorf(err.Error())
					continue
				}
			}
			mainTask.CancelReason = fmt.Sprintf("Timeout, automatically cancel the main task: mainTask.Status = %v", mainTask.Status)
			mainTask.Status = global.Failed
			if err = taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask); err != nil {
				log.Logger.Errorf(err.Error())
				continue
			}

			// 仅解锁port，agv的解锁，需人工现场到roller点击"异常排除"摁键
			port, _ := basedao.NewPortDao().GetPortByPortID(mainTask.PortID)
			port.LOCK = global.UNLOCK
			_ = basedao.NewPortDao().UpdatePortTODB(port)
		}

		docking, err := basedao.NewTimeLimitDao().GetTimeLimitForDocking()
		if err != nil {
			log.Logger.Errorf("Error getting timeLimitForRawAndDispatched: %v", err)
			return
		}
		DockingTimeOut, kErr := ConvertToDuration(docking)
		if kErr != nil {
			log.Logger.Errorf("Error: %v", kErr)
			return
		}

		if mainTask.Status == global.AgvArrived || mainTask.Status == global.Docking {
			agvTask, _ := taskdao.NewAgvtaskdao().GetAgvTaskByTaskCode(mainTask.AgvTaskID)
			// 对接过程中(从agv到达开始算)，2分钟没完成，就报警，由人工去排查执行取消重置操作
			var arrivalTime time.Time
			if agvTask.ArrivalTime != nil {
				arrivalTime = *agvTask.ArrivalTime
			}

			if time.Since(arrivalTime) <= DockingTimeOut {
				continue
			}

			// 任务超时，发出警报
			if err = roller.SendRollerWarningAlarm(mainTask.RollerID, "0000000000000001", "0000000000000000"); err != nil {
				log.Logger.Errorf("Docking card, alarm information delivery failed. =>| " + err.Error())
				continue
			}

			// 任务超时，发出警报
			if err = tcs.SendTcsWarningAlarm(mainTask.Caller, mainTask.DeviceID, "0000000000000001", "0000000000000000"); err != nil {
				log.Logger.Errorf("Docking card, alarm information delivery failed. =>| " + err.Error())
				continue
			}

			mainTask.Status = global.DockingTimeOut
			if err = taskdao.NewMaintaskdao().UpdateMainTaskStatus(mainTask); err != nil {
				log.Logger.Errorf("MainTask.UpdateMainTaskStatus err: %v \n", err)
			}

			// 有单任务很奇怪，主任务是对接超时，但料口解锁了，agv没解锁。可能是并发问题，这里限制一下
			if agvTask.TaskStatus == global.DockingCompleted || agvTask.TaskStatus == global.AgvContinue || agvTask.TaskStatus == global.MainTaskFinished {
				var agv basemodel.Agv
				agv, err = basedao.NewAgvDao().GetAgvByAgvID(agvTask.AgvCode)
				if err != nil {
					log.Logger.Errorf("AgvDao.GetAgvByAgvID err: %v", err)
				}
				agv.Lock = global.UNLOCK
				if err = basedao.NewAgvDao().UpdateAgvStatus(agv); err != nil {
					log.Logger.Errorf("AgvDao.UpdateAgvStatus err: %v", err)
				}

				mainTask.Status = global.MainTaskFinished
				if err = taskdao.NewMaintaskdao().UpdateMainTaskStatus(mainTask); err != nil {
					log.Logger.Errorf("MainTask.UpdateMainTaskStatus err: %v \n", err)
				}
			}

			log.Logger.Infof("port:%s and roller:%s task docking timed out, please check the task sheet: %s\n", mainTask.PortID, mainTask.RollerID, mainTask.MainTaskID)
		}

		// 异常状态的处理
		for _, value := range global.MainTaskAbnormalTaskStatus {
			if mainTask.Status == value {
				log.Logger.Infof("Main task status abnormal task:%v! Cancel subtask, main task, Unlock agv and port", mainTask)

				// 取消子任务
				if flag := CancelSubtasks(mainTask); !flag {
					log.Logger.Errorf("CancelSubtasks err: Cancel subtask failed!")
					continue
				}

				//更新主任务状态，取消任务！
				mainTask.CancelReason = fmt.Sprintf("Abnormal status, automatically cancel the main task: mainTask.Status = %v。%v", mainTask.Status, global.GetStatusMsg(mainTask.Status))
				mainTask.Status = global.Failed
				if err = taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask); err != nil {
					log.Logger.Errorf("UpdateMainTaskTODB err: %v", err)
					continue
				}

				//释放锁agv和Port的锁
				if ok := ReleaseLock(mainTask); !ok {
					log.Logger.Errorf("ReleaseLock err")
					continue
				}
			}
		}

		/*
			RCS手动取消的异常，得单独处理
			1. 如果是AgvMoving状态，mcs发送midware取消任务，全解锁设备
			2. 如果是其他状态，代表agv在料口点了，则要查询设备状态表，任务编号清空就代表重启过了，再解锁设备
			3. 把主任务状态改为fail
		*/
		if mainTask.Status == global.MaintaskRCSCancel {
			tcsTask, _ := taskdao.NewTcstaskdao().GetTcsTaskByMainTaskID(mainTask.MainTaskID)
			rollerTask, _ := taskdao.NewRollertaskdao().GetRollerTaskByMainTaskID(mainTask.MainTaskID)
			agvTask, _ := taskdao.NewAgvtaskdao().GetAgvTaskByMainTaskID(mainTask.MainTaskID)

			// 1.如果是AgvMoving状态，则直接全解锁，锁住没意义。其他状态就代表，是在料口点了，则不能解锁agv
			if agvTask.TaskStatus == global.AgvMoving {
				// 取消子任务
				if flag := CancelSubtasks(mainTask); !flag {
					log.Logger.Errorf("CancelSubtasks err: Failed to cancel the subtask!")
					continue
				}

				// 把子任务表标记失败
				if tcsTask.PortTaskStatus != global.Failed {
					tcsTask.PortTaskStatus = global.Failed
					_ = taskdao.NewTcstaskdao().UpdateTcsTaskTODB(tcsTask)
				}
				if rollerTask.RollerTaskStatus != global.Failed {
					rollerTask.RollerTaskStatus = global.Failed
					_ = taskdao.NewRollertaskdao().UpdateRollerTaskTODB(rollerTask)
				}
				if agvTask.TaskStatus != global.Failed {
					agvTask.TaskStatus = global.Failed
					err = repair.AreaWithAgvUpdata(agvTask)
					if err != nil {
						log.Logger.Errorf(err.Error())
					}
				}

				// 直接解锁设备
				port, _ := basedao.NewPortDao().GetPortByPortID(mainTask.PortID)
				port.LOCK = -1
				_ = basedao.NewPortDao().UpdatePortTODB(port)

				agv, _ := basedao.NewAgvDao().GetAgvByAgvID(mainTask.AgvID)
				agv.Lock = -1
				_ = basedao.NewAgvDao().UpdateAgvStatus(agv)
			} else if agvTask.TaskStatus == global.AgvMovingToRepair || agvTask.TaskStatus == global.AgvArrivedInRepair { // ng
				if agvTask.TaskStatus != global.Failed {
					agvTask.TaskStatus = global.Failed

					err = repair.AreaWithAgvUpdata(agvTask)
					if err != nil {
						log.Logger.Errorf(err.Error())
					}
				}

				agv, _ := basedao.NewAgvDao().GetAgvByAgvID(mainTask.AgvID)
				agv.Lock = -1
				_ = basedao.NewAgvDao().UpdateAgvStatus(agv)
			} else if agvTask.TaskStatus == global.AgvContinue { // 这种情况应该是并发问题，小概率发生事件。发给mcs任务继续了，RCS完成任务，在回传到达的请求前。RCS任务取消那边的函数检查到没任务，就先标记为RCS任务取消了
				// 更新主任务状态
				mainTask.Status = global.MainTaskFinished
				if err = taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask); err != nil {
					log.Logger.Errorf("Maintaskdao.UpdateMainTaskTODB err: %v", err)
				}

				// 更新AgvTask中状态
				agvTask.TaskStatus = global.DeviceTaskStatus4Finished
				err = repair.AreaWithAgvUpdata(agvTask)
				if err != nil {
					log.Logger.Errorf(err.Error())
				}

				// 解锁agv，跟agvCallback那边逻辑一样
				agv, _ := basedao.NewAgvDao().GetAgvByAgvID(mainTask.AgvID)
				agv.Lock = -1
				_ = basedao.NewAgvDao().UpdateAgvStatus(agv)
			} else if agvTask.TaskStatus == global.Failed { // agv移动超时，和RCS任务取消有并发问题，这和agv移动超时两边都加限制
				mainTask.Status = global.Failed
				if err = taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask); err != nil {
					log.Logger.Errorf("UpdateMainTaskTODB err: %v", err)
					continue
				}
				continue
			} else {
				// 其他情况（如对接时），设备是不支持mcs远程取消任务的。如果取消，则设备会卡住。所以不能发
				// 把子任务表标记失败
				if tcsTask.PortTaskStatus != global.Failed {
					tcsTask.PortTaskStatus = global.Failed
					_ = taskdao.NewTcstaskdao().UpdateTcsTaskTODB(tcsTask)
				}
				if rollerTask.RollerTaskStatus != global.Failed {
					rollerTask.RollerTaskStatus = global.Failed
					_ = taskdao.NewRollertaskdao().UpdateRollerTaskTODB(rollerTask)
				}
				if agvTask.TaskStatus != global.Failed {
					agvTask.TaskStatus = global.Failed
					err = repair.AreaWithAgvUpdata(agvTask)
					if err != nil {
						log.Logger.Errorf(err.Error())
					}
				}

				// 查询设备状态表，任务编号清空就代表重启过了，再解锁设备
				// 需要tcs和roller两边，都清空任务编号(重启、或离线)，才能解锁设备
				var tcsUnlockedStatus bool
				if mainTask.Caller == global.Lifter {
					lifterStatus, _ := basedao.NewLifterStatusDao().GetByLifterID(mainTask.DeviceID)

					if lifterStatus.WriteTaskCode != mainTask.TcsTaskFrom {
						tcsUnlockedStatus = true
					} else {
						continue
					}
				}
				if mainTask.Caller == global.Buffer {
					bufferStatus, _ := basedao.NewBufferStatusDao().GetByDeviceID(mainTask.DeviceID)

					// 虽然是只锁一个料口，但因为这里是判断是否与任务编号相同来卡控，所以不锁整个buffer设备也不会有问题
					if bufferStatus.WriteTaskCode.FD21 != mainTask.TcsTaskFrom && bufferStatus.WriteTaskCode.FG11 != mainTask.TcsTaskFrom && bufferStatus.WriteTaskCode.FD22 != mainTask.TcsTaskFrom && bufferStatus.WriteTaskCode.FG12 != mainTask.TcsTaskFrom {
						tcsUnlockedStatus = true
					} else {
						continue
					}
				}

				// 通过roller，给agv解锁
				var rollerUnlockedStatus bool
				rollerStatus, _ := basedao.NewRollerStatusDao().GetByDeviceID(mainTask.RollerID)
				if rollerStatus.WriteTaskCode.LowerFloor != mainTask.RollerTaskFrom && rollerStatus.WriteTaskCode.UpperFloor != mainTask.RollerTaskFrom {
					rollerUnlockedStatus = true
				} else {
					continue
				}

				if rollerUnlockedStatus && tcsUnlockedStatus {
					port, _ := basedao.NewPortDao().GetPortByPortID(mainTask.PortID)
					port.LOCK = -1
					_ = basedao.NewPortDao().UpdatePortTODB(port)

					agv, _ := basedao.NewAgvDao().GetAgvByAgvID(mainTask.AgvID)
					agv.Lock = -1
					_ = basedao.NewAgvDao().UpdateAgvStatus(agv)
				}
			}

			// 3.把主任务状态改为fail
			mainTask.CancelReason = fmt.Sprintf("Abnormal status, automatically cancel the main task: mainTask.Status = %v。%v", mainTask.Status, "RCS manually canceled the task")
			mainTask.Status = global.Failed
			if err := taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask); err != nil {
				log.Logger.Errorf("UpdateMainTaskTODB err: %v", err)
				continue
			}
		}

	}
}

// 取消tcs、roller、agv任务
func CancelSubtasks(mainTask taskmodel.MainTask) bool {
	// 取消tcs任务
	if mainTask.TcsTaskFrom != "" {
		tcsTask, _ := taskdao.NewTcstaskdao().GetTcsTaskByMainTaskID(mainTask.MainTaskID)

		if tcsTask.PortTaskStatus != global.Failed {
			if tcsTask.DeviceType == global.Lifter {
				lifter, _ := basedao.NewLifterDao().GetLifterByLifterID(tcsTask.DeviceID)

				// 在线就取消，不在线就不用管
				if lifter.UsableStatus == 1 && lifter.MidWareNetStatus == 1 && lifter.PlcNetStatus == 1 {
					// 取消Tcs任务
					if err := tcs.CancelTcsTask(mainTask); err != nil {
						log.Logger.Errorf("Automatic cancellation, Tcs task cancellation failed =>| %v", err)
						return false
					}
				}
			}

			if tcsTask.DeviceType == global.Buffer {
				buffer, _ := basedao.NewBufferDao().GetBufferByBufferID(tcsTask.DeviceID)

				// 在线就取消，不在线就不用管
				if buffer.UsableStatus == 1 && buffer.MidWareNetStatus == 1 && buffer.PlcNetStatus == 1 {
					// 取消Tcs任务
					if err := tcs.CancelTcsTask(mainTask); err != nil {
						log.Logger.Errorf("Automatic cancellation, Tcs task cancellation failed =>| %v", err)
						return false
					}
				}
			}

			// 更新Buffer(TCS)任务状态
			tcsTask.PortTaskStatus = global.Failed // Buffer(TCS)任务状态改为手动任务取消
			tcsTask.UpdateTime = time.Now()
			if err := taskdao.NewTcstaskdao().UpdateTcsTaskTODB(tcsTask); err != nil {
				log.Logger.Errorf(err.Error())
				return false
			}
		}
	}

	// 取消roller任务
	if mainTask.RollerTaskFrom != "" {
		rollerTask, _ := taskdao.NewRollertaskdao().GetRollerTaskByMainTaskID(mainTask.MainTaskID)

		if rollerTask.RollerTaskStatus != global.Failed {
			// 在线就取消，不在线就不取消
			rollerObj, _ := basedao.NewRollerDao().GetRollerByRollerID(rollerTask.RollerID)
			if rollerObj.UsableStatus == 1 && rollerObj.MidWareNetStatus == 1 && rollerObj.PlcNetStatus == 1 {
				// 取消Roller任务
				if err := roller.CancelRollerTask(mainTask.RollerID); err != nil {
					log.Logger.Errorf("Automatic cancellation, Roller task cancellation failed =>| " + err.Error())
					return false
				}
			}

			// 更新Roller任务状态
			rollerTask.RollerTaskStatus = global.Failed // Roller任务状态改为手动任务取消
			rollerTask.UpdateTime = time.Now()
			if err := taskdao.NewRollertaskdao().UpdateRollerTaskTODB(rollerTask); err != nil {
				log.Logger.Errorf(err.Error())
				return false
			}
		}
	}

	// 取消RCS任务
	if mainTask.RcsUUID != "" {
		agvTask, _ := taskdao.NewAgvtaskdao().GetAgvTaskByMainTaskID(mainTask.MainTaskID)

		if agvTask.TaskStatus != global.Failed {
			// 主任务状态，如果是已经RCS取消了的，就不用再取消RCS任务了
			if mainTask.Status != global.MaintaskRCSCancel && mainTask.Status != global.AgvMoving {
				// 取消AGV任务
				if err := rcs.CancelRcsTask(mainTask.AgvTaskID); err != nil {
					// 不加return false的限制了，取消不成功就是没有这单任务，失败了也不要紧。加了限制反而现场出问题了
					log.Logger.Errorf("Automatic cancellation, AGV task cancellation failed =>| " + err.Error())
				}
			}

			// 更新AGV任务状态
			agvTask.TaskStatus = global.Failed // AGV任务状态改为手动任务取消
			agvTask.UpdateTime = time.Now()
			err := repair.AreaWithAgvUpdata(agvTask)
			if err != nil {
				log.Logger.Errorf(err.Error())
				return false
			}
		}
	}

	return true
}

// 释放agv和port的锁
func ReleaseLock(mainTask taskmodel.MainTask) bool {
	// 解锁agv
	if mainTask.Status != global.AgvMoving { // 因为agv移动超时的，不能系统自动解锁agv，需要人工现场点击roller摁键
		agvObj, _ := basedao.NewAgvDao().GetAgvByAgvID(mainTask.AgvID)
		agvObj.Lock = global.UNLOCK
		if err := basedao.NewAgvDao().UpdateAgvStatus(agvObj); err != nil {
			log.Logger.Errorf("ReleaseLock for agv err: %v", err)
			return false
		}
		log.Logger.Infof("AutoTaskCancel for release agv: %v", agvObj)
	}

	// 解锁port
	port, err := basedao.NewPortDao().GetPortByPortID(mainTask.PortID)
	if err != nil {
		log.Logger.Errorf("%v", err)
		return false
	}

	port.LOCK = global.UNLOCK
	if err := basedao.NewPortDao().UpdatePortTODB(port); err != nil {
		log.Logger.Errorf("ReleaseLock for port err: %v", err)
		return false
	}
	log.Logger.Infof("AutoTaskCancel for release port: %v", port)

	return true
}
