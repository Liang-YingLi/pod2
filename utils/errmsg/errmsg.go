package errmsg

//code

const (
	SUCCESS = 200
	ERROR   = 500

	ErrorUsernameUsed   = 1001 // 用户名已存在
	ErrorPasswordWrong  = 1002 // 密码错误
	ErrorUserNotExist   = 1003 // 用户不存在
	ErrorTokenExist     = 1004 // TOKEN不存在
	ErrorTokenRuntime   = 1005 // TOKEN已过期
	ErrorTokenWrong     = 1006 // TOKEN不正确
	ErrorTokenTypeWrong = 1007 // TOKEN格式错误

	ErrorTaskDuplicate    = 2001 // 任务重复创建异常
	ErrorPortStatus       = 2002 // 当前料口未呼叫任务或料口状态不满足任务生成条件(Enable、LOCK、Status)！
	ErrorDeviceStatus     = 2003 // 当前设备未呼叫任务或设备状态不满足任务生成条件(Enable、LOCK、Status)！
	ErrorCreateUnload     = 2004 // 创建下料任务异常
	ErrorCreateLoad       = 2005 // 创建上料任务异常
	ErrorCancelTask       = 2006 // 取消任务异常:当前任务正在执行对接或以完成,不能取消,请检查任务状态,或者联系管理员!
	ErrorCancelTaskIDNull = 2007 // 取消任务异常:当前任务ID为空,不能取消,请检查任务状态,或者联系管理员!

	ErrorUpdateDB = 3001 // 数据库更新记录异常
	ErrorCreateDB = 3002 // 数据库新增记录异常
	ErrorSelectDB = 3003 // 数据库查询记录异常
	ErrorDeleteDB = 3004 // 数据库删除记录异常

	ErrorNewRequest    = 4001 // 请求封装异常
	ErrorRequest       = 4002 // 请求异常
	ErrorUnmarshal     = 4003 // 响应数据解析异常
	ErrorRadioReembody = 4004 // 将响应数据进行IO读取异常

	SuccessContinueTask = 5001 // AGV继续任务发布成功，等待完成
	ErrorContinueTask   = 5002 // AGV继续任务发布失败
)

var codeMsg = map[int]string{
	SUCCESS:             "OK",
	ERROR:               "FAIL",
	ErrorUsernameUsed:   "用户名已存在",
	ErrorPasswordWrong:  "密码错误",
	ErrorUserNotExist:   "用户不存在",
	ErrorTokenExist:     "TOKEN不存在",
	ErrorTokenRuntime:   "TOKEN已过期",
	ErrorTokenWrong:     "TOKEN不正确",
	ErrorTokenTypeWrong: "TOKEN格式错误",
	SuccessContinueTask: "AGV继续任务发布成功,等待完成",
	ErrorContinueTask:   "AGV继续任务发布失败",

	//请求异常
	ErrorNewRequest:    "请求封装异常",
	ErrorRequest:       "请求异常",
	ErrorRadioReembody: "将响应数据进行IO读取异常",
	ErrorUnmarshal:     "响应数据解析异常",

	//生成任务异常
	ErrorTaskDuplicate: "任务重复创建异常",
	ErrorPortStatus:    "当前料口未呼叫任务或料口状态不满足任务生成条件(Enable、LOCK、Status)",
	ErrorDeviceStatus:  "当前设备未呼叫任务或设备状态不满足任务生成条件(Enable、LOCK、Status)",
	ErrorCreateUnload:  "创建下料任务异常",
	ErrorCreateLoad:    "创建上料任务异常",

	//取消任务异常
	ErrorCancelTask:       "取消任务异常:当前任务正在执行对接或以完成,不能取消,请检查任务状态,或者联系管理员!",
	ErrorCancelTaskIDNull: "取消任务异常:当前任务ID为空,不能取消,请检查任务状态,或者联系管理员!",
	//数据库操作异常
	ErrorUpdateDB: "数据库更新记录异常",
	ErrorCreateDB: "数据库新增记录异常",
	ErrorSelectDB: "数据库查询记录异常",
	ErrorDeleteDB: "数据库删除记录异常",
}

// 输出错误信息的函数

func GetErrMsg(code int) string {
	return codeMsg[code]
}
