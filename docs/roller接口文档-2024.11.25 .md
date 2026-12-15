## roller的概念 !!!

```
roller没有料口的概念，只有层数(或者说层数就是料口的概念？)：
		下层：upperFloor
		上层：lowerFloor
考虑以后用一个料口，两层的概念来做？
```





## ------------------------

## getDeviceInfo

### 请求参数

url：【GET】	/api/v1/midware/info/getDeviceInfo

```
reqCode: "20240629xxxxxx"
```



### 返回信息

```json
{
    "reqCode":  "",		// 发什么，回什么
    "code":     "0",	// 0：正常情况    ？：异常情况
    "message":  "success",	// success：正常情况    ？：异常情况
    "data":     {
        "writeMidwareVersion": "",
        "writeAliveCount" : "",
        "writeWarningCode1": "0000000000000000",
        "writeAlarmCode1": "0000000000000000",
        
        "writeTaskStatus": {	// MCS回复的值任务状态值写入这里
        	"upperFloor": "",
            "lowerFloor": "",
        }, 
        "writeMaterialType": {
            "upperFloor": "",
            "lowerFloor": "",
        },
        "writeOperationDirection": {
        	"upperFloor": "",
            "lowerFloor": "",
        },
        "writerLoadTpye": {
            "upperFloor": "",
            "lowerFloor": "",
        },
        "writeTaskCode": {
        	"upperFloor": "",
            "lowerFloor": "",
        },
        "writeNextStation": {
            "upperFloor": "",
            "lowerFloor": "",
        },
        "WriteTaskTrigger":	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        "writeAgvArrived": {
        	"upperFloor": "",
            "lowerFloor": "",
        },
        "WriteManualOperation":	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        "WriteMcsTaskCancel":	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        
        
        'readDeviceVersion': '',
        'readAliveCount': '',	
        'readUsableStatus': '1', 					// 1:可用、2:不可用
        'readWarningCode1': '0000000000000000', 
        'readWarningCode2': '0000000000000000', 
        'readAlarmCode1': '0000000000000000', 
        'readAlarmCode2': '0000000000000000',  
        'readAgvTaskLock': '',
		
       	'readProductStatus':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readProductStatusManualConfirm':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readNextStationManualConfirm':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readTaskStatus':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readTaskTrigger':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readTaskResult':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readManualOperation':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readMcsTaskCancel':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
    }
}
```



## ------------------------

## genDeviceTask 

### 请求参数

url：【POST】	/api/v1/midware/taskControl/genDeviceTask	

```json
{
    // 年月日+以时间戳为随机数种子的6位数(可以暂定用6位随机数)
    "reqCode": "20240417112467", 
    //年-月-日 时:分:秒.毫秒,到小数点后3位数
    "reqTime": "2007-04-12 17:12:56.333",
    
    // 伸缩字典
    "param": [
        {
            "direction": "1",		// 1: 左、2：右
            "floor": "1",			// 下层
            "loadType": "1",		// 1: 入(下料)、2：出(上料)
            "taskCode": "ASDFGasdfgASDFGasdfg",
            "nextStation": "02",	// 设备id
            "nextStationType": "1",	// 1是buffer、2是lifter
            "materialType": "1"	// 物料类型
        },
        {
            "direction": "1",
            "floor": "2",			// 上层
            "loadType": "1",
            "taskCode": "ASDFGasdfgASDFGasdfg",
            "nextStation": "01",
            "nextStationType": "1",	// 1是buffer、2是lifter
            "materialType": "1"	// 物料类型
        }
    ]
}

-----------
roller头
roller尾：指示灯		lifter(要出料)
【那这种roller就是：右进料("direction": "2"、"loadType": "1")】
```



### 返回结果

```json
{
    "reqCode": "001",
    "code": "0",	// 自定义响应码。0是成功的，其他的有异常的
    "message": "success",
}
```





## agvArrived

### 请求参数

url：【POST】	/api/v1/midware/taskControl/agvArrived	

