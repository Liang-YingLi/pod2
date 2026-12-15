package taskhandler

import (
	"pod2/db/dao/taskdao"
	"pod2/global"
	"pod2/log"
	"pod2/service/rcs"
)

// 只给mainTask打上RCSCancel的标记，剩下的，由AutoTaskCancel函数那边处理
func RcsCancel() {
	mainTaskList, err := taskdao.NewMaintaskdao().GetDoingMainTask()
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

	taskStatusList, err := rcs.GetDeviceInfoByTaskCode(agvTaskCodeList)
	if err != nil {
		log.Logger.Errorf("GetDeviceInfoByTaskCode err: %v \n", err)
		return
	}

	for _, taskStatus := range taskStatusList {
		if taskStatus.TaskStatus != "5" {
			continue
		}

		mainTask, _ := taskdao.NewMaintaskdao().GetMainTaskByAgvTaskID(taskStatus.TaskCode)
		mainTask.Status = global.MaintaskRCSCancel
		_ = taskdao.NewMaintaskdao().UpdateMainTaskStatus(mainTask)
	}
}
