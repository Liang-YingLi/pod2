import mcs
from flask import Flask, jsonify, request
import traceback

global MCSIP
MCSIP = "127.0.0.1"
global MCSPORT
MCSPORT = 3000

app = Flask(__name__)

"""
Flask 路由
"""

# 生成agv任务
@app.route('/rcms/services/rest/hikRpcService/genAgvSchedulingTask',methods=['GET','POST'])
def genAgvTask():
    try:
        req_data = request.get_json()

        # 解析请求参数
        reqCode = req_data.get('reqCode')
        taskTyp = req_data.get('taskType')
        taskCode = req_data.get('taskCode')
        positionCodePath = req_data.get('positionCodePath')
        responseInfo = {
            "reqCode" : reqCode,
            "taskTyp": taskTyp, # F06   //辊筒搬运接驳:F03/厂内电梯任务: F06
            "taskCode":taskCode,
            "positionCodePath": positionCodePath,
        }

        print(responseInfo)

        response = {
            "code": "0",
            "message": "success",
            "data": taskCode
        }
        return jsonify(response)
    except:
        response = {
            "code": "-1",
            "message": ("POST /platform/interface/V1/GenAgvTask API error" + traceback.format_exc()),
            "data": ""
        }
        return jsonify(response)

#agv继续任务
@app.route('/rcms/services/rest/hikRpcService/continueTask',methods=['GET','POST'])
def taskContinue():
    try:
        req_data = request.get_json()

        # 解析请求参数
        reqCode = req_data.get('reqCode')
        taskCode = req_data.get('taskCode')
        responseInfo = {
            "reqCode" : reqCode,
            "taskCode":taskCode,
        }

        print(responseInfo)

        response = {
            "code": "0",
            "message": "success",
            "reqCode": reqCode,
            "data":taskCode + "这是任务单号",
        }

        return jsonify(response)
    except:
        response = {
            "code": "-1",
            "message": ("POST /rcms/services/rest/hikRpcService/continueTask API error" + traceback.format_exc()),
            "data": "出错了！"
        }

        return jsonify(response)

#agv取消任务
@app.route('/rcms/services/rest/hikRpcService/cancelTask',methods=['GET','POST'])
def cancelTask():
    try:
        req_data = request.get_json()

        # 解析请求参数
        reqCode = req_data.get('reqCode')
        taskCode = req_data.get('taskCode')
        responseInfo = {
            "reqCode" : reqCode,
            "taskCode":taskCode,
        }

        print(responseInfo)

        response = {
            "code": "0",
            "message": "success",
            "reqCode": reqCode,
            "data":taskCode + "这是任务单号",
        }

        return jsonify(response)
    except:
        response = {
            "code": "-1",
            "message": ("POST /rcms/services/rest/hikRpcService/cancelTask API error" + traceback.format_exc()),
            "data": "出错了！"
        }

        return jsonify(response)

#生成Roller任务
@app.route('/api/v1/taskControl/genDeviceTask',methods=['POST'])
def genRollerTask():
    try:
        req_data = request.get_json()

        # 解析请求参数
        req_code = req_data.get('reqCode')
        paramList = req_data.get('paramList')

        # print(paramList)

        for task_param in paramList:
            floor = task_param.get('floor')
            print("floor:"+floor)
            task_code = str(task_param.get('taskCode'))
            print("taskCode:"+task_code)
            direction = task_param.get('direction')
            print("direction:"+direction)
            load_type = task_param.get('loadType')
            print("loadType:"+load_type)
            task_end_station = task_param.get('taskEndStation')
            print("taskEndStation:"+task_end_station)

        # paramList中的数据
        # Floor:          "1",
        # TaskCode:       taskCode + utils.GenRandomString(12),
        # Direction:      "1",
        # LoadType:       "1",
        # TaskEndStation: "1",

        #测试阶段 只返回成功结果
        response_data = []
        data = {
            "direction" :direction,
            "floor" : floor,
            "loadType" : load_type,
            "taskCode" : task_code,
            "taskEndStation" : task_end_station,
            "taskTriggerReply" : "1"
        }

        response_data.append(data)

        response = {
            "reqCode": req_code,
            "code": "0",
            "message": "success",
            "data": response_data
        }
        return jsonify(response)
    except:
        response_data = []
        response = {
            "reqCode": req_code,
            "code": "-1",
            "message": ("/api/v1/taskControl/genDeviceTask API error" + traceback.format_exc()),
            "data": response_data,
        }
        return jsonify(response)

# 生成Tcs任务
@app.route('/api/v1/tcs/control/genTcsTask',methods=['POST'])
def genTcsTask():
    try:
        req_data = request.get_json()

        # 解析请求参数
        req_code = req_data.get('reqCode')
        print("req_code"+req_code)
        task_code = req_data.get('taskCode')
        print("task_code"+task_code)
        floor = req_data.get('floor')
        print("floor"+floor)

        #测试阶段 只返回成功结果
        response = {
            "reqCode": req_code,
            "code": "0", # 0成功 -1 失败
            "message": "success",
            "data": task_code
        }
        return jsonify(response)
    except:
        response = {
            "reqCode": req_code,
            "code": "-1",
            "message": ("/tcs/control/genTcsTas API error" + traceback.format_exc()),
            "data": "出错了！"
        }
        return jsonify(response)

