package dto

type AgvCallbackParams struct {
	AreaCode            string  `json:"areaCode" bson:"areaCode"`
	BerthCode           string  `json:"berthCode" bson:"berthCode"`
	CallCode            string  `json:"callCode" bson:"callCode"`
	CallTyp             string  `json:"callTyp" bson:"callTyp"`
	ClientCode          string  `json:"clientCode" bson:"clientCode"`
	CooX                float32 `json:"cooX" bson:"cooX"`
	CooY                float32 `json:"cooY" bson:"cooY"`
	CtnrCode            string  `json:"ctnrCode" bson:"ctnrCode"`
	CtnrTyp             string  `json:"ctnrTyp" bson:"ctnrTyp"`
	CurrentCallCode     string  `json:"currentCallCode" bson:"currentCallCode"`
	CurrentPositionCode string  `json:"currentPositionCode" bson:"currentPositionCode"`
	Data                string  `json:"data" bson:"data"`
	IndBind             string  `json:"indBind" bson:"indBind"`
	MapCode             string  `json:"mapCode" bson:"mapCode"`
	MapDataCode         string  `json:"mapDataCode" bson:"mapDataCode"`
	MapShortName        string  `json:"mapShortName" bson:"mapShortName"`
	MaterialLot         string  `json:"materialLot" bson:"materialLot"`
	Method              string  `json:"method" bson:"method"`
	OrgCode             string  `json:"orgCode" bson:"orgCode"`
	PodCode             string  `json:"podCode" bson:"podCode"`
	PodDir              string  `json:"podDir" bson:"podDir"`
	PodNum              string  `json:"podNum" bson:"podNum"`
	PodTyp              string  `json:"podTyp" bson:"podTyp"`
	ReqCode             string  `json:"reqCode" bson:"reqCode"`
	ReqTime             string  `json:"reqTime" bson:"reqTime"`
	RobotCode           string  `json:"robotCode" bson:"robotCode"`
	StgBinCode          string  `json:"stgBinCode" bson:"stgBinCode"`
	TaskCode            string  `json:"taskCode" bson:"taskCode"`
	TaskTyp             string  `json:"taskTyp" bson:"taskTyp"`
	TokenCode           string  `json:"tokenCode" bson:"tokenCode"`
	Username            string  `json:"username" bson:"username"`
	WbCode              string  `json:"wbCode" bson:"wbCode"`
}
