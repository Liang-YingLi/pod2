import time

from flask import Flask, jsonify, request

app = Flask(__name__)


# 生成agv任务
@app.route('/rcms/services/rest/hikRpcService/genAgvSchedulingTask', methods=['POST'])
def gen_agv_task():
    req_data = request.get_json()

    print("生成agv任务：" + str(req_data))

    response = {
        "reqCode": req_data.get("reqCode"),
        "code":    "0",
        "message": "success",
        "data":    req_data.get('taskCode')
    }

    return jsonify(response)


# agv继续任务
@app.route('/rcms/services/rest/hikRpcService/continueTask', methods=['POST'])
def continue_agv_task():
    req_data = request.get_json()

    print("agv任务继续：" + str(req_data))

    response = {
        "reqCode": req_data.get("reqCode"),
        "code":    "0",
        "message": "success",
        "data":    req_data.get('taskCode')
    }

    return jsonify(response)


# 取消agv任务
@app.route('/rcms/services/rest/hikRpcService/cancelTask', methods=['POST'])
def cancel_agv_task():
    req_data = request.get_json()

    print("agv任务取消：" + str(req_data))

    response = {
        "reqCode": req_data.get("reqCode"),
        "code":    "0",
        "message": "success",
    }

    return jsonify(response)


@app.route('/api/v1/midware/taskControl/genDeviceTask', methods=['POST'])
def gen_midware_task():
    req_data = request.get_json()

    print("生成midware任务" + str(req_data))

    response = {
        "reqCode": req_data.get('reqCode'),
        "code":    "0",
        "message": "success",
    }

    return jsonify(response)


@app.route('/api/v1/midware/info/getDeviceInfo', methods=['GET'])
def get_device_info():
    req_data = request.args.get("reqCode")

    print("获取buffer信息" + str(req_data))

    response = {
        "reqCode": req_data,
        "code":    "0",
        "message": "success",
        "data": {
            "writeTaskCode": {
                "FG11": "0201FG111537784484",
                "FG12": "0201FG111537784484",
                "FD21": "0201FG111537784484",
                "FD22": "0201FG111537784484",
            },
        }
    }

    return jsonify(response)

@app.route('/api/v1/midware/taskControl/agvArrived', methods=['POST'])
def midware_for_agv_arrived():
    req_data = request.get_json()

    print("通知midware，agv到达" + str(req_data))

    response = {
        "reqCode": req_data.get('reqCode'),
        "code":    "0",
        "message": "success",
    }

    return jsonify(response)


## 取消任务
@app.route('/api/v1/midware/taskControl/deviceTaskCancel', methods=['POST'])
def device_task_cancel():
    req_data = request.get_json()

    print("设备任务取消" + str(req_data))

    response = {
        "reqCode": req_data.get('reqCode'),
        "code":    "0",
        "message": "success",
    }

    return jsonify(response)


# 写入roller报警
@app.route('/api/v1/midware/warningAlarm/setDeviceWarningAlarm', methods=['POST'])
def device_warning_alarm():
    req_data = request.get_json()

    print("写入设备报警" + str(req_data))

    response = {
        "reqCode": req_data.get('reqCode'),
        "code":    "0",
        "message": "success",
    }

    return jsonify(response)


# 写入roller报警
@app.route('/api/v1/midware/warningAlarm/setDeviceWarningAlarm1', methods=['POST'])
def device_warning_alarm1():
    req_data = request.get_json()

    print("写入设备报警buffer" + str(req_data))

    response = {
        "reqCode": req_data.get('reqCode'),
        "code":    "0",
        "message": "success",
    }

    return jsonify(response)


# 写入roller报警
@app.route('/api/v1/midware/warningAlarm/setDeviceWarningAlarm2', methods=['POST'])
def device_warning_alarm2():
    req_data = request.get_json()

    print("写入设备报警lifter" + str(req_data))

    response = {
        "reqCode": req_data.get('reqCode'),
        "code":    "0",
        "message": "success",
    }

    return jsonify(response)



if __name__ == "__main__":
    app.run(host=r'127.0.0.1', debug=True, port=8080, threaded=True)
