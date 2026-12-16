package rcs

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"pod2/utils"
)

type CancelTaskResponse struct {
	ReqCode string `json:"reqCode"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// 任务取消（1、MCS取消任务；2、Roller告诉MCS取消任务） 优先级从高到低依次为：agvCode、taskCode
func (svc *Service) CancelRcsTask(agvTaskID string) error {
	url := fmt.Sprintf("http://%s:%s/rcms/services/rest/hikRpcService/cancelTask", utils.RcsIP, utils.RcsPort)
	payload := map[string]interface{}{
		"reqCode":  fmt.Sprintf("%v%v", utils.GenReqCode(), "344"),
		"reqTime":  time.Now().Format("2006-01-02 15:04:05.000"),
		"taskCode": agvTaskID,
	}

	body, err := utils.SendPost(7, url, payload)
	if err != nil {
		return err
	}

	var cancelTaskResponse CancelTaskResponse
	if err := json.Unmarshal(body, &cancelTaskResponse); err != nil {
		return err
	}

	if cancelTaskResponse.Code != "0" {
		return errors.New(cancelTaskResponse.Message)
	}

	return nil
}
