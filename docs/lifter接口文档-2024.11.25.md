## lifter的概念 !!!

```
lifter只有一个料口：
		下料：0301FD1、0302FD1
		上料：0303FG1
我们不用管里面有多少层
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
        "writeAliveCount": "1",
        "writeWarningCode1": "0000000000000000",
        "writeAlarmCode1": "0000000000000000",
        
        "writeTaskStatus": "1",
        "writeTaskCode": "",
        "writeAgvWorkFloor": "",
        "writeAgvCode": "0",
        "writeAgvArrived": "0",
        "writeMcsTaskCancel": "0",
        "writePlcAutoTaskAbort": "0",

        "readAliveCount": "0",
        "readUsableStatus": "1", 
        "readWarningCode1": "0000000000000000",
        "readWarningCode2": "0000000000000000",
        "readAlarmCode1": "0000000000000000",
        "readAlarmCode2": "0000000000000000",
        "readAlarmCode3": "0000000000000000",
        "readAlarmCode4": "0000000000000000",
        "readAlarmCode5": "0000000000000000",
        
        "readCallFloor": "0",
        "readLoadType": "1",
        "readMaterialType": "1",
        "readTaskStatus": "1",
        "readMcsTaskCancel": "0",
        "readPlcAutoTaskAbort": "0" 
    }
}
```



## ------------------------

## setDeviceWarningAlarm

### 请求参数

url：【POST】	/api/v1/midware/alarm/deviceWarningAlarm

```json
{
    "reqCode": "20240417112467", 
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

## genDeviceTask 

### 请求参数

url：【POST】	/api/v1/midware/taskControl/genDeviceTask	

```json
{
    // 年月日+以时间戳为随机数种子的6位数(可以暂定用6位随机数)
    "reqCode": "20240417112467", 
    //年-月-日 时:分:秒.毫秒,到小数点后3位数
    "reqTime": "2007-04-12 17:12:56.333",
    
    // 一个字典：因为agvWorkFloor只有一个plc地址
    "param": {	
        "agvId": "2217",						// AGV编号，由MCS下发。4位字符串，固定的
        "agvWorkFloor": "1",					// 1：下层、2：上层、3：双层
        "portId": "0301FG1",
        "taskCode": "ASDFGasdfgASDFGasdfg",	// lifter任务编号，由MCS下发。20位字符串以内
    }
}

// 如果lifter叫料双层的话，会先操作上层，再操作下层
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

    // 固定一个字典
    "param": {
        "agvId": "2217",
        "taskCode": "ASDFGasdfgASDFGasd1g",
        "agvArrived":	"1"     //0:无  1AGV已到位。1位字符串
    }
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
	
    "mcsTaskCancel": "1"	// 触发任务取消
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
  "reqCode": "20240904344329",
  "reqTime": "2024-09-04 20:38:52.298",
    
  "deviceType": "03", // 固定了的
  "deviceId": "03", // 01~03
    
  "param": {
   		"writeAliveCount": "1",
        "writeWarningCode1": "0000000000000000",
        "writeAlarmCode1": "0000000000000000",
        
        "writeTaskStatus": "1",
        "writeTaskCode": "",
        "writeAgvWorkFloor": "",
        "writeAgvCode": "0",
        "writeAgvArrived": "0",
        "writeMcsTaskCancel": "0",
        "writePlcAutoTaskAbort": "0",

        "readAliveCount": "0",
        "readUsableStatus": "1", 
        "readWarningCode1": "0000000000000000",
        "readWarningCode2": "0000000000000000",
        "readAlarmCode1": "0000000000000000",
        "readAlarmCode2": "0000000000000000",
        "readAlarmCode3": "0000000000000000",
        "readAlarmCode4": "0000000000000000",
        "readAlarmCode5": "0000000000000000",
        
        "readCallFloor": "0",
        "readLoadType": "1",
        "readMaterialType": "1",
        "readTaskStatus": "1",
        "readMcsTaskCancel": "0",
        "readPlcAutoTaskAbort": "0" 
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





## deviceCallRequest

### 请求参数

url：【POST】	/api/v1/mcs/notify/deviceCallRequest

```json
{
    "reqCode":      "",
    "reqTime":      "",

	"deviceType":   "03",	// 固定了的
	"deviceId":     "01",	// 01~03
	
    // 固定一个字典
    // 不管是有料，还是无料，叫料情况一有变化，就发给mcs
	 "param":{
        "portId":		"0301FD1", 		// 哪个料口？
	    "loadType":		"1", 			// 1：lifter下料、 2：lifter上料
        "materialType": "0",			// 1: vulcan  2: Umbriel	0：无
	    "callFloor":	"1" 			// 1:一层料  2:两层料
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







## deviceTaskCallback

### 请求参数

url：【POST】	/api/v1/mcs/notify/deviceTaskCallback

```json
{
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "03",	// 固定了的
    "deviceId":     "01",	// 01~03
    
    // 一个字典：因为只有一个料口
    "param":			{
        "taskCode":		"ASDFGasdfgASDFGasd1g",	   // 任务编号  
    	"taskStatus":   "7",   // 任务状态。当任务状态有变化时，都要发这支API
    },
}
```





### 返回结果【需要处理】

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
    "data": {
        "taskStatus": "5",	// 发什么来，MCS就回传什么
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

    "deviceType":   "03",	// 固定了的
    "deviceId":     "01",	// 01~03
    
    "readAliveCount": "1",	// 读取plc的活力计数 7010
}
```





### 返回结果【需要处理】

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
    "data": {
        "readAliveCount": "1",	// 返回值和请求值一样，写入我们的心跳寄存器里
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

    "deviceType":   "03",	// 固定了的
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

    "deviceType":   "03",	// 固定了的
    "deviceId":     "01",	// 01~08

    "param":	{
        "writeWarningCode1": "0000000000000000",
        "writeAlarmCode1": "0000000000000000",
        
        "readWarningCode1": "0000000000000000", 
        "readWarningCode2": "0000000000000000", 
        "readAlarmCode1": "0000000000000000", 
        "readAlarmCode2": "0000000000000000",  
        "readAlarmCode3": "0000000000000000", 
        "readAlarmCode4": "0000000000000000", 
        "readAlarmCode5": "0000000000000000",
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

## autoTaskAbort

### 请求参数

url：【POST】	/api/v1/mcs/plc/autoTaskAbort

```json
// 这支api，本来应该是人工来做，但改为plc自动判断了
{
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "03",	// 固定了的
    "deviceId":     "01",	// 01~08
	
    // 有变化就发
    "param": {
        "taskCode":		"xxx",
       
        // 0：mcs不發到位信號、1：mcs可以發到位信號、2：mcs不發到位信號，让agv直接離開
        "autoTaskAbort": 	"1"		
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
