package tcs

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/db/model/commonmodel"
	"pod2/db/model/taskmodel"
	"pod2/db/model/vo"
	"pod2/global"
	"pod2/log"
	"pod2/utils"
	"pod2/utils/errmsg"
	"strconv"
	"strings"
	"time"
)

type GenTcsTaskRequestParam struct {
	PortID   string `json:"portId"`   //buffer有4个料口。上左：11、上右：10、下左：01、下右：00。2位字符串
	TaskCode string `json:"taskCode"` // buffer任务编号，由MCS下发。20位字符串
	AgvID    string `json:"agvId"`    // AGV编号，由MCS下发。10位字符串
	Floor    string `json:"floor"`
}

type LifterTaskRequestParam struct {
	PortID       string `json:"portId"`       //buffer有4个料口。上左：11、上右：10、下左：01、下右：00。2位字符串
	TaskCode     string `json:"taskCode"`     // lifter任务编号，由MCS下发。20位字符串以内
	AgvID        string `json:"agvId"`        // AGV编号，由MCS下发。4位字符串，固定的
	AgvWorkFloor string `json:"agvWorkFloor"` // 1：下层、2：上层、3：双层
}

type genTcsTaskReturnStatus struct {
	ReqCode string               `json:"reqCode"`
	Code    string               `json:"code"`
	Message string               `json:"message"`
	Data    []GenTcsResponseData `json:"data"`
}

