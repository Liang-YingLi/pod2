package roller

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

// GenRollerTask 向 roller_task 新增，并设置状态：Ready。taskType主任务类型，原因：RCS参数中有设置tackCode选项，想使用任务类型作为开头，但要和任务类型区分开
func GenRollerTask(rollerBody vo.RollerModelBody) (bool, UpdateRollerTask, vo.GenTaskErrInfo) {
	log.Logger.Infof("============start generating the roller task===============")
	var err error
	var genTaskErrInfo vo.GenTaskErrInfo
	// 解决由于其他子任务生成失败而造成Roller任务重复生成的问题
	mainTask, err := taskdao.NewMaintaskdao().GetMainTaskByID(rollerBody.MainTaskID)
	if err != nil {
		log.Logger.Errorf("GetMainTaskByID  | Error: %s\n", err.Error())
		genTaskErrInfo = vo.GenTaskErrInfo{
			ObjectType: global.Roller,
			ObjectID:   rollerBody.RollerID,
			ErrInfo:    fmt.Errorf("roller-midware err: %v", err),
		}
		return false, UpdateRollerTask{}, genTaskErrInfo
	}

	var taskCode string
	if mainTask.RollerTaskFrom != "" {
		//表示不是第一次生成Roller任务，需要使用主任务的RollerTaskFrom作为开头
		taskCode = mainTask.RollerTaskFrom
	} else {
		//表示是第一次生成Roller任务
		taskCode = rollerBody.TaskType + strconv.Itoa(int(rollerBody.Floor)) + rollerBody.RollerID + utils.GenerateRandomID(8)
	}

	var loadType int
	if rollerBody.TaskType == global.Feeding {
		loadType = utils.Load
	} else if rollerBody.TaskType == global.UnFeeding || rollerBody.TaskType == global.TestNgTaskDown {
		loadType = utils.UnLoad
	}

	// lifter左边=1，buffer右边=2
	var nextStationType string
	var paramList []GenRollerTaskRequestParam
	if mainTask.Caller == global.Buffer {
		utils.LeftInput = 2
		nextStationType = "02"
	} else if mainTask.Caller == global.Lifter {
		utils.LeftInput = 1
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
			Direction:       strconv.Itoa(utils.LeftInput), // todo 根据上下料类型，来判断左还是右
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

	rollerIP, err := basedao.NewRollerDao().GetRollerIPByRollerID(rollerBody.RollerID)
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

	//不管请求成功与否,更新MainTask表中的RollerTaskFrom字段，都要在得到响应之后在更新，没有值则说明请求失败，没有响应;有值则说明，请求成功，子任务已生成. 如果后面由于其他子任务生成失败，导致这里重复生成的时候，就会根据RollerTaskFrom字段来判断是否已经生成过子任务了
	if mainTask.RollerTaskFrom == "" {
		mainTask.RollerTaskFrom = taskCode
		err = taskdao.NewMaintaskdao().UpdateMainTaskTODB(mainTask)
		if err != nil {
			log.Logger.Errorf("Update MainTask RcsUUID | Error: %s\n", err.Error())
		}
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