#开始Roller对接任务  通知RollerAGV已经到了可以开始对接了
@app.route('/api/v1/taskControl/agvArrived',methods=['POST'])
def rollerDockingTask():
    try:
        req_data = request.get_json()
        # 解析请求参数
        req_code = req_data.get('reqCode')
        paramList = req_data.get('paramList')

        # print(paramList)
        for task_param in paramList:
            floor = task_param.get('floor')
            print("floor:"+floor)
            task_code = task_param.get('taskCode')
            print("taskCode:"+task_code)
            agv_arrive_notice = task_param.get('agvArriveNotice')
            print("AgvArriveNotice:"+agv_arrive_notice)


        #测试阶段 只返回成功结果
        response_data = []
        data = {
            "agvArriveNotice" : agv_arrive_notice,
            "floor" : floor,
            "taskCode" : task_code
        }
        # 封装响应数据
        response_data.append(data)
        response = {
            "reqCode": req_code,
            "code": "0",
            "message": "success",
            "data": response_data
        }
        return jsonify(response)
    except:
        response_data = []
        data = {
            "agvArriveNotice" : "",
            "floor" : "",
            "taskCode" : ""
        }
        # 封装响应数据
        response_data.append(data)
        response = {
            "reqCode": req_code,
            "code": "-1",
            "message": ("/api/v1/taskControl/agvArrived API error" + traceback.format_exc()),
            "data": response_data
        }
        return jsonify(response)

#开始料口对接任务
@app.route('/tcs/services/portDockingTask',methods=['POST'])
def portDockingTask():
    try:
        req_data = request.get_json()
        req_code = req_data.get('reqCode')
        message = req_data.get('message')

        response = {
            "reqCode": req_code,
            "code": "0",
            "message": "success",
        }
        return jsonify(response)
    except:
        response = {
            "reqCode": req_code,
            "code": "-1",
            "message": ("/tcs/services/portDockingTask API error" + traceback.format_exc()),
        }
        return jsonify(response)


#通知MCSAgv到达料口
@app.route('/notifyAgvArrived',methods=['GET','POST'])
def notifyAgvArrived():
    payload = {
        "reqCode": "20240220000000",
        "code": "0",
        "message": "success",
        "taskCode": "ModelB3329101a-3421-4836-ba6b-2fe392adba44",   #手动填一下AgvTaskId
        # "currentPositionCode":"portLocation004"   # agv任务继续的时候要注释掉
    }

    mcs.rcsSendApiToMCS(payload)
    return ""

#通知MCSTcs完成对接
@app.route('/notifyTcsCompleted',methods=['GET','POST'])
def portDockingCompleted():
    payload = {
        "reqCode": "20240405000000",
        "reqTime":"",
        "DeviceId":"UpperLeftPort",
        "deviceType" : "2", # 1 是Roller 2是Buffer 3是Lifter
        "info" : {
            "taskCode": "ModelA6841326031",  #手动填一下TcsTaskId
            "taskStatus": "6",
            "floor":"1",
        },
    }
    mcs.tcsSendApiToMCS(payload)
    return ""

#通知MCS Roller完成对接
@app.route('/notifyRollerCompleted',methods=['GET','POST'])
def rollerDockingCompleted():
    # param_data = {
    #     "DeviceId" : "roller002",  # RollerID
    #     "deviceType" : "1",   # 1 是Roller 2是Buffer 3是Lifter
    #     "floor" : "1", # 1上层 0下层
    #     "taskCode": "ModelBa23ea41e-733f-4138-9140-a4388a2af59c",  #手动填一下rollerTaskID
    #     "taskStatus" : "6",
    #    # "vehiclesType": "1"  # 载具类型 1单层 2双层
    # }
    # payload = {
    #             "reqCode": "20240405000000",
    #             "info" : param_data,
    #         }

    payload = {
        "reqCode":      "20240405000000",
        "reqTime":      "20240405000000",

        "deviceType":   "1",
        "DeviceId":     "2199",

        "info": {
            "floor":        "1",
            "taskCode":     "ModelA6004967266",
            "taskStatus":   "6",
        }
    }

    # RollerID、RollerType、Floor、TaskCode、TaskStatus
    mcs.rollerSendApiToMCS(payload)
    return ""


#通知NotifyDeviceStatusChange 
# 1、是设备的料口有任务时，设备的状态会发生变化，通知MCS，会生成相应的任务
# 2、是设备的本身会有一些状态值的变化，然后通知MCS，更新最新状态。
@app.route('/notifyDeviceStatusChange',methods=['GET','POST'])
def notifyDeviceStatusChange():

    payload = {
        "reqCode": "20240405000088",
        "data":{
            "DeviceId":"device001",  # 设备名称 ex: device001
            "DeviceIP":"192.168.3.100",#设备IP ex:192.168.3.100
            "deviceEnable":"1", # 设备是否能用  0:不能用 1:能
            "deviceLock":"0", #设备是否被锁定不可用  0:未锁 1:上锁
            "status":"1",  # 设备是否呼叫任务  0:不呼叫 1:呼叫任务
            "PortIP":"192.168.2.100",  # 设备的那个料口呼叫任务  192.168.2.100
            "portId":"port001",  # 料口Id port001
            "portEnable":"1",  # 料口能不能用 0:禁用 1:启用
            "portStatus":"1", # 料口的状态  0:无 1:呼叫任务
            "portLock":"0", #料口是否锁定 0:无锁 1:上锁
            "portLoadType":"ModelA", # 料口的任务类型 ModelA 上料
        }
    }

    mcs.deviceStatusChange(payload)
    return ""



if __name__ == "__main__":
    app.run(debug=True,port=8000,threaded = True)