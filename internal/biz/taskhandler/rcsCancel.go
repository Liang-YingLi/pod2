package taskhandler

import (
	"pod2/internal/biz/taskfsm"
	"pod2/log"
)

// 只给mainTask打上RCSCancel的标记，剩下的，由AutoTaskCancel函数那边处理
func (svc *Service) RcsCancel() {
	mainTaskList, err := svc.mainTaskRepo.GetDoingMainTask()
	if err != nil {
		log.Logger.Errorf("Maintask.GetDoingMainTask err: %v \n", mainTaskList)
		return
	}
	if len(mainTaskList) <= 0 {
		return
	}

	var agvTaskCodeList []string
	for _, mainTask := range mainTaskList {
		agvTaskCodeList = append(agvTaskCodeList, mainTask.AgvTaskID)
	}

	taskStatusList, err := svc.rcs.GetDeviceInfoByTaskCode(agvTaskCodeList)
	if err != nil {
		log.Logger.Errorf("GetDeviceInfoByTaskCode err: %v \n", err)
		return
	}

	for _, taskStatus := range taskStatusList {
		if taskStatus.TaskStatus != "5" {
			continue
		}

		mainTask, _ := svc.mainTaskRepo.GetMainTaskByAgvTaskID(taskStatus.TaskCode)
		_ = svc.fireMainEvent(&mainTask, taskfsm.EvRcsTaskCancelled, nil)
	}
}
