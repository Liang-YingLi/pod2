package roller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"pod2/global"
	"pod2/internal/model/taskmodel"
	"pod2/log"
	"pod2/utils"
	"pod2/utils/errmsg"
)

type RequestParamOfRollerDocking struct {
	Floor      string `json:"floor"`
	AgvArrived string `json:"agvArrived"`
	TaskCode   string `json:"taskCode,omitempty"`
}

type ReturnRollerTaskDockingBody struct {
	ReqCode string                        `json:"reqCode"`
	Code    string                        `json:"code"`
	Message string                        `json:"message"`
	Data    []ResponseDataOfRollerDocking `json:"data"`
}
type ResponseDataOfRollerDocking struct {
	AgvArriveNotice string `json:"agvArriveNotice"`
	Floor           string `json:"floor"`
	TaskCode        string `json:"taskCode"`
}

// SendRollerTaskToDocking 下发给Pi对接任务 (待完善:下发指定Roller的IP)
func (svc *Service) SendRollerTaskToDocking(mainTaskOld taskmodel.MainTask) (bool, string) {
	// 上游agvArrived改了值，没赋值到下游这里。这里还是重新获取一下值吧
	// 哪个合理：(1)上游赋值的mainTask，层层传给下游代码？ (2)重新从数据库获取值
	mainTask, _ := svc.mainTaskRepo.GetMainTaskByID(mainTaskOld.MainTaskID)

	log.Logger.Infof("roller for agvArrived maintask = %v", mainTask)
	rollerIP, err := svc.rollerRepo.GetRollerIPByRollerID(mainTask.RollerID)
	if err != nil {
		return false, fmt.Sprintf("GetRollerIPByRollerID err: %v", err)
	}

	client := &http.Client{Timeout: global.HTTPTimeOut}
	url := fmt.Sprintf("http://%s:%s/api/v1/midware/taskControl/agvArrived", rollerIP, utils.RollerPort)
	taskCode := mainTask.RollerTaskID
	if taskCode == "" {
		taskCode = mainTask.RollerTaskFrom
	}

	var reqValue map[string]interface{}
	var paramList []RequestParamOfRollerDocking
	if mainTask.Caller == global.Buffer {
		for _, ef := range mainTask.ExecuteFloors {
			paramList = append(paramList, RequestParamOfRollerDocking{
				Floor:      ef.Floor, //层数 1：下层lower  2：上层upper
				AgvArrived: "1",      //0:无  1AGV已到位
				TaskCode:   taskCode,
			})
		}
	} else if mainTask.Caller == global.Lifter {
		if len(mainTask.ExecuteFloors) == 1 {
			for _, ef := range mainTask.ExecuteFloors {
				paramList = append(paramList, RequestParamOfRollerDocking{
					Floor:      ef.Floor, //层数 1：下层lower  2：上层upper
					AgvArrived: "1",      //0:无  1AGV已到位
					TaskCode:   taskCode,
				})
			}
		} else if len(mainTask.ExecuteFloors) == 2 {
			rollerTask, _ := svc.rollerTaskRepo.GetRollerTaskByrollerTaskID(mainTask.RollerTaskID)

			firstDockFlag := true
			for _, rollerTaskFFs := range rollerTask.FinishFloors {
				if rollerTaskFFs.FinishStatus == global.RollerFinishStatus4Finish { // 有完成的，就不是第一次给lifter发到达了
					firstDockFlag = false
				}
			}

			if firstDockFlag { // 第一次，就发上层到位
				paramList = []RequestParamOfRollerDocking{
					{
						Floor:      "2", //层数 1：下层lower  2：上层upper
						AgvArrived: "1", //0:无  1AGV已到位
						TaskCode:   taskCode,
					},
				}
			} else { // 第二次，就发下层到位
				paramList = []RequestParamOfRollerDocking{
					{
						Floor:      "1", //层数 1：下层lower  2：上层upper
						AgvArrived: "1", //0:无  1AGV已到位
						TaskCode:   taskCode,
					},
				}
			}

		}

	}

	reqValue = map[string]interface{}{
		"reqCode": utils.GenReqCode(),
		"reqTime": time.Now().Format("2006-01-02 15:04:05"),
		"param":   paramList,
	}
	jsonValue, _ := json.Marshal(reqValue)
	log.Logger.Infof("============>url = %v, Encapsulate the request body for the Roller's agvArrived task: %s\n", url, string(jsonValue))

	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonValue)))
	if err != nil {
		return false, errmsg.GetErrMsg(errmsg.ErrorNewRequest)
	}
	req.Header.Set("Content-Type", "application/json")
	//req.Header.Set("Authorization", "Bearer"+token)

	resp, reqErr := client.Do(req)
	if reqErr != nil {
		return false, errmsg.GetErrMsg(errmsg.ErrorRequest)
	}
	//log.Logger.Infof("-------请求Pi成功------")

	body, respErr := io.ReadAll(resp.Body)
	if respErr != nil {
		log.Logger.Errorf("rcs continue taskmodel | Error(): %s\n", respErr.Error())
		return false, errmsg.GetErrMsg(errmsg.ErrorRadioReembody)
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	var getBody ReturnRollerTaskDockingBody
	unmarshalErr := json.Unmarshal(body, &getBody)

	if unmarshalErr != nil {
		marshal, _ := json.Marshal(getBody)
		log.Logger.Errorf("Pi Response Body Unmarshal | Error : %s\n", string(marshal))
		return false, errmsg.GetErrMsg(errmsg.ErrorUnmarshal)
	}
	if getBody.Code != "0" {
		log.Logger.Errorf("The response code of the Roller is incorrect: %s\n", getBody.Code)
		return false, errmsg.GetErrMsg(errmsg.ErrorContinueTask)
	}

	return true, errmsg.GetErrMsg(errmsg.SuccessContinueTask)
}
