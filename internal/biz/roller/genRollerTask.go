package roller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"pod2/global"
	"pod2/internal/model/commonmodel"
	"pod2/internal/model/taskmodel"
	"pod2/internal/model/vo"
	"pod2/log"
	"pod2/utils"
	"pod2/utils/errmsg"
)

type GenRollerTaskRequestParam struct {
	Floor           string `json:"floor"` //上层
	TaskCode        string `json:"taskCode"`
	Direction       string `json:"direction"`       // 左/右
	LoadType        string `json:"loadType"`        // 进/出  上料类型，要用数字代表吗？
	NextStationType string `json:"nextStationType"` // 工站类型，用于roller屏幕显示
	NextStation     string `json:"nextStation"`     // 料口位置  对于Roller来说，不需要知道位置，这个是AGV知道就可以了
	MaterialType    string `json:"materialType"`
}

type GenRollerTaskReturnStatus struct {
	ReqCode string `json:"reqCode"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type UpdateRollerTask struct {
	MainTaskID         string                 `json:"mainTaskId"`
	RollerID           string                 `json:"RollerId"`
	RollerTaskCodeForm string                 `json:"rollerTaskCodeForm"`
	TaskType           string                 `json:"taskType"`
	ExecuteFloors      commonmodel.Floors     `json:"executeFloors"` //分配Roller可以执行的Floor
	FinishFloors       taskmodel.FinishFloors `json:"finishFloors"`  //哪一层。Ok还是None
}

func NewRollerTaskCode(rollerBody vo.RollerModelBody) string {
	return rollerBody.TaskType + strconv.Itoa(int(rollerBody.Floor)) + rollerBody.RollerID + utils.GenerateRandomID(8)
}

// GenRollerTask 向 roller_task 新增，并设置状态：Ready。taskType主任务类型，原因：RCS参数中有设置tackCode选项，想使用任务类型作为开头，但要和任务类型区分开
func (svc *Service) GenRollerTask(rollerBody vo.RollerModelBody) (bool, UpdateRollerTask, vo.GenTaskErrInfo) {
	mainTask, err := svc.mainTaskRepo.GetMainTaskByID(rollerBody.MainTaskID)
	if err != nil {
		log.Logger.Errorf("GetMainTaskByID  | Error: %s\n", err.Error())
		return false, UpdateRollerTask{}, vo.GenTaskErrInfo{
			ObjectType: global.Roller,
			ObjectID:   rollerBody.RollerID,
			ErrInfo:    fmt.Errorf("roller-midware err: %v", err),
		}
	}

	var taskCode string
	if mainTask.RollerTaskFrom != "" {
		taskCode = mainTask.RollerTaskFrom
	} else {
		taskCode = NewRollerTaskCode(rollerBody)
	}

	ok, data, errInfo := svc.sendRollerTask(mainTask, rollerBody, taskCode)
	if !ok {
		return false, UpdateRollerTask{}, errInfo
	}
	if mainTask.RollerTaskFrom == "" {
		mainTask.RollerTaskFrom = taskCode
		if err := svc.mainTaskRepo.UpdateMainTaskTODB(mainTask); err != nil {
			log.Logger.Errorf("Update MainTask RcsUUID | Error: %s\n", err.Error())
		}
	}
	return true, data, errInfo
}

func (svc *Service) GenRollerTaskWithCode(rollerBody vo.RollerModelBody, taskCode string) (bool, UpdateRollerTask, vo.GenTaskErrInfo) {
	mainTask, err := svc.mainTaskRepo.GetMainTaskByID(rollerBody.MainTaskID)
	if err != nil {
		log.Logger.Errorf("GetMainTaskByID  | Error: %s\n", err.Error())
		return false, UpdateRollerTask{}, vo.GenTaskErrInfo{
			ObjectType: global.Roller,
			ObjectID:   rollerBody.RollerID,
			ErrInfo:    fmt.Errorf("roller-midware err: %v", err),
		}
	}
	return svc.sendRollerTask(mainTask, rollerBody, taskCode)
}

func (svc *Service) sendRollerTask(mainTask taskmodel.MainTask, rollerBody vo.RollerModelBody, taskCode string) (bool, UpdateRollerTask, vo.GenTaskErrInfo) {
	log.Logger.Infof("============start generating the roller task===============")
	var genTaskErrInfo vo.GenTaskErrInfo

	var loadType int
	if rollerBody.TaskType == global.Feeding {
		loadType = utils.Load
	} else if rollerBody.TaskType == global.UnFeeding || rollerBody.TaskType == global.TestNgTaskDown {
		loadType = utils.UnLoad
	}

	// lifter左边=1，buffer右边=2
	var nextStationType string
	var paramList []GenRollerTaskRequestParam
	direction := utils.LeftInput
	if mainTask.Caller == global.Buffer {
		direction = 2
		nextStationType = "02"
	} else if mainTask.Caller == global.Lifter {
		direction = 1
		nextStationType = "03"
	}

	var materialType string
	for _, ef := range rollerBody.ExecuteFloors {
		if ef.MaterialType == "Vulcan" {
			materialType = "1"
		} else if ef.MaterialType == "Umbriel" {
			materialType = "2"
		}

		paramList = append(paramList, GenRollerTaskRequestParam{
			Floor:           ef.Floor,
			TaskCode:        taskCode,
			Direction:       strconv.Itoa(direction), // todo 根据上下料类型，来判断左还是右
			LoadType:        strconv.Itoa(loadType),
			NextStationType: nextStationType,
			NextStation:     mainTask.DeviceID,
			MaterialType:    materialType,
		})
	}

	reqValue := map[string]interface{}{
		"reqCode": utils.GenReqCode(),
		"reqTime": time.Now().Format("2006-01-02 15:04:05"),
		"param":   paramList,
	}

	jsonValue, _ := json.Marshal(reqValue)
	log.Logger.Infof("============> Encapsulate the request body of the Roller task: %s\n", string(jsonValue))

	rollerIP, err := svc.rollerRepo.GetRollerIPByRollerID(rollerBody.RollerID)
	if err != nil {
		log.Logger.Errorf("GetRollerIPByRollerID  | Error: %v \n ", err)
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: global.Roller,
			ObjectID:   rollerBody.RollerID,
			ErrInfo:    fmt.Errorf("roller-midware err: %v", err),
		}
		return false, UpdateRollerTask{}, genTaskErrInfo
	}

	url := fmt.Sprintf("http://%s:%s/api/v1/midware/taskControl/genDeviceTask", rollerIP, utils.RollerPort)
	req, _ := http.NewRequest("POST", url, strings.NewReader(string(jsonValue)))
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: global.HTTPTimeOut}
	resp, err := client.Do(req)
	if err != nil {
		log.Logger.Errorf("Generate Roller Task  | Error: %s\n ", err.Error())
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: global.Roller,
			ObjectID:   rollerBody.RollerID,
			ErrInfo:    fmt.Errorf("roller-midware err: %v", err),
		}
		return false, UpdateRollerTask{}, genTaskErrInfo
	}
	defer resp.Body.Close()
	log.Logger.Infof("==============The request sent from MCS to Roller was successful===============")

	temp, _ := io.ReadAll(resp.Body)

	var getBody GenRollerTaskReturnStatus
	if unmarshalErr := json.Unmarshal(temp, &getBody); unmarshalErr != nil {
		log.Logger.Errorf(errmsg.GetErrMsg(errmsg.ErrorUnmarshal))
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: global.Roller,
			ObjectID:   rollerBody.RollerID,
			ErrInfo:    fmt.Errorf("roller-midware err: %v", string(temp)),
		}
		return false, UpdateRollerTask{}, genTaskErrInfo
	}
	log.Logger.Infof("The return value of the roller:----------%#v", getBody)

	respCode := getBody.Code
	if respCode != "0" && respCode != "4" {
		log.Logger.Errorf("Generate Roller Task  | Error: %s\n", getBody.Message)
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: global.Roller,
			ObjectID:   rollerBody.RollerID,
			ErrInfo:    fmt.Errorf("roller-midware err: respCode is %v", respCode),
		}
		return false, UpdateRollerTask{}, genTaskErrInfo
	}

	var updateRollerTask UpdateRollerTask
	updateRollerTask.MainTaskID = rollerBody.MainTaskID
	updateRollerTask.RollerID = rollerBody.RollerID
	updateRollerTask.RollerTaskCodeForm = taskCode
	updateRollerTask.TaskType = rollerBody.TaskType
	updateRollerTask.ExecuteFloors = rollerBody.ExecuteFloors
	updateRollerTask.FinishFloors = rollerBody.FinishFloors
	return true, updateRollerTask, vo.GenTaskErrInfo{}
}
