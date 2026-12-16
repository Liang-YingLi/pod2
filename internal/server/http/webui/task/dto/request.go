package dto

type GetMainTaskListRequest struct {
	TaskID string
	AgvID  string
}

type ResetMainTaskRequest struct {
	ReqCode    string `json:"reqCode"`
	ReqTime    string `json:"reqTime"`
	MainTaskID string `json:"mainTaskID"`
}

type UpdateTimeLimitRequest struct {
	ReqCode   string `json:"reqCode"`
	ReqTime   string `json:"reqTime"`
	LimitType string `json:"limitType"`
	LimitTime string `json:"limitTime"`
}
