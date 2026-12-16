package basemodel

import (
	"time"

	"gorm.io/gorm"
)

type AlarmInfo struct {
	ID          uint           `json:"id" gorm:"primaryKey"` // 唯一标识符
	AlarmCode   string         `json:"alarmCode"`            // 报警码
	AlarmType   string         `json:"alarmType"`            // 报警类型
	AlarmInfo   string         `json:"alarmInfo"`            // 报警信息描述
	Solution    string         `json:"solution"`
	DeviceType  string         `json:"deviceType"`                                                                                 // 设备类型
	CreateTime  time.Time      `json:"createTime" gorm:"column:create_time;default:current_timestamp"`                             // 创建时间
	UpdateTime  time.Time      `json:"updateTime" gorm:"column:update_time;default:current_timestamp on update current_timestamp"` // 更新时间
	DeletedTime gorm.DeletedAt `json:"deletedTime" bson:"deletedTime"`                                                             // 删除时间（软删除）
}
