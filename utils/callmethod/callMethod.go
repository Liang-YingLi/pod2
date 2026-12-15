package callmethod

import (
	"fmt"
	"reflect"
)

// callmethod 调用结构体下方法
func CallMethod(instance interface{}, methodName string, params interface{}) ([]interface{}, error) {
	// 获取方法的反射值
	methodValue := reflect.ValueOf(instance).MethodByName(methodName)

	// 检查方法是否存在
	if !methodValue.IsValid() {
		return nil, fmt.Errorf("method not found: %s", methodName)
	}

	// 如果方法是通过指针接收者定义的，则获取指针类型的反射值
	if methodValue.Type().IsVariadic() {
		ptrValue := reflect.ValueOf(instance)
		methodValue = ptrValue.MethodByName(methodName)
	}

	//var params Params
	//err := json.Unmarshal([]byte(jsonData), &params)
	//if err != nil {
	//	fmt.Println("Failed to parse JSON:", err)
	//}

	// 构造方法的参数列表
	var methodArgs []reflect.Value
	methodArgs = append(methodArgs, reflect.ValueOf(params))
	//methodArgs := make([]reflect.Value, len(args))
	//for i, arg := range args {
	//	methodArgs[i] = reflect.ValueOf(arg)
	//}

	// 调用方法并获取返回值
	resultValues := methodValue.Call(methodArgs)

	// 如果方法没有返回值，则返回 nil
	if len(resultValues) == 0 {
		return nil, nil
	}

	// 将返回值转为 interface{} 类型并返回
	results := make([]interface{}, len(resultValues))
	for i, v := range resultValues {
		results[i] = v.Interface()
	}
	return results, nil
}
