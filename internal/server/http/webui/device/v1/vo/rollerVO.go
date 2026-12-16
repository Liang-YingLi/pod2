package vo

type RollerVO struct {
	RollerID              string `json:"rollerId"`
	BindAgv               string `json:"bindAgv"`
	IPMachine             string `json:"ip"`
	RollerStatus          string `json:"rollerStatus"`
	MaterialType          string `json:"materialType"`
	UpperStatus           string `json:"upperFloorStatus"`
	LowerStatus           string `json:"lowerFloorStatus"`
	UpperFloorProductType string `json:"upperFloorProductType"`
	LowerFloorProductType string `json:"lowerFloorProductType"`
	EnableStatus          string `json:"enableStatus"`
	StandByPointArea1     string `json:"standByPointArea1"`
	StandByPointArea2     string `json:"standByPointArea2"`
	StandByPointArea3     string `json:"standByPointArea3"`
}
