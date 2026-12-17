package basemodel

import "time"

type AlarmRecord struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	DeviceType  string    `json:"deviceType" gorm:"index:idx_alarm_record_device_time,priority:1;index:idx_alarm_record_code_time,priority:1"`
	DeviceID    string    `json:"deviceId" gorm:"index:idx_alarm_record_device_time,priority:2"`
	RegisterKey string    `json:"registerKey"`
	BitNo       uint8     `json:"bitNo"`
	RuleID      uint      `json:"ruleId"`
	AlarmCode   string    `json:"alarmCode" gorm:"index:idx_alarm_record_code_time,priority:2"`
	AlarmInfo   string    `json:"alarmInfo"`
	Solution    string    `json:"solution"`
	Level       string    `json:"level"`
	RawValue    uint16    `json:"rawValue"`
	CreateTime  time.Time `json:"createTime" gorm:"index:idx_alarm_record_device_time,priority:3;index:idx_alarm_record_code_time,priority:3;not null"`
}
