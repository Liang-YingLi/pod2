package cronjob

// DisconnectError 滚筒掉线异常处理
func (svc *Service) DisconnectError() {
	go svc.taskHandler.MonitorHeartbeat()       //监控MidwareHeartbeat
	go svc.taskHandler.MonitorDeviceHeartbeat() //监控DeviceHeartbeat
}
