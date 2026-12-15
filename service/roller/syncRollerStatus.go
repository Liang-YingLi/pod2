package roller

import (
	"encoding/json"
	"errors"
	"fmt"
	"pod2/db/dao/basedao"
	"pod2/db/dao/taskdao"
	"pod2/global"
	"pod2/utils"
)

/*type QueryRollerStatusResponse struct {
	Code    string     `json:"code" bson:"code"`
	Data    StatusData `json:"data" bson:"data"`
	Message string     `json:"message" bson:"message"`
	ReqCode string     `json:"reqCode" bson:"reqCode"`
}
type StatusData struct {
	RollerID   string  `json:"RollerID " bson:"RollerID "`
	RollerType string  `json:"rollerType" bson:"rollerType"`
	UpperFloor    int8    `json:"battery" bson:"battery"`
	RobotIP    string  `json:"robotIp" bson:"robotIp"`
	PosX       float32 `json:"posX " bson:"posX "`
	PosY       float32 `json:"posY" bson:"posY"`
	MapCode    string  `json:"mapCode" bson:"mapCode"`
	Speed      string  `json:"speed" bson:"speed"`
	Status     int8    `json:"status" bson:"status"`
	ExclType   string  `json:"exclType" bson:"exclType"`
	Stop       string  `json:"stop" bson:"stop"`
}*/

type QueryRollerStatusResponseTemp struct {
	ReqCode string `json:"reqCode" bson:"reqCode"`
	Code    string `json:"code" bson:"code"`
	Message string `json:"message" bson:"message"`
}

// TODO 暂时考虑的是MCS只做请求转发，然后由Roller接受到请求后，查到信息后请求给MCS？？？

// SyncRollerStatus  TODO 同步Roller状态
func SyncRollerStatus() error {
	//allRollerIP, err := basedao.NewRollerDao().GetAllRollerIP()

	waitingWorker, _ := taskdao.NewWorkerDao().GetAllWaitingWorker()
	for _, worker := range waitingWorker {
		var vehiclesIP string   // 载具IP地址
		var vehiclesPort string //TODO 暂时是RollerPort，后面会根据不同载具的类型，可能需要确定各自的端口(可以考虑增加 IP端口 字段？)
		//判断载具类型
		switch worker.VehiclesType {
		case global.Roller:
			vehicles, _ := basedao.NewRollerDao().GetRollerByRollerID(worker.VehiclesID)
			vehiclesIP = vehicles.RollerIP
			vehiclesPort = utils.RollerPort
		}

		url := fmt.Sprintf(" http://%s:%s/api/v1/roller/queryRollerStatus", vehiclesIP, vehiclesPort)
		payload := map[string]interface{}{
			"reqCode": utils.GenReqCode(),
		}
		body, err := utils.SendPost(7, url, payload)
		if err != nil {
			return err
		}

		var response QueryRollerStatusResponseTemp
		err = json.Unmarshal(body, &response)
		if err != nil {
			return err
		}
		if response.Code != "0" {
			return errors.New(response.Message)
		}

		//得到响应后啥也不做，准备发送下一个请求
	}
	return nil
}
