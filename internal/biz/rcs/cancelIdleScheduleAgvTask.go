package rcs

import (
	"pod2/global"
	"pod2/internal/model/vo"
	"pod2/log"
)

func (svc *Service) CancelIdleScheduleAgvTask(agvBody vo.AgvModelBody) {
	agv, _ := svc.agvRepo.GetAgvByAgvID(agvBody.AgvCode)
	if agv.IsIdleSchedule != 1 {
		return
	}

	// 从空闲移动agv任务表中，查询该agv移动中的任务。拿到单号
	agvIdleScheduleTask, _ := svc.agvIdleScheduleTaskRepo.GetByAgvCodeAndTaskStatus(agv.AgvID, global.AgvMoving)
	log.Logger.Infof("agv IsIdleSchedule, the agvIdleScheduleTask = %+v", agvIdleScheduleTask)

	// 取消任务
	if err := svc.CancelRcsTask(agvIdleScheduleTask.AgvTaskID); err != nil {
		// 不加return false的限制了，取消不成功就是没有这单任务，失败了也不要紧。加了限制反而现场出问题了
		log.Logger.Errorf("CancelRcsTask err: %v", err)
	}

	// 完成的记录，直接删掉了，反正这张表，成功的也不需要存储。打完成的标记，还得考虑删除
	_ = svc.agvIdleScheduleTaskRepo.DeleteByAgvTaskID(agvIdleScheduleTask.AgvTaskID)

	agv.IsIdleSchedule = -1
	_ = svc.agvRepo.UpdateAgvStatus(agv)

	log.Logger.Infof("CancelIdleScheduleAgvTask succeed")
}
