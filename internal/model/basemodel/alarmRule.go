package basemodel

import "time"

type AlarmRule struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	DeviceType  string    `json:"deviceType" gorm:"uniqueIndex:idx_alarm_rule_location,priority:1"`
	RegisterKey string    `json:"registerKey" gorm:"uniqueIndex:idx_alarm_rule_location,priority:2"`
	BitNo       uint8     `json:"bitNo" gorm:"uniqueIndex:idx_alarm_rule_location,priority:3"`
	Level       string    `json:"level"`
	AlarmCode   string    `json:"alarmCode"`
	AlarmInfo   string    `json:"alarmInfo"`
	Solution    string    `json:"solution"`
	Enabled     bool      `json:"enabled" gorm:"default:true"`
	CreateTime  time.Time `json:"createTime"`
	UpdateTime  time.Time `json:"updateTime"`
}
