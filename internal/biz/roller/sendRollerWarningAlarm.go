package roller

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"pod2/utils"
)

type SendRollerWarningAndAlarmResponse struct {
	ReqCode string `json:"reqCode"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SendRollerWarningAlarm 发送报警和警告！！！
func (svc *Service) SendRollerWarningAlarm(rollerID, warningCode, alarmCode string) error {
	rollerIP, err := svc.rollerRepo.GetRollerIPByRollerID(rollerID)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("http://%s:%s/api/v1/midware/warningAlarm/setDeviceWarningAlarm", rollerIP, utils.RollerPort)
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
	return nil
}
