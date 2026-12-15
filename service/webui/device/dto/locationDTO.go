package dto

type LocationDTO struct {
	ReqCode     string `json:"reqCode"`
	ReqTime     string `json:"reqTime"`
	MachineName string `json:"machineName"`
	StressType  string `json:"stressType"`
	Location    string `json:"location"`
}
