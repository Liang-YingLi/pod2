package rcs

type QueryTaskStatusResponse struct {
	Code    string       `json:"code" bson:"code"`
	Data    []TaskStatus `json:"data" bson:"data"`
	Message string       `json:"message" bson:"message"`
	ReqCode string       `json:"reqCode" bson:"reqCode"`
}

type TaskStatus struct {
	TaskCode   string `json:"taskCode" bson:"taskCode"`
	TaskTyp    string `json:"taskTyp" bson:"taskTyp"`
	TaskStatus string `json:"taskStatus" bson:"taskStatus"`
	AgvCode    string `json:"agvCode" bson:"agvCode"`
}
