package commonmodel

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
)

type Call struct {
	PortID string `json:"portId"` // 哪个料口？
	// IsCall   string `json:"isCall"`   // 是否呼叫？
	LoadType string `json:"loadType"` // 1：下料(出料)、2：上料(入料)
	Floors   Floors `json:"floors"`   // 哪一层？是什么类型的料？
}

type CallList []Call

// Scan 是将数据库中拿出来的数据解析成自定义的数据类型
func (c *CallList) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal CallList value:", value))
	}
	err := json.Unmarshal(bytes, c)
	return err
}

// Value 将自定义的数据类型存入数据库时进行处理
func (c CallList) Value() (driver.Value, error) {
	str, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	return string(str), nil
}

type BufferFloors []FloorStatus

// 那一层是什么物料
type BufferFloorStatus struct {
	Floor    string `json:"floor"`    // 哪一层
	TaskCall string `json:"taskCall"` // 物料的任务类型
	//MaterialType string `json:"materialType"` // 物料类型
}

// buffer更新的料口每层的物料状态/类型
type Floors []FloorStatus

// 那一层是什么物料
type FloorStatus struct {
	Floor        string `json:"floor"`        // 哪一层
	TaskCall     string `json:"taskCall"`     // 物料的任务类型
	MaterialType string `json:"materialType"` // 物料类型
}

func (f *Floors) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal Floors value:", value))
	}
	err := json.Unmarshal(bytes, f)
	return err
}

// Value 将自定义的数据类型存入数据库时进行处理
func (f Floors) Value() (driver.Value, error) {
	str, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}
	return string(str), nil
}

// getFieldValue 返回对象的特定字段的值，这里使用了反射
func (p FloorStatus) getFieldValue(field string) interface{} {
	switch field {
	case p.Floor:
		return p.Floor
	case p.TaskCall:
		return p.TaskCall
	default:
		return nil
	}
}

// FindIntersection 根据指定字段求交集
func FindIntersection(arr1, arr2 Floors, field string) Floors {
	set := make(map[interface{}]bool) // 使用 map 实现集合
	var result Floors

	// 遍历第一个数组，将字段的值存储在集合中
	for _, obj := range arr1 {
		set[obj.getFieldValue(field)] = true
	}

	// 遍历第二个数组，检查每个对象的字段是否在集合中存在
	for _, obj := range arr2 {
		if set[obj.getFieldValue(field)] {
			result = append(result, obj)
		}
	}

	return result
}
