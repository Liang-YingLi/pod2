package rcs

import (
	"encoding/json"
	"errors"
	"fmt"
	"pod2/db/dao/taskdao"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/log"
	"pod2/service/repair"
	"pod2/utils"
	"time"
)

type QueryTaskStatusResponse struct {
	Code    string       `json:"code" bson:"code"`
	Data    []TaskStatus `json:"data" bson:"data"`
	Message string       `json:"message" bson:"message"`
	ReqCode string       `json:"reqCode" bson:"reqCode"`
}
type TaskStatus struct {
	TaskCode   string `json:"taskCode" bson:"taskCode"`
	TaskTyp    string `json:"taskTyp" bson:"taskTyp"`
	TaskStatus string `json:"taskStatus" bson:"taskStatus"`
	AgvCode    string `json:"agvCode" bson:"agvCode"`
}

// SyncAgvTaskStatus TODO 同步AgvTask状态(???)
func SyncAgvTaskStatus() {
	queryTime := time.Now().Add(-time.Second * 10 * 60)
	agvTasks, err := taskdao.NewAgvtaskdao().GetAgvTasksByUpdateTime(queryTime)
	if err != nil {
		log.Logger.Errorf(err.Error())
	}
	for _, agvTask := range agvTasks {
		status, err := getAgvTaskStatusFromRCS(agvTask.AgvTaskID)
		if err != nil {
			log.Logger.Errorf("Failed to sync taskmodel %s status - cause : %s", agvTask.AgvTaskID, err.Error())
			continue
		}
		if status == "5" {
			err = updateAgvTaskStatus(agvTask, "")
		} else if status == "9" {
			err = updateAgvTaskStatus(agvTask, global.DeviceTaskStatus4Finished)
			log.Logger.Errorf(err.Error())
		}
		if err != nil {
			log.Logger.Errorf(err.Error())
			// log.Logger.Errorf("Failed to sync taskmodel %s status - cause : %s", agvTask.TaskCode, err.Error())
			// log.Logger.Errorf("stack trace: %+v", err)
		}

	}
}

func getAgvTaskStatusFromRCS(taskCode string) (string, error) {
	// rcms/services/rest/hikRpcService/queryTaskStatus  POST
	url := fmt.Sprintf(
		"http://%s:%s/rcms/services/rest/hikRpcService/queryTaskStatus", utils.RcsIP, utils.RcsPort,
	)

	payload := map[string]interface{}{
		"reqCode":   utils.GenReqCode(),
		"taskCodes": []string{taskCode},
	}

	body, err := utils.SendPost(7, url, payload)
	if err != nil {
		return "", err
	}

	var queryTaskStatusResponse QueryTaskStatusResponse
	err = json.Unmarshal([]byte(body), &queryTaskStatusResponse)
	if err != nil {
		return "", err
	}
	if queryTaskStatusResponse.Code != "0" {
		return "", errors.New(queryTaskStatusResponse.Message)
	}
	arcsTaskData := queryTaskStatusResponse.Data
	if len(arcsTaskData) == 0 {
		return "", fmt.Errorf("can't find the corresponding rcs taskmodel for %s", taskCode)
	}
	return arcsTaskData[0].TaskStatus, nil
}

func updateAgvTaskStatus(agvTask taskmodel.AgvTask, status string) error {
	//agvtaskdao := taskdao.NewAgvtaskdao()
	agvTask.TaskStatus = status
	//err := agvtaskdao.UpdateAgvTaskTODB(agvTask)
	//
	//if err != nil {
	//	log.Logger.Errorf(err.Error())
	//}
	//return err
	err := repair.AreaWithAgvUpdata(agvTask)
	if err != nil {
		log.Logger.Errorf(err.Error())
	}
	return err
}
