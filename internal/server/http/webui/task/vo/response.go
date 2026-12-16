package vo

type TimeLimitResponse struct {
	TimeLimitForAgvMoving        string `json:"timeLimitForAgvMoving"`
	TimeLimitForDocking          string `json:"timeLimitForDocking"`
	TimeLimitForRawAndDispatched string `json:"timeLimitForRawAndDispatched"`
	TimeLimitForAGVRecover       string `json:"timeLimitForAGVRecover"`
}

type MainTaskVO struct {
	MainTaskID     string `json:"mainTaskID"`
	TaskStatus     string `json:"taskStatus"`
	CancelReason   string `json:"cancelReason"`
	TaskType       string `json:"taskType"`
	DeviceID       string `json:"deviceID"`
	PortID         string `json:"portID"`
	AgvID          string `json:"agvID"`
	RollerID       string `json:"rollerID"`
	Caller         string `json:"caller"`
	ExecuteFloors  string `json:"executeFloors"`
	RcsUUID        string `json:"rcsUUID"`
	RollerTaskFrom string `json:"rollerTaskFrom"`
	TcsTaskFrom    string `json:"tcsTaskFrom"`
	RcsStartTime   string `json:"rcsStartTime"`
	TaskContent    string `json:"taskContent"`
}
