package dto

type AutoTaskAbortDTO struct {
	ReqCode    string `json:"reqCode"`
	ReqTime    string `json:"reqTime"`
	DeviceType string `json:"deviceType"`
	DeviceID   string `json:"deviceId"`
	Param      struct {
		TaskCode      string `json:"taskCode"`
		AutoTaskAbort string `json:"autoTaskAbort"`
	} `json:"param"`
}
