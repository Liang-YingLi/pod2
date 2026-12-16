package dto

import "pod2/internal/model/basemodel"

type DeviceAutoOnlineDTO struct {
	ReqCode        string `json:"reqCode"`
	ReqTime        string `json:"reqTime"`
	DeviceType     string `json:"deviceType"`
	DeviceID       string `json:"deviceId"`
	ReadAutoOnline string `json:"readAutoOnline"`
}

type DeviceCallRequestDTO struct {
	ReqCode    string      `json:"reqCode"`
	ReqTime    string      `json:"reqTime"`
	DeviceType string      `json:"deviceType"`
	DeviceID   string      `json:"deviceId"`
	Param      interface{} `json:"param"`
}

type DeviceHeartbeatDTO struct {
	ReqCode        string `json:"reqCode"`
	ReqTime        string `json:"reqTime"`
	DeviceType     string `json:"deviceType"`
	DeviceID       string `json:"deviceId"`
	ReadAliveCount string `json:"readAliveCount"`
}

type DeviceStatusChangeDTO struct {
	ReqCode    string                 `json:"reqCode"`
	ReqTime    string                 `json:"reqTime"`
	DeviceType string                 `json:"deviceType"`
	DeviceID   string                 `json:"deviceId"`
	Param      map[string]interface{} `json:"param"`
}

type ReadAliveCount struct {
	ReadAliveCount string `json:"readAliveCount"`
}

type DeviceTaskCallbackDTO struct {
	ReqCode    string                 `json:"reqCode"`
	ReqTime    string                 `json:"reqTime"`
	DeviceType string                 `json:"deviceType"`
	DeviceID   string                 `json:"deviceId"`
	Param      map[string]interface{} `json:"param"`
}

type RollerTaskCallbackDTO struct {
	Floor         string `json:"floor"`
	LoadType      string `json:"loadType"`
	TaskCode      string `json:"taskCode"`
	TaskStatus    string `json:"taskStatus"`
	ProductStatus string `json:"productStatus"`
}

type BufferTaskCallbackDTO struct {
	TaskCode   string `json:"taskCode"`
	PortID     string `json:"portId"`
	Floor      string `json:"floor"`
	AgvID      string `json:"agvId"`
	TaskStatus string `json:"taskStatus"`
}

type LifterTaskCallbackDTO struct {
	TaskCode   string `json:"taskCode"`
	TaskStatus string `json:"taskStatus"`
}

type ResponseData struct {
	TaskStatus string `json:"taskStatus"`
}

type DeviceWarningAlarmDTO struct {
	ReqCode    string                 `json:"reqCode"`
	ReqTime    string                 `json:"reqTime"`
	DeviceType string                 `json:"deviceType"`
	DeviceID   string                 `json:"deviceId"`
	Param      map[string]interface{} `json:"param"`
}

type LeaveRepairAreaDTO struct {
	ReqCode           string             `json:"reqCode"`
	ReqTime           string             `json:"reqTime"`
	DeviceType        string             `json:"deviceType"`
	DeviceID          string             `json:"deviceId"`
	ReadProductStatus basemodel.FloorNum `json:"readProductStatus"`
}

type MaterialTypeSelectionDTO struct {
	ReqCode      string `json:"reqCode"`
	ReqTime      string `json:"reqTime"`
	DeviceID     string `json:"deviceId"`
	MaterialType string `json:"materialType"`
}

type MidwareHeartbeatDTO struct {
	ReqCode    string `json:"reqCode"`
	ReqTime    string `json:"reqTime"`
	DeviceType string `json:"deviceType"`
	DeviceID   string `json:"deviceId"`
}
