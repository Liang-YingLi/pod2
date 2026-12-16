package dto

type GetMainTaskListRequest struct {
	TaskID string
	AgvID  string
}

type ResetMainTaskRequest struct {
	MainTaskID string `json:"mainTaskID"`
}

type UpdateTimeLimitRequest struct {
	LimitType string `json:"limitType"`
	LimitTime string `json:"limitTime"`
}
