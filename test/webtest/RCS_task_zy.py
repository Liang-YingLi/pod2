from flask import Flask, request, jsonify

app = Flask(__name__)

# 预先定义的任务状态信息数据（模拟已有数据）
existing_task_status_info = [
    {
        "agvCode": "2203",
        "taskCode": "00558",
        "taskStatus": "5",
        "taskTyp": "Sniglefloor"
    },
    {
        "agvCode": "0025",
        "taskCode": "00559",
        "taskStatus": "3",
        "taskTyp": "Sniglefloor"
    },
    {
        "agvCode": "0026",
        "taskCode": "00560",
        "taskStatus": "3",
        "taskTyp": "Doublefloor"
    }
]

@app.route('/rcms/services/rest/hikRpcService/queryTaskStatus', methods=['POST'])
def handle_query_task_status():
    try:
        # 获取请求中的JSON数据
        data = request.get_json()
        req_code = data.get('reqCode')
        task_codes = data.get('taskCodes', [])

        # 用于存储匹配的任务状态信息
        response_data = []
        for task_code in task_codes:
            for existing_info in existing_task_status_info:
                if existing_info["taskCode"] == task_code:
                    response_data.append(existing_info)

        if response_data:
            response = {
                "code": "0",
                "data": response_data,
                "message": "Success",
                "reqCode": req_code
            }
            return jsonify(response)
        else:
            response = {
                "code": "0",
                "data": [],
                "message": "No matching task found",
                "reqCode": req_code
            }
            return jsonify(response)
    except Exception as e:
        error_response = {
            "code": "1",
            "data": [],
            "message": str(e),
            "reqCode": ""
        }
        return jsonify(error_response)


if __name__ == '__main__':
    app.run(host='127.0.0.1', port=8080)
