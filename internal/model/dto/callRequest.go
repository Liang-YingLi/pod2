package dto

import "pod2/internal/model/commonmodel"

type DeviceCallRequestDTO struct {
	ReqCode    string               `json:"reqCode"`
	ReqTime    string               `json:"reqTime"`
	DeviceType string               `json:"deviceType"`
	DeviceID   string               `json:"deviceId"`
	Info       commonmodel.CallList `json:"info"`
}

type ManualTaskCallbackDTO struct {
	ReqCode    string `json:"reqCode"`
	ReqTime    string `json:"reqTime"`
	MainTaskID string `json:"mainTaskId"` //主任ID
	TaskStatus string `json:"taskStatus"` //当前状态：修复中（人工拿下物料），修复完成
}