type lifterReplyDTO struct {
	ReqCode string `json:"reqCode"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type GenTcsResponseData struct {
	PortID           string `json:"portId"`
	TaskCode         string `json:"taskCode"`
	AgvID            string `json:"agvId"`
	TaskTriggerReply string `json:"taskTriggerReply"`
}

type UpdateTcsTask struct {
	MainTaskID      string                 `json:"mainTaskId"`
	DeviceID        string                 `json:"deviceId"`
	DeviceType      string                 `json:"deviceType"`
	PortID          string                 `json:"portId"`
	TcsTaskCodeForm string                 `json:"tcsTaskCodeForm"`
	TaskType        string                 `json:"taskType"`
	ExecuteFloors   commonmodel.Floors     `json:"executeFloors"`
	FinishFloors    taskmodel.FinishFloors `json:"finishFloors"` //哪一层。finish还是None
}

// GenTcsTask PortID string, TaskType主任务类型
func GenTcsTask(portBody vo.TcsModelBody) (bool, UpdateTcsTask, vo.GenTaskErrInfo) {
	log.Logger.Infof("============Start generating TCS tasks===============")
	var err error
	var url string
	var genTaskErrInfo vo.GenTaskErrInfo
	if portBody.DeviceType == global.Buffer {
		buffer, _ := basedao.NewBufferDao().GetBufferByBufferID(portBody.DeviceID)
		url = fmt.Sprintf("http://%s:%s/api/v1/midware/taskControl/genDeviceTask", buffer.BufferIP, utils.TcsPort)
	} else if portBody.DeviceType == global.Lifter {
		lifter, _ := basedao.NewLifterDao().GetLifterByLifterID(portBody.DeviceID)
		url = fmt.Sprintf("http://%s:%s/api/v1/midware/taskControl/genDeviceTask", lifter.LifterIP, utils.LifterPort)
	} else {
		log.Logger.Errorf("The device types are not buffer and lifter")
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: portBody.DeviceType,
			ObjectID:   portBody.DeviceID,
			ErrInfo:    fmt.Errorf("tcs-midware err: The device types are not buffer and lifter"),
		}
		return false, UpdateTcsTask{}, genTaskErrInfo
	}
	log.Logger.Infof("send to tcs %s !\n", url)

	mainTask, err := taskdao.NewMaintaskdao().GetMainTaskByID(portBody.MainTaskID)
	if err != nil {
		log.Logger.Errorf("GetMainTaskByID  | Error: %s\n", err.Error())
	}

	var taskCode string
	if mainTask.TcsTaskFrom != "" {
		taskCode = mainTask.TcsTaskFrom //表示不是第一次生成Tcs任务
	} else {
		taskCode = portBody.PortID + utils.GenerateRandomID(11) //表示是第一次生成Tcs任务
	}

	var reqValue map[string]interface{}
	// 根据设备类型的不同，对应的参数列表不同
	if portBody.DeviceType == global.Buffer {
		var paramList []GenTcsTaskRequestParam
		for _, v := range portBody.ExecuteFloors {
			paramList = append(paramList, GenTcsTaskRequestParam{
				PortID:   portBody.PortID,
				AgvID:    mainTask.AgvID, // AGV编号，由MCS下发。4位字符串
				Floor:    v.Floor,
				TaskCode: taskCode, // buffer任务编号，由MCS下发。20位字符串
			})
		}

		reqValue = map[string]interface{}{
			"reqCode": utils.GenReqCode(),
			"reqTime": time.Now().Format("2006-01-02 15:04:05.000"),
			"param":   paramList,
		}
	} else if portBody.DeviceType == global.Lifter {
		var paramList = LifterTaskRequestParam{
			AgvID:        mainTask.AgvID,
			PortID:       portBody.PortID,
			TaskCode:     taskCode,
			AgvWorkFloor: strconv.Itoa(int(mainTask.PortFloor)),
		}

		reqValue = map[string]interface{}{
			"reqCode": utils.GenReqCode(),
			"reqTime": time.Now().Format("2006-01-02 15:04:05.000"),
			"param":   paramList,
		}
	}

	jsonValue, _ := json.Marshal(reqValue)
	log.Logger.Infof("================>The request body for generating Tcs tasks: %s\n", string(jsonValue))

	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonValue)))
	if err != nil {
		log.Logger.Errorf("http.NewRequest() Line 43 | Error: %s \n", err.Error())
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: portBody.DeviceType,
			ObjectID:   portBody.DeviceID,
			ErrInfo:    fmt.Errorf("tcs-midware err: %v", err),
		}
		return false, UpdateTcsTask{}, genTaskErrInfo
	}

	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: global.HTTPTimeOut}
	resp, err := client.Do(req)
	if err != nil {
		log.Logger.Errorf("Generate tcs Task  | Error: %s\n", err.Error())
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: portBody.DeviceType,
			ObjectID:   portBody.DeviceID,
			ErrInfo:    fmt.Errorf("tcs-midware err: %v", err),
		}
		return false, UpdateTcsTask{}, genTaskErrInfo
	}
	log.Logger.Infof("==============MCS->TCS request was sent successfully.===============")

	temp, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Logger.Errorf("io.ReadAll(resp.Body) Line 56| Error: %s\n", err.Error())
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	var getBody genTcsTaskReturnStatus
	var lifterReply lifterReplyDTO
	var respCode string
	if portBody.DeviceType == global.Buffer {
		err = json.Unmarshal(temp, &getBody)
		if err != nil {
			log.Logger.Errorf("Can't tell if the Tcs task generation request was successful. "+
				"There's an issue parsing the request response parameters.   %s\n", errmsg.GetErrMsg(errmsg.ErrorUnmarshal))
			genTaskErrInfo = vo.GenTaskErrInfo{
				ObjectType: portBody.DeviceType,
				ObjectID:   portBody.DeviceID,
				ErrInfo:    fmt.Errorf("tcs-midware err: response body err, %v", string(temp)),
			}
			return false, UpdateTcsTask{}, genTaskErrInfo
		}

		respCode = getBody.Code
	} else if portBody.DeviceType == global.Lifter {
		err = json.Unmarshal(temp, &lifterReply)
		if err != nil {
			log.Logger.Errorf("Can't determine if the request to generate TCS tasks succeeded. "+
				"Error occurred while parsing response parameters. : %s\n", errmsg.GetErrMsg(errmsg.ErrorUnmarshal))
			genTaskErrInfo = vo.GenTaskErrInfo{
				ObjectType: portBody.DeviceType,
				ObjectID:   portBody.DeviceID,
				ErrInfo:    fmt.Errorf("tcs-midware err: response body err, %v", string(temp)),
			}
			return false, UpdateTcsTask{}, genTaskErrInfo
		}

		respCode = lifterReply.Code
	} else {
		log.Logger.Errorf("The returned device types are not buffer and lifter")
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: portBody.DeviceType,
			ObjectID:   portBody.DeviceID,
			ErrInfo:    fmt.Errorf("tcs-midware err: The returned device types are not buffer and lifter"),
		}
		return false, UpdateTcsTask{}, genTaskErrInfo
	}

	if respCode != "0" { // 根据code的值来判断是否生成成功 0：成功 1-N：失败
		log.Logger.Errorf("Generate Tcs Task  | Error: %s\n", getBody.Message)
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: portBody.DeviceType,
			ObjectID:   portBody.DeviceID,
			ErrInfo:    fmt.Errorf("tcs-midware err: respCode is %v", respCode),
		}
		return false, UpdateTcsTask{}, genTaskErrInfo
	}
	log.Logger.Infof("Generate TCS Task Success")

	//不管请求成功与否,更新MainTask表中的TcsTaskFrom字段，都要在得到响应之后在更新，没有值则说明请求失败，没有响应;有值则说明，请求成功，子任务已生成
	// 如果后面由于其他子任务生成失败，导致这里重复生成的时候，就会根据TcsTaskFrom字段来判断是否已经生成过子任务了
	if mainTask.TcsTaskFrom == "" {
		mainTask.TcsTaskFrom = taskCode
		if err = taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask); err != nil {
			log.Logger.Errorf("Update MainTask RcsUUID | Error: %s\n", err.Error())
		}
	}

	var updateTcsTask = UpdateTcsTask{
		TcsTaskCodeForm: mainTask.TcsTaskFrom,
		MainTaskID:      portBody.MainTaskID,
		DeviceID:        portBody.DeviceID,
		DeviceType:      portBody.DeviceType,
		PortID:          portBody.PortID,
		TaskType:        portBody.TaskType,
		ExecuteFloors:   portBody.ExecuteFloors,
		FinishFloors:    portBody.FinishFloors,
	}
	return true, updateTcsTask, vo.GenTaskErrInfo{}
}
