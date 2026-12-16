package rcs

import (
	"encoding/json"
	"errors"
	"fmt"

	"pod2/utils"
)

// GetDeviceInfoByTaskCode 通过taskCode获取设备相关信息
func (svc *Service) GetDeviceInfoByTaskCode(agvTaskCodeList []string) ([]TaskStatus, error) {
	url := fmt.Sprintf(
		"http://%s:%s/rcms/services/rest/hikRpcService/queryTaskStatus", utils.RcsIP, utils.RcsPort,
	)
	payload := map[string]interface{}{
		"reqCode":   utils.GenReqCode(),
		"taskCodes": agvTaskCodeList,
	}

	body, err := utils.SendPost(7, url, payload)
	if err != nil {
		return nil, err
	}

	var queryTaskStatusResponse QueryTaskStatusResponse
	err = json.Unmarshal([]byte(body), &queryTaskStatusResponse)
	if err != nil {
		return nil, err
	}

	if queryTaskStatusResponse.Code != "0" {
		return nil, errors.New(queryTaskStatusResponse.Message)
	}

	if len(queryTaskStatusResponse.Data) == 0 {
		return nil, errors.New("未找到对应任务的设备信息")
	}

	return queryTaskStatusResponse.Data, nil
}
