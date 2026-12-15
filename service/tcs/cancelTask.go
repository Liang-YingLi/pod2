package tcs

import (
	"encoding/json"
	"errors"
	"fmt"
	"pod2/db/dao/basedao"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/utils"
	"time"
)

type CancelTaskParam struct {
	PortID     string `json:"portId"`     //: "0201FG1",
	TaskCancel string `json:"taskCancel"` //       "taskCancel": "1",
}

type CancelTaskResponse struct {
	ReqCode string `json:"reqCode"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CancelTcsTask TODO: 取消TCS任务
func CancelTcsTask(mainTask taskmodel.MainTask) error {
	var ip string
	if mainTask.Caller == global.Lifter {
		lifter, _ := basedao.NewLifterDao().GetLifterByLifterID(mainTask.DeviceID)
		ip = lifter.LifterIP
	} else if mainTask.Caller == global.Buffer {
		buffer, _ := basedao.NewBufferDao().GetBufferByBufferID(mainTask.DeviceID)
		ip = buffer.BufferIP
	}
	url := fmt.Sprintf("http://%s:%s/api/v1/midware/taskControl/deviceTaskCancel", ip, utils.TcsPort)

	var payload map[string]interface{}
	// 根据不同设备类型，发送不同的请求参数
	if mainTask.Caller == global.Buffer {
		var paramList = CancelTaskParam{
			PortID:     mainTask.PortID,
			TaskCancel: "1",
		}

		payload = map[string]interface{}{
			"reqCode": utils.GenReqCode(),
			"reqTime": time.Now().Format("2006-01-02 15:04:05.000"),
			"param":   paramList,
		}
	} else if mainTask.Caller == global.Lifter {
		payload = map[string]interface{}{
			"reqCode":       utils.GenReqCode(),
			"reqTime":       time.Now().Format("2006-01-02 15:04:05.000"),
			"mcsTaskCancel": "1",
		}
	}

	body, err := utils.SendPost(7, url, payload)
	if err != nil {
		return err
	}
	var cancelTaskResponse CancelTaskResponse
	err = json.Unmarshal([]byte(body), &cancelTaskResponse)
	if err != nil {
		return err
	}

	if cancelTaskResponse.Code != "0" {
		return errors.New(cancelTaskResponse.Message)
	}
	return err
}
