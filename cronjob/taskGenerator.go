package cronjob

import (
	"pod2/db/dao/basedao"
	"pod2/log"
	"pod2/service/taskhandler"
	"time"
)

// TaskGenerator TODO 定时遍历所有情景，为情景中所有的设备生成任务
func TaskGenerator() {
	for {
		allDevice, err := basedao.NewDeviceDao().GetAllDevice()
		if err != nil {
			log.Logger.Errorf("GetAllDevice Error: %v \n", err)
		}

		for _, device := range allDevice {
			taskhandler.GenMainTask(device) //生成任务。改为串行。不然会生成重复任务
		}

		time.Sleep(time.Millisecond * 200)
	}
}
