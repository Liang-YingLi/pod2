package cronjob

import (
	"time"

	podmetrics "pod2/internal/pkg/metrics"
	"pod2/log"
)

// TaskGenerator TODO 定时遍历所有情景，为情景中所有的设备生成任务
func (svc *Service) TaskGenerator() {
	for {
		start := time.Now()
		success := true
		allDevice, err := svc.deviceRepo.GetAllDevice()
		if err != nil {
			success = false
			log.Logger.Errorf("GetAllDevice Error: %v \n", err)
		}

		for _, device := range allDevice {
			svc.taskHandler.GenMainTask(device) //生成任务。改为串行。不然会生成重复任务
		}

		podmetrics.ObserveJob("TaskGenerator", start, success)
		time.Sleep(time.Millisecond * 200)
	}
}
