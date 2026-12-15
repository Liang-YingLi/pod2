package vo

type LifterVO struct {
	MachineName string `json:"machineName"`
	AgvMode     string `json:"agvMode"`
	IP          string `json:"ip"`

	//Activate string `json:"activate"` //yes or no
	EnableStatus string `json:"enableStatus"`

	MidwareRunning   string `json:"midwareRunning"`
	RequestForInput  string `json:"requestForInput"`
	RequestForOutput string `json:"requestForOutput"`
	//新增
	PlcNetStatus string `json:"plcNetStatus"` //删除
	ProductType  string `json:"productType"`
	AddressCode  string `json:"addressCode"`
	//Position     string `json:"position"`//换成这个
}
