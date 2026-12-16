package basemodel

import (
	"time"

	"gorm.io/gorm"
)

type TimeLimit struct {
	ID                           uint           `json:"id" gorm:"primaryKey"` // 唯一标识符
	TimeLimitForAgvMoving        string         `json:"timeLimitForAgvMoving"`
	TimeLimitForDocking          string         `json:"timeLimitForDocking"`
	TimeLimitForRawAndDispatched string         `json:"timeLimitForRawAndDispatched"`
	TimeLimitForAGVRecover       string         `json:"timeLimitForAGVRecover"`
	CreateTime                   time.Time      `json:"createTime" gorm:"column:create_time;default:current_timestamp"`                             // 创建时间
	UpdateTime                   time.Time      `json:"updateTime" gorm:"column:update_time;default:current_timestamp on update current_timestamp"` // 更新时间
	DeletedTime                  gorm.DeletedAt `json:"deletedTime" bson:"deletedTime"`                                                             // 删除时间（软删除）
}
