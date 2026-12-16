package basemodel

import (
	"time"

	"github.com/lib/pq"

	"gorm.io/gorm"
)

type Lifter struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	LifterID         string         `json:"lifterId"`                                //Lifter名称 ex: device001
	LifterIP         string         `json:"lifterIp"`                                //LifterIP ex:192.168.3.100
	MidWareNetStatus int8           `json:"midWareNetStatus"`                        //设备是否掉线 2:掉线 1:正常
	PlcNetStatus     int8           `json:"plcNetStatus"`                            //PLC掉线 1:PLC无掉线 2:PLC掉线
	UsableStatus     int8           `json:"usableStatus"`                            // 1:可用 2:不可用
	EnableStatus     int8           `json:"enableStatus"`                            //启用 禁用 1:启用 -1:禁用
	PortList         pq.StringArray `json:"portList" gorm:"type:varchar(255)"`       //所拥有料口列表
	LoadPortList     pq.StringArray `json:"loadPortList" gorm:"type:varchar(255)"`   //上料口list
	UnloadPortList   pq.StringArray `json:"unloadPortList" gorm:"type:varchar(255)"` //下料口list
	CreateTime       time.Time      `json:"createTime" gorm:"not null"`
	UpdateTime       time.Time      `json:"updateTime"`
	DeletedTime      gorm.DeletedAt `json:"deletedTime"`
}
