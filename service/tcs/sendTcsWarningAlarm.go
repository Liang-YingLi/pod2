package tcs

import (
	"encoding/json"
	"errors"
	"fmt"
	"pod2/db/dao/basedao"
	"pod2/global"
	"pod2/utils"
	"time"
)

type SendRollerWarningAndAlarmResponse struct {
	ReqCode string `json:"reqCode"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SendTcsWarningAlarm 发送报警和警告！！！
func SendTcsWarningAlarm(caller, deviceID, warningCode, alarmCode string) error {
	if caller == global.Buffer {
		BufferIP, err := basedao.NewBufferDao().GetBufferIPByBufferID(deviceID)
		if err != nil {
			return err
		}

		url := fmt.Sprintf("http://%s:%s/api/v1/midware/warningAlarm/setDeviceWarningAlarm", BufferIP, utils.BufferPort)
		payload := map[string]interface{}{
			"reqCode":           utils.GenReqCode(),
			"reqTime":           time.Now().Format("2006-01-02 15:04:05"),
			"writeWarningCode1": warningCode,
			"writeAlarmCode1":   alarmCode,
		}

		body, err := utils.SendPost(7, url, payload)
		if err != nil {
			return err
		}

		var sendRollerWarningAndAlarmResponse SendRollerWarningAndAlarmResponse
		err = json.Unmarshal(body, &sendRollerWarningAndAlarmResponse)
		if err != nil {
			return err
		}

		if sendRollerWarningAndAlarmResponse.Code != "0" {
			return errors.New(sendRollerWarningAndAlarmResponse.Message)
		}
	} else if caller == global.Lifter {
		LifterIP, err := basedao.NewLifterDao().GetLifterIPByLifterID(deviceID)
		if err != nil {
			return err
		}

		url := fmt.Sprintf("http://%s:%s/api/v1/midware/warningAlarm/setDeviceWarningAlarm", LifterIP, utils.LifterPort)
		payload := map[string]interface{}{
			"reqCode":           utils.GenReqCode(),
			"reqTime":           time.Now().Format("2006-01-02 15:04:05"),
			"writeWarningCode1": warningCode,
			"writeAlarmCode1":   alarmCode,
		}

		body, err := utils.SendPost(7, url, payload)
		if err != nil {
			return err
		}

		var sendRollerWarningAndAlarmResponse SendRollerWarningAndAlarmResponse
		err = json.Unmarshal(body, &sendRollerWarningAndAlarmResponse)
		if err != nil {
			return err
		}

		if sendRollerWarningAndAlarmResponse.Code != "0" {
			return errors.New(sendRollerWarningAndAlarmResponse.Message)
		}
	}

	return nil
}
