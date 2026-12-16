package dto

type UpdateFALocationRequest struct {
	FAType     string `json:"FAType"`
	FALocation string `json:"FALocation"`
}

type UpdateBufferIPOrLocationRequest struct {
	MachineName string `json:"machineName"`
	IP          string `json:"ip"`
	AddressType string `json:"addressType"`
	Location    string `json:"location"`
}

type UpdateBufferListRequest struct {
	MachineName  string `json:"machineName"`
	EnableStatus string `json:"enableStatus"`
}

type UpdateLifterIPAndLocationRequest struct {
	MachineName string `json:"machineName"`
	IP          string `json:"ip"`
	Location    string `json:"location"`
}

type UpdateLifterListRequest struct {
	MachineName  string `json:"machineName"`
	EnableStatus string `json:"enableStatus"`
}

type UpdateRollerIPRequest struct {
	MachineName string `json:"machineName"`
	IP          string `json:"ip"`
	StressType  string `json:"stressType"`
	Location    string `json:"location"`
}

type UpdateRollerLimitRequest struct {
	BufferVulcan  string `json:"bufferVulcan"`
	BufferUmbriel string `json:"bufferUmbriel"`
	LifterVulcan  string `json:"lifterVulcan"`
	LifterUmbriel string `json:"lifterUmbriel"`
}

type UpdateRollerListRequest struct {
	RollerID     string `json:"rollerId"`
	EnableStatus string `json:"enableStatus"`
}

type UpdateRollerLocationRequest struct {
	MachineName string `json:"machineName"`
	StressType  string `json:"stressType"`
	Location    string `json:"location"`
}

type UpdateRollerProductTypeRequest struct {
	RollerID     string `json:"rollerId"`
	MaterialType string `json:"materialType"`
}
