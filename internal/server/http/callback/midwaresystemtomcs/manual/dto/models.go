package dto

type TaskNextStationChangeDTO struct {
	ReqCode         string `json:"reqCode"`
	ReqTime         string `json:"reqTime"`
	DeviceType      string `json:"deviceType"`
	DeviceID        string `json:"deviceId"`
	Floor           string `json:"floor"`
	NextStationType string `json:"nextStationType"`
	MaterialType    string `json:"materialType"`
}

type TaskRecoverDTO struct {
	ReqCode    string `json:"reqCode"`
	ReqTime    string `json:"reqTime"`
	DeviceType string `json:"deviceType"`
	DeviceID   string `json:"deviceId"`
	UpperFloor struct {
		LoadType      string `json:"loadType"`
		TaskCode      string `json:"taskCode"`
		TaskStatus    string `json:"taskStatus"`
		ProductStatus string `json:"productStatus"`
	} `json:"upperFloor"`
	LowerFloor struct {
		LoadType      string `json:"loadType"`
		TaskCode      string `json:"taskCode"`
		TaskStatus    string `json:"taskStatus"`
		ProductStatus string `json:"productStatus"`
	} `json:"lowerFloor"`
}
