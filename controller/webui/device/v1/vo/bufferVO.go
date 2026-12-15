package vo

type BufferVO struct {
	MachineName    string `json:"machineName"`
	AgvMode        string `json:"agvMode"`
	IP             string `json:"ip"`
	MidwareRunning string `json:"midwareRunning"`

	EnableStatus string `json:"enableStatus"`
	//Activate string `json:"activate"` //yes or no

	UpperLeftRequestForInput   string `json:"upperLeftRequestForInput"`
	LowerLeftRequestForInput   string `json:"lowerLeftRequestForInput"`
	UpperRightRequestForOutput string `json:"upperRightRequestForOutput"`
	LowerRightRequestForOutput string `json:"lowerRightRequestForOutput"`
	//UpperLeftInputLocked   string `json:"upperLeftInputLocked"`
	//UpperRightOutputLocked string `json:"upperRightOutputLocked"`
	//LowerLeftInputLocked   string `json:"lowerLeftInputLocked"`
	//LowerRightOuputLocked  string `json:"lowerRightOuputLocked"`

	PlcNetStatus          string `json:"plcNetStatus"` //删除
	ProductType           string `json:"productType"`
	LoadPortAddressCode   string `json:"loadPortAddressCode"`
	UnLoadPortAddressCode string `json:"unLoadPortAddressCode"`
	FAUnLoadAddressCode   string `json:"fAUnloadLocation"`
}
