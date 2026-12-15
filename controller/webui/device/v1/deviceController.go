package controller

import (
	"pod2/service/webui/device/service/v1"
)

type DeviceController struct {
	Service v1.Service
}

func NewDeviceController(service v1.Service) *DeviceController {
	return &DeviceController{service}
}
