package vo

type AlarmVo struct {
	AlarmID    string `json:"alarmID"`
	DeviceType string `json:"deviceType"`
	DeviceID   string `json:"deviceId"`
	AlarmCode  string `json:"alarmCode"`
	AlarmType  string `json:"alarmType"`
	AlarmInfo  string `json:"alarmInfo"`
	Solution   string `json:"solution"`
	Level      string `json:"level"`
	CreateTime string `json:"createTime"`
}
