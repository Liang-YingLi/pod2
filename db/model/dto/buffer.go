package dto

type BufferGetDeviceInfoDTO struct {
	ReqCode string `json:"reqCode"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    struct {
		WriteAliveCount   string `json:"writeAliveCount"`
		WriteWarningCode1 string `json:"writeWarningCode1"`
		WriteAlarmCode1   string `json:"writeAlarmCode1"`
		WriteTaskStatus   struct {
			FG11 string `json:"FG11"`
			FG12 string `json:"FG12"`
			FD21 string `json:"FD21"`
			FD22 string `json:"FD22"`
		} `json:"writeTaskStatus"`
		WriteTaskCode struct {
			FG11 string `json:"FG11"`
			FG12 string `json:"FG12"`
			FD21 string `json:"FD21"`
			FD22 string `json:"FD22"`
		} `json:"writeTaskCode"`
		WriteAgvCode struct {
			FG11 string `json:"FG11"`
			FG12 string `json:"FG12"`
			FD21 string `json:"FD21"`
			FD22 string `json:"FD22"`
		} `json:"writeAgvCode"`
		WriteAgvArrived struct {
			FG11 string `json:"FG11"`
			FG12 string `json:"FG12"`
			FD21 string `json:"FD21"`
			FD22 string `json:"FD22"`
		} `json:"writeAgvArrived"`
		WriteMcsTaskCancel string `json:"writeMcsTaskCancel"`
		ReadAliveCount     string `json:"readAliveCount"`
		ReadUsableStatus   string `json:"readUsableStatus"`
		ReadWarningCode1   string `json:"readWarningCode1"`
		ReadWarningCode2   string `json:"readWarningCode2"`
		ReadAlarmCode1     string `json:"readAlarmCode1"`
		ReadAlarmCode2     string `json:"readAlarmCode2"`
		ReadTaskCall       struct {
			FG11 string `json:"FG11"`
			FG12 string `json:"FG12"`
			FD21 string `json:"FD21"`
			FD22 string `json:"FD22"`
		} `json:"readTaskCall"`
		ReadLoadType struct {
			FG11 string `json:"FG11"`
			FG12 string `json:"FG12"`
			FD21 string `json:"FD21"`
			FD22 string `json:"FD22"`
		} `json:"readLoadType"`
		ReadTaskStatus struct {
			FG11 string `json:"FG11"`
			FG12 string `json:"FG12"`
			FD21 string `json:"FD21"`
			FD22 string `json:"FD22"`
		} `json:"readTaskStatus"`
		ReadMcsTaskCancel string `json:"readMcsTaskCancel"`
	} `json:"data"`
}
