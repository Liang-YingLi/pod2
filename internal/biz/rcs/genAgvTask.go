package rcs

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"pod2/global"
	"pod2/internal/model/taskmodel"
	"pod2/internal/model/vo"
	"pod2/log"
	"pod2/utils"
	"pod2/utils/errmsg"
)

type GenAgvTaskParamReturnParam struct {
	ReqCode string `json:"reqCode"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    string `json:"data"` // AGV任务单号
}

type UpdateAgvTask struct {
	AgvCode              string                     `json:"agvCode"`
	RcsStartTime         time.Time                  `json:"rcsStartTime"`
	AgvTaskCodeForm      string                     `json:"agvTaskCodeForm"`
	TaskType             string                     `json:"taskType"`
	Priority             int8                       `json:"priority"`
	ManualRepairPosition taskmodel.PositionCodePath `json:"manualRepairPosition"` // sn码扫描位置
	FromPosition         taskmodel.PositionCodePath `json:"formPosition"`
	ToPosition           taskmodel.PositionCodePath `json:"toPosition"`
	Path                 taskmodel.Path             `json:"path"`
	MainTaskID           string                     `json:"mainTaskId"`
	// SubTaskID       string                     `json:"subTaskId"`  // 等同于AgvTaskCodeForm
}

func NewAgvTaskCode() string {
	return utils.GenerateUUID()
}

// GenAgvTask 生成AGVTask 给RCS执行调度，返回AGVTaskID   positionCodePath(所有路径的集合)
func (svc *Service) GenAgvTask(agvBody vo.AgvModelBody) (bool, UpdateAgvTask, vo.GenTaskErrInfo) {
	mainTask, err := svc.mainTaskRepo.GetMainTaskByID(agvBody.MainTaskID)
	if err != nil {
		log.Logger.Errorf("GetMainTaskByID  | Error: %s\n", err.Error())
	}

	var taskCode string
	if mainTask.RcsUUID != "" {
		taskCode = mainTask.RcsUUID
	} else {
		taskCode = NewAgvTaskCode()
	}

	ok, data, errInfo := svc.sendAgvTask(agvBody, taskCode)
	if !ok {
		return false, UpdateAgvTask{}, errInfo
	}
	if mainTask.RcsUUID == "" {
		mainTask.RcsUUID = taskCode
		if err = svc.mainTaskRepo.UpdateMainTaskTODB(mainTask); err != nil {
			log.Logger.Errorf("Update MainTask RcsUUID | Error: %s\n", err.Error())
		}
	}
	return true, data, errInfo
}

func (svc *Service) GenAgvTaskWithCode(agvBody vo.AgvModelBody, taskCode string) (bool, UpdateAgvTask, vo.GenTaskErrInfo) {
	return svc.sendAgvTask(agvBody, taskCode)
}

func (svc *Service) sendAgvTask(agvBody vo.AgvModelBody, taskCode string) (bool, UpdateAgvTask, vo.GenTaskErrInfo) {
	var err error
	var genTaskErrInfo vo.GenTaskErrInfo
	//重复任务检查
	if isReplicated, agvTask := svc.checkReplicatedTask(agvBody.AgvCode); isReplicated {
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: global.Agv,
			ObjectID:   agvBody.AgvCode,
			ErrInfo:    fmt.Errorf("agvTask err: agvTask replicated for %+v ", agvTask),
		}
		return false, UpdateAgvTask{}, genTaskErrInfo
	}

	client := &http.Client{Timeout: global.HTTPTimeOut}
	url := fmt.Sprintf("http://%s:%s/rcms/services/rest/hikRpcService/genAgvSchedulingTask", utils.RcsIP, utils.RcsPort)

	positionCodePath := []map[string]string{ // 注意顺序，RCS根据切片的索引顺序来执行路径
		{
			"positionCode": agvBody.FromPosition.PositionCode, //起始位置(其实是AGV前往Port的位置)
			"type":         agvBody.FromPosition.Type,
		},
		{
			"positionCode": agvBody.ToPosition.PositionCode, //终点位置(AGV抵达料口后，离开料口前往停车位置)
			"type":         agvBody.ToPosition.Type,
		},
	}

	if agvBody.FromPosition.PositionCode == "" {
		positionCodePath = []map[string]string{
			{
				"positionCode": agvBody.ToPosition.PositionCode,
				"type":         agvBody.ToPosition.Type,
			},
		}
	}

	// 生成buffer左上口ng物料处理的agv任务
	// 判断是否需要触发sn扫码的agv任务
	ngMaterialHandTrigger := false
	for _, agvBodyEF := range agvBody.ExecuteFloors {
		if agvBodyEF.TaskCall == global.TestNg {
			ngMaterialHandTrigger = true
			break
		}
	}

	if agvBody.TaskType == global.TestNgTaskDown && ngMaterialHandTrigger {
		positionCodePath = []map[string]string{ // 注意顺序，RCS根据切片的索引顺序来执行路径
			{
				"positionCode": agvBody.FromPosition.PositionCode, //起始位置(其实是AGV前往Port的位置)
				"type":         agvBody.FromPosition.Type,
			},
			{
				"positionCode": agvBody.ManualRepairPosition.PositionCode, //人工维修区位置
				"type":         agvBody.ManualRepairPosition.Type,
			},
			{
				"positionCode": agvBody.ManualRepairPosition.PositionCode, //终点位置(AGV抵达料口后，离开料口前往停车位置)
				"type":         agvBody.ManualRepairPosition.Type,
			},
		}
	}

	var reqCode = utils.GenReqCode()

	reqValue := map[string]interface{}{
		"reqCode":          reqCode,
		"agvCode":          agvBody.AgvCode,  // AgvID
		"taskTyp":          agvBody.TaskType, // 内置任务类型或者自定义任务类型
		"taskCode":         taskCode,         // 任务单号(只能是UUID)
		"priority":         agvBody.Priority,
		"positionCodePath": positionCodePath, //位置路径： positionCode": "p01点位编号", "type": "00"
	}
	jsonValue, _ := json.Marshal(reqValue)

	req, _ := http.NewRequest("POST", url, strings.NewReader(string(jsonValue)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		log.Logger.Errorf("Generate AGV Task  | Error: %s\n", err.Error())
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: global.Agv,
			ObjectID:   agvBody.AgvCode,
			ErrInfo:    fmt.Errorf("agvTask err: %v", err),
		}
		return false, UpdateAgvTask{}, genTaskErrInfo
	}
	log.Logger.Infof("==============MCS->RCS The request was sent successfully.===============")

	test, _ := io.ReadAll(resp.Body)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	var getBody GenAgvTaskParamReturnParam
	if err = json.Unmarshal(test, &getBody); err != nil {
		log.Logger.Errorf(errmsg.GetErrMsg(errmsg.ErrorUnmarshal))
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: global.Agv,
			ObjectID:   agvBody.AgvCode,
			ErrInfo:    fmt.Errorf("agvTask err: %v", err),
		}
		return false, UpdateAgvTask{}, genTaskErrInfo
	}
	log.Logger.Infof("AGV run custom taskmodel | Return: %#v \n", getBody.Data)

	agvTaskID := getBody.Data
	if getBody.Code != "0" {
		statuses, queryErr := svc.GetDeviceInfoByTaskCode([]string{taskCode})
		if queryErr != nil || len(statuses) == 0 {
			messageLower := strings.ToLower(getBody.Message)
			alreadyExists := strings.Contains(getBody.Message, "已存在") ||
				strings.Contains(messageLower, "already exist") ||
				strings.Contains(messageLower, "exists")
			if !alreadyExists {
				log.Logger.Errorf("Generate Agv Task  | Error: %s\n", getBody.Message)
				genTaskErrInfo = vo.GenTaskErrInfo{
					ObjectType: global.Agv,
					ObjectID:   agvBody.AgvCode,
					ErrInfo:    fmt.Errorf("agvTask err: respCode is %v", getBody.Code),
				}
				return false, UpdateAgvTask{}, genTaskErrInfo
			}
		} else if statuses[0].TaskCode != "" {
			agvTaskID = statuses[0].TaskCode
		}
		log.Logger.Infof("Generate Agv Task already exists, taskCode=%s respCode=%s message=%s", taskCode, getBody.Code, getBody.Message)
	}
	if agvTaskID == "" {
		agvTaskID = taskCode
	}

	var updateAgvTask UpdateAgvTask
	updateAgvTask.AgvTaskCodeForm = agvTaskID
	updateAgvTask.TaskType = agvBody.TaskType
	updateAgvTask.AgvCode = agvBody.AgvCode
	updateAgvTask.RcsStartTime = time.Now()
	updateAgvTask.Priority = agvBody.Priority
	updateAgvTask.ManualRepairPosition = agvBody.ManualRepairPosition
	updateAgvTask.FromPosition = agvBody.FromPosition
	updateAgvTask.ToPosition = agvBody.ToPosition
	updateAgvTask.Path = positionCodePath
	updateAgvTask.MainTaskID = agvBody.MainTaskID
	return true, updateAgvTask, vo.GenTaskErrInfo{}
}

// 检查同一辆agv，是否有正在进行中的任务，有就返回true，没就返回false
func (svc *Service) checkReplicatedTask(agvCode string) (bool, taskmodel.AgvTask) {
	agvTasks, _ := svc.agvTaskRepo.GetAgvTaskByAgvCode(agvCode)

	if len(agvTasks) <= 0 {
		return false, taskmodel.AgvTask{}
	}

	// 遍历agvTasks，如果其状态不为完成和失败(表示是进行中的状态)，则返回true。即该agv已有进行中的任务，不再重复生成
	for _, agvTask := range agvTasks {
		if agvTask.TaskStatus != global.Failed && agvTask.TaskStatus != global.DeviceTaskStatus4Finished {
			return true, agvTask
		}
	}

	return false, taskmodel.AgvTask{}
}
