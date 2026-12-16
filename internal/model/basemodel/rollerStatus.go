package basemodel

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"gorm.io/gorm"
)

type RollerStatus struct {
	ID         uint   `json:"id" gorm:"primaryKey"`
	DeviceID   string `json:"deviceId"`
	DeviceType string `json:"deviceType"`

	WriteMidwareVersion  string `json:"writeMidwareVersion"`
	WriteAliveCount      string `json:"writeAliveCount"`
	WriteWarningCode1    string `json:"writeWarningCode1"`
	WriteAlarmCode1      string `json:"writeAlarmCode1"`
	WriteManualOperation string `json:"writeManualOperation"`
	WriteAutoOnline      string `json:"writeAutoOnline"`

	WriteTaskStatus         FloorNum `json:"writeTaskStatus"`
	WriteMaterialType       FloorNum `json:"writeMaterialType"`
	WriteOperationDirection FloorNum `json:"writeOperationDirection"`
	WriterLoadType          FloorNum `json:"writerLoadType"`
	WriteTaskCode           FloorNum `json:"writeTaskCode"`
	WriteNextStationType    FloorNum `json:"writeNextStationType"`
	WriteNextStation        FloorNum `json:"writeNextStation"`
	WriteTaskTrigger        FloorNum `json:"writeTaskTrigger"`
	WriteAgvArrived         FloorNum `json:"writeAgvArrived"`
	WriteTaskResult         FloorNum `json:"writeTaskResult"`
	WriteMcsTaskCancel      FloorNum `json:"writeMcsTaskCancel"`

	ReadDeviceVersion   string `json:"readDeviceVersion"`
	ReadAliveCount      string `json:"readAliveCount"`
	ReadUsableStatus    string `json:"readUsableStatus"`
	ReadWarningCode1    string `json:"readWarningCode1"`
	ReadWarningCode2    string `json:"readWarningCode2"`
	ReadAlarmCode1      string `json:"readAlarmCode1"`
	ReadAlarmCode2      string `json:"readAlarmCode2"`
	ReadDeviceReset     string `json:"readDeviceReset"`
	ReadManualOperation string `json:"readManualOperation"`
	ReadAutoOnline      string `json:"readAutoOnline"`

	ReadProductStatus              FloorNum `json:"readProductStatus"`
	ReadProductStatusManualConfirm FloorNum `json:"readProductStatusManualConfirm"`
	ReadNextStationManualConfirm   FloorNum `json:"readNextStationManualConfirm"`
	ReadTaskStatus                 FloorNum `json:"readTaskStatus"`
	ReadTaskTrigger                FloorNum `json:"readTaskTrigger"`
	ReadTaskResult                 FloorNum `json:"readTaskResult"`
	ReadMcsTaskCancel              FloorNum `json:"readMcsTaskCancel"`

	CreateTime  time.Time      `json:"createTime" gorm:"not null"`
	UpdateTime  time.Time      `json:"updateTime"`
	DeletedTime gorm.DeletedAt `json:"deletedTime"`
}

type FloorNum struct {
	UpperFloor string `json:"upperFloor"`
	LowerFloor string `json:"LowerFloor"`
}

// Scan 是将数据库中拿出来的数据解析成自定义的数据类型
func (fn *FloorNum) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal FloorNum value:", value))
	}
	err := json.Unmarshal(bytes, fn)
	return err
}

// Value 将自定义的数据类型存入数据库时进行处理
func (fn FloorNum) Value() (driver.Value, error) {
	str, err := json.Marshal(fn)
	if err != nil {
		return nil, err
	}
	return string(str), nil
}