```json
{
    // 年月日+以时间戳为随机数种子的6位数(可以暂定用6位随机数)
    "reqCode": "20240417112467", 
    //年-月-日 时:分:秒.毫秒,到小数点后3位数
    "reqTime": "2007-04-12 17:12:56.333",

    // 伸缩字典
    "param": [
        {
            "agvArrived": "1",
            "floor": "1",
            "taskCode": "ASDFGasdfgASDFGasdfg"
        },	
        {
            "agvArrived": "1",
            "floor": "2",
            "taskCode": "ASDFGasdfgASDFGasdfg"     
        }
    ]
}
```



### 返回结果

```json
{
	"reqCode": "001",
    "code": "0",
    "message": "success",
}
```





## deviceTaskCancel

### 请求参数

url：【POST】	/api/v1/midware/taskControl/deviceTaskCancel

```json
{
    // 年月日+以时间戳为随机数种子的6位数(可以暂定用6位随机数)
    "reqCode": "20240417112467", 
    //年-月-日 时:分:秒.毫秒,到小数点后3位数
    "reqTime": "2007-04-12 17:12:56.333",

    // 伸缩字典
    "param": [
        {
            "floor": "1",
        },
        {
            "floor": "2",
        }
    ]
}
```





### 返回结果

```json
{
	"reqCode": "001",
    "code": "0",
    "message": "success",
    "data":	{
        "taskCancel": {
            "upperFloor": task_cancel_upper,	// 上层任务已取消
            "lowerFloor": task_cancel_lower,	// 下层任务已取消
		}
    }
}
```





## ------------------------

## setDeviceWarningAlarm

### 请求参数

url：【POST】	/api/v1/midware/warningAlarm/setDeviceWarningAlarm

```json
{
    // 年月日+以时间戳为随机数种子的6位数(可以暂定用6位随机数)
    "reqCode": "20240417112467", 
    //年-月-日 时:分:秒.毫秒,到小数点后3位数
    "reqTime": "2007-04-12 17:12:56.333",

    "writeWarningCode1": "0000000000000000",
    "writeAlarmCode1": "0000000000000000",
}
```





### 返回结果

```json
{
	"reqCode": "001",
    "code": "0",
    "message": "success",
}
```



## ------------------------



## deviceStatusChange

### 请求参数

url：【POST】	/api/v1/mcs/notify/deviceStatusChange

```json
{
    "reqCode":      "",
    "reqTime":      "",

	"deviceType":   "01",	// 固定了的
	"deviceId":     "01",	// 01~08

	"param": 		{
        "writeMidwareVersion": "",
        "writeAliveCount" : "",
        "writeWarningCode1": "0000000000000000",
        "writeAlarmCode1": "0000000000000000",
        
        "writeTaskStatus": {	// MCS回复的值任务状态值写入这里
        	"upperFloor": "",
            "lowerFloor": "",
        }, 
        "writeMaterialType": {
            "upperFloor": "",
            "lowerFloor": "",
        },
        "writeOperationDirection": {
        	"upperFloor": "",
            "lowerFloor": "",
        },
        "writerLoadType": {
            "upperFloor": "",
            "lowerFloor": "",
        },
        "writeTaskCode": {
        	"upperFloor": "",
            "lowerFloor": "",
        },
        "writeNextStation": {
            "upperFloor": "",
            "lowerFloor": "",
        },
        "WriteTaskTrigger":	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        "writeAgvArrived": {
        	"upperFloor": "",
            "lowerFloor": "",
        },
        "WriteManualOperation":	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        "WriteMcsTaskCancel":	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        
        
        'readDeviceVersion': '',
        'readAliveCount': '',	
        'readUsableStatus': '1', 					// 1:可用、2:不可用
        'readWarningCode1': '0000000000000000', 
        'readWarningCode2': '0000000000000000', 
        'readAlarmCode1': '0000000000000000', 
        'readAlarmCode2': '0000000000000000',  
        'readAgvTaskLock': '',
		
       	'readProductStatus':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readProductStatusManualConfirm':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readNextStationManualConfirm':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readTaskStatus':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readTaskTrigger':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readTaskResult':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readManualOperation':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
        'readMcsTaskCancel':	{
            "upperFloor": "",
            "lowerFloor": "",
        },
    } 		
}
```



### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
}
```





## deviceTaskCallback

### 请求参数

url：【POST】	/api/v1/mcs/notify/deviceTaskCallback

```json
{
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "01",	// 固定了的
    "deviceId":     "01",	// 01~08

    // 一个字典：感觉层数的任务状态，不可能同时改变
    "param":			{
        "floor":			"1",			// 层数
        "loadType": 		"1",			// 装载类型
        "taskCode":			"xxx",			// 任务编号
    	"taskStatus":   	"7",			// 任务状态。当任务状态有变化时，都要发这支API
        "productStatus":	"2",			// 产品状态：是否有产品
    }
}
```





### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
    "data": {
        "taskStatus": "x"
    }
}
```





## deviceHeartbeat

### 请求参数

url：【POST】	/api/v1/mcs/notify/deviceHeartbeat

```json
{
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "01",	// 固定了的
    "deviceId":     "01",	// 01~08
    
    'readAliveCount': '10',	// 读取plc的活力计数
}
```





### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
    "data": {
        'readAliveCount': '10',	// 返回值和请求值一样
    }
}
```





## midwareHeartbeat

### 请求参数

url：【POST】	/api/v1/mcs/notify/midwareHeartbeat

```json
{
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "01",	// 固定了的
    "deviceId":     "01",	// 01~08
}
```





### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
}
```





## deviceWarningAlarm

### 请求参数

url：【POST】	/api/v1/mcs/notify/deviceWarningAlarm

```json
{
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "01",	// 固定了的
    "deviceId":     "01",	// 01~08

    "param":	{
        "writeWarningCode1": "0000000000000000",
        "writeAlarmCode1": "0000000000000000",
        
        "readWarningCode1": "0000000000000000", 
        "readWarningCode2": "0000000000000000", 
        "readAlarmCode1": "0000000000000000", 
        "readAlarmCode2": "0000000000000000",
    }
}
```





### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
}
```





## deviceAutoOnline

### 请求参数

url：【POST】	/api/v1/mcs/notify/deviceAutoOnline

```json
{
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "01",	// 固定了的
    "deviceId":     "01",	// 01~08

    "readAutoOnline": "1"
}
```





### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
    "data": {
        "readAutoOnline": "1"
    }
}
```









## leaveRepairArea

### 请求参数

url：【POST】	/api/v1/mcs/notify/leaveRepairArea

```json
{
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "01",	// 固定了的
    "deviceId":     "01",	// 01~08

    "readProductStatus": {
    	"upperFloor":   "1",
    	"lowerFloor":   "0"
    }
}
```





### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
}
```







## ------------------------

## taskRecover

### 请求参数

url：【POST】	/api/v1/mcs/manual/taskRecover

```json
{
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "01",	// 固定了的
    "deviceId":     "01",	// 01~08

    "upperFloor":  {
        "loadType":         "1",
        "taskCode":         "12644a",
        "taskStatus":       "7",
        "materialType": 	"1",	// 物料类型
        "productStatus":    "1",
	},
	"lowerFloor":   {
        "loadType":         "1",
        "taskCode":         "12644a",
        "taskStatus":       "7",
        "materialType": 	"1",	// 物料类型
        "productStatus":    "1",
	},
}
```





### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
}
```









## taskNextStationChange

### 请求参数

url：【POST】	/api/v1/mcs/manual/taskNextStationChange

```json
{
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "01",	// 固定了的
    "deviceId":     "01",	// 01~08

    "floor":            "1",	// 1：下层、2：上层
    "nextStationType":  "1",	// 1：buffer、2：包装线lifter (不会有组装线lifter)
    "materialType":		"1"		// 物料类型
}
```





### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
}
```

