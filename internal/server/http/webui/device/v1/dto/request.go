package dto

type UpdateFALocationRequest struct {
	ReqCode    string `json:"reqCode"`
	ReqTime    string `json:"reqTime"`
	FAType     string `json:"FAType"`
	FALocation string `json:"FALocation"`
}

type UpdateBufferIPOrLocationRequest struct {
	ReqCode     string `json:"reqCode"`
	ReqTime     string `json:"reqTime"`
	MachineName string `json:"machineName"`
	IP          string `json:"ip"`
	AddressType string `json:"addressType"`
	Location    string `json:"location"`
}

type UpdateBufferListRequest struct {
	ReqCode      string `json:"reqCode"`
	ReqTime      string `json:"reqTime"`
	MachineName  string `json:"machineName"`
	EnableStatus string `json:"enableStatus"`
}

type UpdateLifterIPAndLocationRequest struct {
	ReqCode     string `json:"reqCode"`
	ReqTime     string `json:"reqTime"`
	MachineName string `json:"machineName"`
	IP          string `json:"ip"`
	Location    string `json:"location"`
}

type UpdateLifterListRequest struct {
	ReqCode      string `json:"reqCode"`
	ReqTime      string `json:"reqTime"`
	MachineName  string `json:"machineName"`
	EnableStatus string `json:"enableStatus"`
}

type UpdateRollerIPRequest struct {
	ReqCode     string `json:"reqCode"`
	ReqTime     string `json:"reqTime"`
	MachineName string `json:"machineName"`
	IP          string `json:"ip"`
	StressType  string `json:"stressType"`
	Location    string `json:"location"`
}

type UpdateRollerLimitRequest struct {
	ReqCode       string `json:"reqCode"`
	ReqTime       string `json:"reqTime"`
	BufferVulcan  string `json:"bufferVulcan"`
	BufferUmbriel string `json:"bufferUmbriel"`
	LifterVulcan  string `json:"lifterVulcan"`
	LifterUmbriel string `json:"lifterUmbriel"`
}

type UpdateRollerListRequest struct {
	ReqCode      string `json:"reqCode"`
	ReqTime      string `json:"reqTime"`
	RollerID     string `json:"rollerId"`
	EnableStatus string `json:"enableStatus"`
}

type UpdateRollerLocationRequest struct {
	ReqCode     string `json:"reqCode"`
	ReqTime     string `json:"reqTime"`
	MachineName string `json:"machineName"`
	StressType  string `json:"stressType"`
	Location    string `json:"location"`
}

type UpdateRollerProductTypeRequest struct {
	ReqCode      string `json:"reqCode"`
	ReqTime      string `json:"reqTime"`
	RollerID     string `json:"rollerId"`
	MaterialType string `json:"materialType"`
}
