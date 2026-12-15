package basemodel

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Buffer struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	BufferID         string         `json:"bufferId"`                                //设备名称 ex: buffer+001
	BufferIP         string         `json:"bufferIp"`                                //设备IP ex:192.168.3.100
	MidWareNetStatus int8           `json:"midWareNetStatus"`                        //设备是否掉线 2:掉线 1:正常
	PlcNetStatus     int8           `json:"plcNetStatus"`                            //PLC掉线 1:PLC无掉线 2:PLC掉线
	UsableStatus     int8           `json:"usableStatus"`                            // 1:可用 2:不可用
	EnableStatus     int8           `json:"enableStatus"`                            //设备是否启用状态。前端控制。1：启用、-1：禁用
	PortList         pq.StringArray `json:"portList" gorm:"type:varchar(255)"`       //所拥有料口列表(需要吗?)
	LoadPortList     pq.StringArray `json:"loadPortList" gorm:"type:varchar(255)"`   //上料口列表
	UnloadPortList   pq.StringArray `json:"unloadPortList" gorm:"type:varchar(255)"` //下料口列表
	CreateTime       time.Time      `json:"createTime" gorm:"not null"`
	UpdateTime       time.Time      `json:"updateTime"`
	DeletedTime      gorm.DeletedAt `json:"deletedTime"`
}

type CallType struct {
	PortID string `json:"portId"` //呼叫任务的料口ID
	Type   string `json:"type"`   // 料口的任务类型（或料口类型 Load/Unload等）
}

type SliceStr []string

func (t *SliceStr) Scan(value interface{}) error {
	bytesValue, _ := value.([]byte)
	return json.Unmarshal(bytesValue, t)
}

func (t SliceStr) Value() (driver.Value, error) {
	return json.Marshal(t)
}

type CallTypeList []CallType

// Scan 是将数据库中拿出来的数据解析成自定义的数据类型
func (c *CallTypeList) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal CallTypeList value:", value))
	}
	err := json.Unmarshal(bytes, c)
	return err
}

// Value 将自定义的数据类型存入数据库时进行处理
func (c CallTypeList) Value() (driver.Value, error) {
	str, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	return string(str), nil
}
