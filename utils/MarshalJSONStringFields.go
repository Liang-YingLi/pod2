package utils

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// MarshalJSONStringFields 自动将非字符串类型的字段转换为字符串类型进行 JSON 编码
func MarshalJSONStringFields(v interface{}) ([]byte, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("MarshalJSONStringFields: input is not a struct")
	}

	type Alias interface{}
	tmp := struct {
		Alias
	}{
		Alias: v.(Alias),
	}

	tmpRV := reflect.ValueOf(tmp)
	resultMap := make(map[string]interface{})

	for i := 0; i < tmpRV.NumField(); i++ {
		fieldName := tmpRV.Type().Field(i).Name
		fieldValue := rv.FieldByName(fieldName).Interface()

		// 判断字段值的类型，如果是非字符串类型，则转换为字符串类型
		if _, ok := fieldValue.(string); !ok {
			fieldValue = fmt.Sprintf("%v", fieldValue)
		}

		resultMap[fieldName] = fieldValue
	}

	return json.Marshal(resultMap)
}

// 示例:
// Person 结构体
// type Person struct {
// 	Name  string `json:"name"`
// 	Age   int    `json:"age"`
// 	Email string `json:"email"`
// }

// func main() {
// 	// 创建一个 Person 实例
// 	person := Person{
// 		Name:  "Alice",
// 		Age:   30,
// 		Email: "alice@example.com",
// 	}

// 	// 将结构体转换为 JSON 字符串
// 	jsonData, err := MarshalJSONStringFields(person)
// 	if err != nil {
// 		fmt.Println("转换为 JSON 失败:", err)
// 		return
// 	}

// 	// 打印 JSON 字符串
// 	fmt.Println(string(jsonData))
// }
