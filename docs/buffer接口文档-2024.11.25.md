## 	buffer的概念 !!!

```
buffer料口的命名，我们定义的概念如下：即算两个料口，分多层，下往上从1递增

floor			2			2
floor			1			1
portId		0201FG1		 0201FD2

portId的命名方式如下：
		02：设备类型
		01：设备id				 // 我们有8台buffer，从1开始计数。那么就是01、02、03...
		F:	方位词的首字母	 	  // 前后上下左右：front, back, up, down, left, right
		G： 上料、下料的首字母	// give, down
		1: 从左下角的料口往右开始计数加1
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
        "writeAliveCount" : "",
        "writeWarningCode1": "0000000000000000",
        "writeAlarmCode1": "0000000000000000",
        
        "writeTaskStatus":	{
            "FG11": "xxx",     // 0201FG11这种不太行，每个设备的id会变，不统一了
            "FG12": "xxx",	 // 考虑FG11这种
            "FD21": "xxx",
            "FD22": "xxx",
        },
        "writeTaskCode": {
        	"FG11": "xxx",     
            "FG12": "xxx",	 
            "FD21": "xxx",
            "FD22": "xxx",
        },
        "writeAgvCode": {
        	"FG11": "xxxx",
            "FG12": "xxxx",
            "FD21": "xxxx",
            "FD22": "xxxx",
        },
        "writeAgvArrived": {
        	"FG11": "x",
            "FG12": "x",
            "FD21": "x",
            "FD22": "x",
        },
        "writeMcsTaskCancel": "",
        
        
        "readAliveCount": "",	
        "readUsableStatus": "1", 					// 1:可用、2:不可用
        "readWarningCode1": "0000000000000000", 
        "readWarningCode2": "0000000000000000", 
        "readAlarmCode1": "0000000000000000", 
        "readAlarmCode2": "0000000000000000",  
		
        "readTaskCall": {	// 叫料和物料类型结合在一个值里
        	"FG11": "x",	// 0、3
            "FG12": "x",	// 0、3
            "FD21": "x",	// 0、1
            "FD22": "x",	// 0、2
        },			
        "readLoadType": {
        	"FG11": "2",	// 2：入料(上料)
            "FG12": "2",	// 2：入料(上料)
            "FD21": "1",	// 1：出料(下料)
            "FD22": "1",	// 1：出料(下料)
        }, 		
        "readMaterialType": {
            "FG11": "x",
            "FG12": "x",
            "FD21": "x",
            "FD22": "x",
        },
        "readTaskStatus":{
        	"FG11": "x",
            "FG12": "x",
            "FD21": "x",
            "FD22": "x",
        },		
        "readMcsTaskCancel": "0"	// 0:无、1:取消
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
    
    // 伸缩字典：生成一个料口的，就在[]只有一个{}
    "param": [
        {
            "portId": "0201FG1",	
            "floor": "1",
            "taskCode": "ASDFGasdfgASDFGasdfg",	 // buffer任务编号，由MCS下发。20位字符串
            "agvId": "2217",		// AGV编号，由MCS下发。4位字符串
        },
        {
            "portId": "0201FG1",
            "floor": "2",
            "taskCode":"ASDFGasdfgASDFGasdfg",
            "agvId": "2217",
        }
    ]
}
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

    // 伸缩字典：生成一个料口的，就在[]只有一个{}
    "param": [
        {
            "portId": "0201FG1",
            "floor": "1",
            "agvId": "2217",
            "taskCode": "ASDFGasdfgASDFGasd1g",
            "agvArrived":"1"     //0:无  1AGV已到位。1位字符串
        },
        {
            "portId": "0201FG1",		
            "floor": "2",
            "agvId": "2217",
            "taskCode": "ASDFGasdfgASDFGasdfg",
            "agvArrived":"0"     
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

    // 一个字典
    // 清空任務編號、agv編號、agv到位通知、任務狀態-reply為1
    "param": {
        "portId": "0201FG1",
        "taskCancel": "1",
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



## deviceStatusChange

### 请求参数

url：【POST】	/api/v1/mcs/notify/deviceStatusChange

```json
{
    "reqCode":      "",
    "reqTime":      "",

	"deviceType":   "02",	// 固定了的
	"deviceId":     "01",	// 01~08

	"param": 		{
        "writeAliveCount" : "",
        "writeWarningCode1": "0000000000000000",
        "writeAlarmCode1": "0000000000000000",
        
        "writeTaskStatus":	{
            "FG11": "xxx",     // 0201FG11这种不太行，每个设备的id会变，不统一了
            "FG12": "xxx",	 // 考虑FG11这种
            "FD21": "xxx",
            "FD22": "xxx",
        },
        "writeTaskCode": {
        	"FG11": "xxx",     
            "FG12": "xxx",	 
            "FD21": "xxx",
            "FD22": "xxx",
        },
        "writeAgvCode": {
        	"FG11": "xxxx",
            "FG12": "xxxx",
            "FD21": "xxxx",
            "FD22": "xxxx",
        },
        "writeAgvArrived": {
        	"FG11": "x",
            "FG12": "x",
            "FD21": "x",
            "FD22": "x",
        },
        "writeMcsTaskCancel": "",
        
        
        "readAliveCount": "",	
        "readUsableStatus": "1", 					// 1:可用、2:不可用
        "readWarningCode1": "0000000000000000", 
        "readWarningCode2": "0000000000000000", 
        "readAlarmCode1": "0000000000000000", 
        "readAlarmCode2": "0000000000000000",  
		
        "readTaskCall": {	// 叫料和物料类型结合在一个值里
        	"FG11": "x",	// 0、3
            "FG12": "x",	// 0、3
            "FD21": "x",	// 0、1
            "FD22": "x",	// 0、2
        },			
        "readLoadType": {
        	"FG11": "2",	// 2：入料(上料)
            "FG12": "2",	// 2：入料(上料)
            "FD21": "1",	// 1：出料(下料)
            "FD22": "1",	// 1：出料(下料)
        }, 		
        "readMaterialType": {
            "FG11": "x",
            "FG12": "x",
            "FD21": "x",
            "FD22": "x",
        },
        "readTaskStatus":{
        	"FG11": "x",
            "FG12": "x",
            "FD21": "x",
            "FD22": "x",
        },		
        "readMcsTaskCancel": "0"	// 0:无、1:取消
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





## deviceCallRequest【唯一這裡固定字典】

### 请求参数

url：【POST】	/api/v1/mcs/notify/deviceCallRequest

```json
{
    "reqCode": "123",
    "reqTime": "2007-04-12 17:12:56.333",
    
    "deviceType": "02", // 固定了的
    "deviceId": "04", // 01~08
    
    // 固定2个字典
    // 触发条件：不管是有料，还是无料，叫料情况一有变化，就发给mcs
    "param": [
        {
            "portId": "0204FG1",
            "loadType": "2", // 1：下料(出料)、2：上料(入料)
            "floors": [
                {
                    "floor": "1", //	哪一层？1:下层
                    "taskCall": "None", // WaitTest、None
                    "materialType": "Vulcan"	// 1: Vulcan  2: Umbriel	0：None
                },
                {
                    "floor": "2", //	哪一层？2:上层
                    "taskCall": "None", // WaitTest、None
                    "materialType": "Vulcan"	// 1: Vulcan  2: Umbriel	0：None
                }
            ]
        },
        {
            "portId": "0204FD2",
            "loadType": "1", // 1：下料(出料)、2：上料(入料)
            "floors": [
                {
                    "floor": "1", //	哪一层？1:下层
                    "taskCall": "TestOk", //  TestOk、None
                    "materialType": "Vulcan"	// 1: Vulcan  2: Umbriel	0：None
                },
                {
                    "floor": "2",
                    "taskCall": "None", // TestNg、TestOk、None
                    "materialType": "Vulcan"	// 1: Vulcan  2: Umbriel	0：None
                }
            ]
        }
    ]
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

    "deviceType":   "02",	// 固定了的
    "deviceId":     "01",	// 01~08

    // 固定
    "param":			{
        "portId":       "0201FG1",		// 料口id
        "floor":		"2",			// 层数
        "agvId":		"",				// 派过去的agv编号。没有就是空字符
        "taskCode":		"7",				// 任务编号
        
        // 这个taskStatus是readTaskStatus
    	"taskStatus":   "5",				// 任务状态。当任务状态有变化时，都要发这支API
    }
}
```





### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
    “data”: {
        "taskStatus": "5",   // 发什么值来，就回什么值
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

    "deviceType":   "02",	// 固定了的
    "deviceId":     "01",	// 01~08
    
    "readAliveCount": "10",	// 读取plc的活力计数
}
```





### 返回结果

```json
{
	"reqCode": "",
    "code": "0",
    "message": "success",
    "data": {
        "readAliveCount": "10",	// 返回值和请求值一样
    }
}
```





## midwareHeartbeat

### 请求参数

url：【POST】	/api/v1/mcs/notify/midwareHeartbeat

```json
{
    // 每隔10秒發送給MCS
    "reqCode":      "",
	"reqTime":      "",

    "deviceType":   "02",	// 固定了的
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

    "deviceType":   "02",	// 固定了的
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




