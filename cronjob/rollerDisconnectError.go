package cronjob

import (
	"pod2/service/taskhandler"
)

// DisconnectError 滚筒掉线异常处理
func DisconnectError() {
	go taskhandler.MonitorHeartbeat()       //监控MidwareHeartbeat
	go taskhandler.MonitorDeviceHeartbeat() //监控DeviceHeartbeat
}
