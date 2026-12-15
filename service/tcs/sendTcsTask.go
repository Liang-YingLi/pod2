package tcs

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/taskmodel"
	"pod2/global"
	"pod2/log"
	"pod2/utils"
	"pod2/utils/errmsg"
	"strings"
	"time"
)

type RequestParamOfTCSDocking struct {
	PortID     string `json:"portId"`
	AgvID      string `json:"agvId"`
	Floor      string `json:"floor"`
	TaskCode   string `json:"taskCode"`
	AgvArrived string `json:"agvArrived"`
}

type ReturnTcsTaskDockingBody struct {
	ReqCode string                     `json:"reqCode"`
	Code    string                     `json:"code"`
	Message string                     `json:"message"`
	Data    []ResponseDataOfTCSDocking `json:"data"`
}
type ResponseDataOfTCSDocking struct {
	PortID          string `json:"portId"`
	AgvID           string `json:"agvId"`
	AgvArriveNotice string `json:"agvArriveNotice"`
	TaskCode        string `json:"taskCode"`
}

// SendTcsTaskToDocking 下发TCS对接任务(待完善)
func SendTcsTaskToDocking(mainTaskOld taskmodel.MainTask) (bool, string) {
	// 上游agvArrived改了值，没赋值到下游这里。这里还是重新获取一下值吧
	// 哪个合理：(1)上游赋值的mainTask，层层传给下游代码？ (2)重新从数据库获取值
	mainTask, _ := taskdao.NewMaintaskdao().GetMainTaskByID(mainTaskOld.MainTaskID)

	//根据tcs的任务编号查询
	tcsTaskObj, err := taskdao.NewTcstaskdao().GetTcsTaskByTcsTaskID(mainTask.TcsTaskID)
	if err != nil {
		log.Logger.Errorf("SendTcsTaskToDocking err | Query the records according to the task number of TCS:%s\n", err)
		return false, err.Error()
	}

	// 封装请求路径以及请求参数
	var url string
	var paramList []RequestParamOfTCSDocking
	var reqParamLifter = make(map[string]interface{}, 3)

	if mainTask.Caller == global.Buffer {
		buffer, _ := basedao.NewBufferDao().GetBufferByBufferID(tcsTaskObj.DeviceID)
		url = fmt.Sprintf("http://%s:%s/api/v1/midware/taskControl/agvArrived", buffer.BufferIP, utils.LifterPort)

		for _, v := range tcsTaskObj.ExecuteFloors {
			// 对接的时候，会告诉设备对应的要执行任务的那一层，Agv已经到位，参数列表是可变的
			paramList = append(paramList, RequestParamOfTCSDocking{
				PortID:     tcsTaskObj.PortID, //对接口编号
				Floor:      v.Floor,           //层数 0：下层lower  1：上层upper
				AgvID:      mainTask.AgvID,    //对接AGV编号
				TaskCode:   tcsTaskObj.TcsTaskID,
				AgvArrived: "1", //0:无  1AGV已到位
			})
		}
	} else if mainTask.Caller == global.Lifter {
		lifter, _ := basedao.NewLifterDao().GetLifterByLifterID(tcsTaskObj.DeviceID)
		url = fmt.Sprintf("http://%s:%s/api/v1/midware/taskControl/agvArrived", lifter.LifterIP, utils.TcsPort)

		reqParamLifter = map[string]interface{}{
			"agvId":      mainTask.AgvID,
			"taskCode":   tcsTaskObj.TcsTaskID,
			"agvArrived": "1", //0:无  1AGV已到位。1位字符串
		}
	} else {
		log.Logger.Errorf("SendTcsTaskToDocking err | Task distribution failed. The Caller parameter is incorrect.:%s\n", mainTask.Caller)
		return false, "SendTcsTaskToDocking err | 任务下发失败，Caller参数错误"
	}

	var reqValue map[string]interface{}
	reqValue = map[string]interface{}{
		"reqCode": utils.GenReqCode(),
		"reqTime": time.Now().Format("2006-01-02 15:04:05.000"),
		"param":   paramList,
	}
	if mainTask.Caller == global.Lifter {
		reqValue = map[string]interface{}{
			"reqCode": utils.GenReqCode(),
			"reqTime": time.Now().Format("2006-01-02 15:04:05.000"),
			"param":   reqParamLifter,
		}
	}

	jsonValue, _ := json.Marshal(reqValue)
	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonValue)))
	if err != nil {
		return false, errmsg.GetErrMsg(errmsg.ErrorNewRequest)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: global.HTTPTimeOut}
	resp, reqErr := client.Do(req)
	if reqErr != nil {
		return false, errmsg.GetErrMsg(errmsg.ErrorRequest)
	}

	body, respErr := io.ReadAll(resp.Body)
	if respErr != nil {
		return false, errmsg.GetErrMsg(errmsg.ErrorRadioReembody)
	}
	defer resp.Body.Close()

	var getBody ReturnTcsTaskDockingBody
	var lifterReply lifterReplyDTO
	var respCode string
	if mainTask.Caller == global.Buffer {
		unmarshalErr := json.Unmarshal(body, &getBody)
		if unmarshalErr != nil {
			log.Logger.Errorf("TCS AgvArrived Response Body Unmarshal | Error : %s \n", unmarshalErr)
			return false, errmsg.GetErrMsg(errmsg.ErrorUnmarshal)
		}

		respCode = getBody.Code
	} else if mainTask.Caller == global.Lifter {
		unmarshalErr := json.Unmarshal(body, &lifterReply)
		if unmarshalErr != nil {
			log.Logger.Errorf("TCS AgvArrived Response Body Unmarshal | Error : %s \n", unmarshalErr)
			return false, errmsg.GetErrMsg(errmsg.ErrorUnmarshal)
		}

		respCode = lifterReply.Code
	} else {
		log.Logger.Errorf("The mainTask.Caller is not buffer and lifter")
		return false, "The mainTask.Caller is not buffer and lifter"
	}

	if respCode != "0" {
		log.Logger.Errorf("The TCS response code is incorrect: %s \n", respCode)
		return false, errmsg.GetErrMsg(errmsg.ErrorContinueTask)
	}

	return true, errmsg.GetErrMsg(errmsg.SuccessContinueTask)
}
