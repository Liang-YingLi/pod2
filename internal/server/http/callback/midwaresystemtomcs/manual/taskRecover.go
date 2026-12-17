package manual

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"pod2/internal/server/http/callback/midwaresystemtomcs/manual/dto"

	"github.com/gin-gonic/gin"

	"pod2/global"
	"pod2/internal/biz/taskfsm"
	"pod2/internal/pkg/httpresp"
	"pod2/log"
)

/*
用roller_id去查，因为可能不是roller出问题，而是设备那也有可能出问题。而设备不做"任务恢复"的摁键，也是让现场人员少操作些东西
roller有问题的话，用rollerTaskCode是可以的。但roller没问题，设备有问题，那roller做完任务，TaskCode就清空了，无法回传给mcs

流程逻辑

	(1) 用rollerID找到DockingTimeOut的mainTask
	(2) 确保roller上的物料类型对应
	(3) 子任务标记为failed，释放锁，主任务才标记为failed
	roller要在离线模式下，点击任务恢复。设备再切在线(相当于设备重置，清空plc值)，roller切在线
*/
func (svc *Handler) TaskRecover(c *gin.Context) {
	var taskRecoverDTO dto.TaskRecoverDTO
	if err := c.ShouldBindJSON(&taskRecoverDTO); err != nil {
		log.Logger.Errorf("Parameter parsing error. err:%s\n", err.Error())
		httpresp.Failure(c, http.StatusBadRequest, "参数解析错误: "+err.Error())
		return
	}

	// (1)用rollerID找到DockingTimeOut的mainTask
	mainTaskList, err := svc.mainTaskRepo.GetByRollerID(taskRecoverDTO.DeviceID)
	if err != nil {
		log.Logger.Errorf("mainTask GetByRollerID err: %v, mainTaskList = %+v", err, mainTaskList)
		httpresp.Failure(c, http.StatusInternalServerError, err.Error())
		return
	}

	rollerDockingTimeOutTaskNum := 0
	for _, mainTask := range mainTaskList {
		if mainTask.Status == global.DockingTimeOut { // 理论上，当前roller，只有一单DockingTimeOut的任务
			rollerDockingTimeOutTaskNum++
			log.Logger.Infof("DockingTimeOut mainTask = %+v, rollerDockingTimeOutTaskNum = %v", mainTask, rollerDockingTimeOutTaskNum)

			// (2)确保roller上的物料类型对应实际
			roller, _ := svc.rollerRepo.GetRollerByRollerID(mainTask.RollerID)
			// 出roller料的情况
			if mainTask.TaskType == global.Feeding {
				if taskRecoverDTO.UpperFloor.ProductStatus == "2" {
					for index := range roller.Floors {
						if roller.Floors[index].Floor == "2" {
							roller.Floors[index].TaskCall = global.TestNone
							roller.Floors[index].MaterialType = global.MaterialNone
						}
					}
				}

				if taskRecoverDTO.LowerFloor.ProductStatus == "2" {
					for index := range roller.Floors {
						if roller.Floors[index].Floor == "1" {
							roller.Floors[index].TaskCall = global.TestNone
							roller.Floors[index].MaterialType = global.MaterialNone
						}
					}
				}
			}
			// 入roller料的情况
			if mainTask.TaskType == global.UnFeeding || mainTask.TaskType == global.TestNgTaskDown {
				if taskRecoverDTO.UpperFloor.ProductStatus == "1" {
					// 将 mainTask.ExecuteFloors 为 = {"2":"TestOk", ...} 的形式
					mainTaskExecuteFloorsMap := make(map[string]struct {
						TaskCall     string
						MaterialType string
					})
					// 遍历 mainTask.ExecuteFloors，构建楼层与任务状态（TaskCall 和 MaterialType）映射
					for _, EFs := range mainTask.ExecuteFloors {
						if EFs.Floor == "2" {
							mainTaskExecuteFloorsMap[EFs.Floor] = struct {
								TaskCall     string
								MaterialType string
							}{
								TaskCall:     EFs.TaskCall,
								MaterialType: EFs.MaterialType, // 加入 MaterialType
							}
						}
					}
					// 匹配 roller.Floors 与 mainTask.ExecuteFloors 的 floor 值，相同则更新 roller.Floors 的 TaskCall 和 MaterialType
					for index, Fs := range roller.Floors {
						if newFloor, exists := mainTaskExecuteFloorsMap[Fs.Floor]; exists {
							roller.Floors[index].TaskCall = newFloor.TaskCall         // 更新 TaskCall
							roller.Floors[index].MaterialType = newFloor.MaterialType // 更新 MaterialType
						}
					}
				}

				if taskRecoverDTO.LowerFloor.ProductStatus == "1" {
					bMap := make(map[string]struct {
						TaskCall     string
						MaterialType string
					})
					// 遍历mainTask.ExecuteFloors，找到楼层"1"并保存TaskCall和MaterialType
					for _, b := range mainTask.ExecuteFloors {
						if b.Floor == "1" {
							bMap[b.Floor] = struct {
								TaskCall     string
								MaterialType string
							}{
								TaskCall:     b.TaskCall,
								MaterialType: b.MaterialType, // 存储MaterialType
							}
						}
					}

					// 遍历roller.Floors并更新TaskCall和MaterialType
					for i, a := range roller.Floors {
						if newTask, exists := bMap[a.Floor]; exists {
							// 更新TaskCall
							roller.Floors[i].TaskCall = newTask.TaskCall
							// 更新MaterialType
							roller.Floors[i].MaterialType = newTask.MaterialType
						}
					}
				}

			}

			_ = svc.rollerRepo.UpdateRollerTODB(roller)

			// (3) 子任务标记为失败，释放锁，主任务标记为失败
			// 更新tcs任务
			if mainTask.TcsTaskFrom != "" {
				tcsTask, _ := svc.tcsTaskRepo.GetTcsTaskByMainTaskID(mainTask.MainTaskID)

				if tcsTask.PortTaskStatus != global.Failed {
					// 更新Buffer(TCS)任务状态
					tcsTask.UpdateTime = time.Now()
					if res, fireErr := svc.taskFSM.FireTcs(context.Background(), tcsTask.TcsTaskID, taskfsm.EvCancelled, nil); fireErr != nil {
						log.Logger.Errorf(fireErr.Error())
						httpresp.Failure(c, http.StatusInternalServerError, fireErr.Error())
						return
					} else if !res.Applied {
						log.Logger.Warnf("tcs task cancellation ignored: %+v", res)
					}
				}
			}

			// 更新roller任务
			if mainTask.RollerTaskFrom != "" {
				rollerTask, _ := svc.rollerTaskRepo.GetRollerTaskByMainTaskID(mainTask.MainTaskID)

				if rollerTask.RollerTaskStatus != global.Failed {
					// 更新Roller任务状态
					rollerTask.UpdateTime = time.Now()
					if res, fireErr := svc.taskFSM.FireRoller(context.Background(), rollerTask.RollerTaskID, taskfsm.EvCancelled, nil); fireErr != nil {
						log.Logger.Errorf(fireErr.Error())
						httpresp.Failure(c, http.StatusInternalServerError, fireErr.Error())
						return
					} else if !res.Applied {
						log.Logger.Warnf("roller task cancellation ignored: %+v", res)
					}
				}
			}

			// 更新、取消RCS任务
			if mainTask.RcsUUID != "" {
				agvTask, _ := svc.agvTaskRepo.GetAgvTaskByMainTaskID(mainTask.MainTaskID)

				if agvTask.TaskStatus != global.Failed {
					// 取消AGV任务
					err := svc.rcs.CancelRcsTask(mainTask.AgvTaskID)
					if err != nil {
						// 不加return false的限制了，取消不成功就是没有这单任务，失败了也不要紧。加了限制反而现场出问题了
						log.Logger.Errorf("Automatically cancel. Failed to cancel the AGV task.=>| " + err.Error())
					}

					// 更新AGV任务状态
					agvTask.UpdateTime = time.Now()
					err = svc.repair.AreaWithAgvUpdata(agvTask, taskfsm.EvCancelled, nil)
					if err != nil {
						log.Logger.Errorf(err.Error())
						httpresp.Failure(c, http.StatusInternalServerError, err.Error())
						return
					}
				}
			}

			//释放锁agv和Port的锁
			if ok := svc.taskHandler.ReleaseLock(mainTask); !ok {
				log.Logger.Errorf("releaseLock err")
				httpresp.Failure(c, http.StatusInternalServerError, "释放锁失败")
				return
			}

			mainTask.CancelReason = fmt.Sprintf("roller人工点击任务恢复，上层任务状态为%v，下层任务状态为%v", taskRecoverDTO.UpperFloor.TaskStatus, taskRecoverDTO.LowerFloor.TaskStatus)
			if res, fireErr := svc.taskFSM.FireMain(context.Background(), mainTask.MainTaskID, taskfsm.EvManualRecover, map[string]interface{}{"cancel_reason": mainTask.CancelReason}); fireErr != nil {
				log.Logger.Errorf("task recover main task transition failed: %v", fireErr)
			} else if !res.Applied {
				log.Logger.Warnf("manual recover transition ignored: %+v", res)
			}
		}
	}
	if rollerDockingTimeOutTaskNum == 0 {
		log.Logger.Infof("now, there is no timeout task. rollerID = %v", taskRecoverDTO.DeviceID)
	}

	httpresp.Success(c, nil)
}
