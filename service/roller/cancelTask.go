package roller

import (
	"encoding/json"
	"errors"
	"fmt"
	"pod2/db/dao/basedao"
	"pod2/log"
	"pod2/utils"
	"time"
)

type CancelTaskResponse struct {
	ReqCode string `json:"reqCode"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CancelRollerTask TODO 待完成！！！
func CancelRollerTask(rollerID string) error {
	rollerIP, err := basedao.NewRollerDao().GetRollerIPByRollerID(rollerID)
	if err != nil {
		return err
	}

	log.Logger.Infof("rollerID11 = %v, rollerIP11 = %v", rollerID, rollerIP)
	url := fmt.Sprintf("http://%s:%s/api/v1/midware/taskControl/deviceTaskCancel", rollerIP, utils.RollerPort)
	payload := map[string]interface{}{
		"reqCode": utils.GenReqCode(),
		"reqTime": time.Now().Format("2006-01-02 15:04:05.000"),
		"param": []map[string]string{
			{"floor": "1"},
			{"floor": "2"},
		},
	}

	log.Logger.Infof("CancelRollerTask the payload = %v, url = %v", payload, url)
	body, err := utils.SendPost(7, url, payload)
	if err != nil {
		log.Logger.Errorf("SendPost for CancelRollerTask err: %v", err)
		return err
	}

	var cancelTaskResponse CancelTaskResponse
	err = json.Unmarshal([]byte(body), &cancelTaskResponse)
	if err != nil {
		log.Logger.Errorf("CancelTaskResponse Unmarshal err: %v \n", err)
		return err
	}
	log.Logger.Infof("CancelRollerTask11 = %v", cancelTaskResponse)

	if cancelTaskResponse.Code != "0" {
		return errors.New(cancelTaskResponse.Message)
	}
	return err
}
