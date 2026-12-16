package rcs

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"pod2/global"
	"pod2/log"
	"pod2/utils"
	"pod2/utils/errmsg"
)

type ReturnContinueTaskBody struct {
	Code    string `json:"code"`    //返回码 0：成功 1：失败
	Message string `json:"message"` //返回消息
	ReqCode string `json:"reqCode"` //请求编号
}

func (svc *Service) RecoverTask(taskCode string) (bool, string) {
	client := &http.Client{Timeout: global.HTTPTimeOut}
	url := fmt.Sprintf("http://%s:%s/rcms/services/rest/hikRpcService/continueTask", utils.RcsIP, utils.RcsPort)
	value := map[string]string{
		"reqCode":  utils.GenReqCode(),
		"taskCode": taskCode,
	}
	jsonValue, _ := json.Marshal(value)
	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonValue)))
	if err != nil {
		return false, "AGV continue taskmodel | Error(): " + errmsg.GetErrMsg(errmsg.ErrorNewRequest)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("sectionId", "1")
	//req.Header.Set("Authorization", "Bearer"+token)
	resp, reqErr := client.Do(req)
	if reqErr != nil {
		return false, "AGV continue taskModel | Error(): " + errmsg.GetErrMsg(errmsg.ErrorRequest)
	}
	log.Logger.Infof("The AGV continue request has been sent, and the request parameters are:  %#v", req)

	body, respErr := io.ReadAll(resp.Body)
	if respErr != nil {
		return false, "AGV continue taskmodel | Error(): " + errmsg.GetErrMsg(errmsg.ErrorRadioReembody)
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			log.Logger.Errorf(err.Error())
		}
	}(resp.Body)

	var getBody ReturnContinueTaskBody
	unmarshalErr := json.Unmarshal(body, &getBody)
	if unmarshalErr != nil {
		return false, "AGV continue taskmodel | Error(): " + errmsg.GetErrMsg(errmsg.ErrorUnmarshal)
	}

	if getBody.Code != "0" {
		return false, errmsg.GetErrMsg(errmsg.ErrorContinueTask)
	}
	return true, errmsg.GetErrMsg(errmsg.SuccessContinueTask)
}
