package vo

type ActiveAlarmVo struct {
	DeviceType  string `json:"deviceType"`
	DeviceID    string `json:"deviceId"`
	RegisterKey string `json:"registerKey"`
	BitNo       uint8  `json:"bitNo"`
	AlarmCode   string `json:"alarmCode"`
	AlarmInfo   string `json:"alarmInfo"`
	Solution    string `json:"solution"`
	Level       string `json:"level"`
}
