#!/usr/bin/env python3
"""Build the OpenAPI 3 document imported into the Apifox test project."""
from __future__ import annotations

import json
from pathlib import Path

OUT = Path(__file__).resolve().parent / "openapi.json"

GENERIC_RESPONSE_SCHEMA = {
    "type": "object",
    "properties": {
        "reqCode": {"type": "string"},
        "code": {"type": "string"},
        "message": {"type": "string"},
        "data": {},
    },
}

ENDPOINTS = [
    # RCS callbacks
    ("POST", "/api/v1/mcs/agv/agvCallbackService/agvCallback", "RCS回调", "AGV任务回调",
     "AGV 到达料口、维修区、继续任务完成等状态回调。taskCode 使用 RCS 返回的 AGV 任务号。",
     {"reqCode": "RCS-1", "reqTime": "2026-12-15 17:20:00", "method": "agvTaskCompelete",
      "robotCode": "2194", "taskCode": "agv-task-id", "currentPositionCode": "223170DD026000"}),
    ("POST", "/api/v1/mcs/agv/agvCallbackService/agvIdle", "RCS回调", "AGV空闲任务完成回调",
     "空闲移车任务完成后，删除 agv_idle_schedule_task 并解锁车闲状态。",
     {"reqCode": "RCS-2", "robotCode": "2194", "taskCode": "idle-task-id", "currentPositionCode": "158000DD054300"}),

    # Device notifications
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "设备通知", "设备叫料请求",
     "Buffer/Lifter 叫料请求。Buffer 的 param 为数组，Lifter 的 param 为对象。",
     {"reqCode": "call-1", "reqTime": "2026-12-15 17:20:00", "deviceType": "02", "deviceId": "01",
      "param": [{"portId": "0201FD2", "loadType": "1", "floors": [
          {"floor": "1", "taskCall": "None", "materialType": "None"},
          {"floor": "2", "taskCall": "TestOk", "materialType": "Vulcan"}]}]}),
    ("POST", "/api/v1/mcs/notify/deviceStatusChange", "设备通知", "设备状态变化",
     "设备全量状态同步，roller/buffer/lifter 的 param 结构不同。",
     {"reqCode": "status-1", "reqTime": "2026-12-15 17:20:00", "deviceType": "01", "deviceId": "01",
      "param": {"readUsableStatus": "1", "readProductStatus": {"upperFloor": "2", "lowerFloor": "2"}}}),
    ("POST", "/api/v1/mcs/notify/deviceTaskCallback", "设备通知", "设备任务状态回调",
     "设备任务状态变化回调，taskStatus=7 表示对接完成。",
     {"reqCode": "cb-1", "reqTime": "2026-12-15 17:20:00", "deviceType": "01", "deviceId": "01",
      "param": {"floor": "2", "loadType": "1", "taskCode": "Down20112345678",
                "taskStatus": "7", "productStatus": "1"}}),
    ("POST", "/api/v1/mcs/notify/deviceHeartbeat", "设备通知", "设备心跳",
     "设备 PLC 心跳，readAliveCount 在顶层。",
     {"reqCode": "hb-1", "reqTime": "2026-12-15 17:20:00", "deviceType": "01", "deviceId": "01",
      "readAliveCount": "10"}),
    ("POST", "/api/v1/mcs/notify/midwareHeartbeat", "设备通知", "中间件心跳",
     "设备中间件心跳。",
     {"reqCode": "hb-2", "reqTime": "2026-12-15 17:20:00", "deviceType": "01", "deviceId": "01"}),
    ("POST", "/api/v1/mcs/notify/deviceWarningAlarm", "设备通知", "设备告警上报",
     "设备告警/警告上报，16 位二进制字符串。",
     {"reqCode": "wa-1", "reqTime": "2026-12-15 17:20:00", "deviceType": "01", "deviceId": "01",
      "param": {"writeWarningCode1": "0000000000000000", "writeAlarmCode1": "0000000000000000",
                "readWarningCode1": "0000000000000000", "readWarningCode2": "0000000000000000",
                "readAlarmCode1": "0000000000000001", "readAlarmCode2": "0000000000000000"}}),
    ("POST", "/api/v1/mcs/notify/leaveRepairArea", "设备通知", "离开维修区确认",
     "roller 离开人工维修区后通知 MCS 继续 AGV 任务。",
     {"reqCode": "leave-1", "reqTime": "2026-12-15 17:20:00", "deviceType": "01", "deviceId": "01",
      "readProductStatus": {"upperFloor": "2", "lowerFloor": "2"}}),
    ("POST", "/api/v1/mcs/notify/deviceAutoOnline", "设备通知", "设备自动上线",
     "roller 自动上线状态上报。",
     {"reqCode": "ao-1", "reqTime": "2026-12-15 17:20:00", "deviceType": "01", "deviceId": "01",
      "readAutoOnline": "1"}),

    # Manual / PLC
    ("POST", "/api/v1/mcs/manual/taskRecover", "人工操作", "任务恢复（超时/人工处理）",
     "处理 DockingTimeOut 主任务，更新 roller 产品状态并取消 RCS/子任务。",
     {"reqCode": "rec-1", "reqTime": "2026-12-15 17:20:00", "deviceType": "01", "deviceId": "01",
      "upperFloor": {"loadType": "1", "taskCode": "", "taskStatus": "7", "productStatus": "1"},
      "lowerFloor": {"loadType": "1", "taskCode": "", "taskStatus": "7", "productStatus": "1"}}),
    ("POST", "/api/v1/mcs/manual/taskNextStationChange", "人工操作", "人工选择下一工站",
     "nextStationType: 1 -> WaitTest（Buffer 方向），2 -> TestOk（Lifter 方向）。",
     {"reqCode": "nsc-1", "reqTime": "2026-12-15 17:20:00", "deviceType": "01", "deviceId": "01",
      "floor": "2", "nextStationType": "2", "materialType": "1"}),
    ("POST", "/api/v1/mcs/plc/autoTaskAbort", "PLC", "Lifter任务中断",
     "param.taskCode 为 tcs_task_id，autoTaskAbort 写入 main_task.task_cancel_status。",
     {"reqCode": "abort-1", "reqTime": "2026-12-15 17:20:00", "deviceType": "03", "deviceId": "01",
      "param": {"taskCode": "tcs-task-id", "autoTaskAbort": "2"}}),

    # WebUI device
    ("GET", "/api/v1/webUI/device/getRollerList", "WebUI设备", "获取滚筒列表", None, None),
    ("POST", "/api/v1/webUI/device/updateRollerList", "WebUI设备", "更新滚筒列表", "更新滚筒信息。", {}),
    ("POST", "/api/v1/webUI/device/updateRollerIPOrLocation", "WebUI设备", "更新滚筒IP或位置", "更新滚筒 IP 或绑定位置/AGV。", {}),
    ("POST", "/api/v1/webUI/device/updateRollerLimit", "WebUI设备", "更新滚筒任务数量限制", "更新滚筒四种任务数量限制。", {}),
    ("POST", "/api/v1/webUI/device/updateRollerProductType", "WebUI设备", "更新滚筒物料类型", "1: Vulcan，2: Umbriel。", {}),
    ("GET", "/api/v1/webUI/device/getBufferList", "WebUI设备", "获取Buffer列表", None, None),
    ("POST", "/api/v1/webUI/device/updateBufferList", "WebUI设备", "更新Buffer列表", "更新 Buffer 信息。", {}),
    ("POST", "/api/v1/webUI/device/updateBufferIpOrLocation", "WebUI设备", "更新Buffer IP或位置", "更新 Buffer IP 或料口位置。", {}),
    ("GET", "/api/v1/webUI/device/getFALocation", "WebUI设备", "获取维修区位置", None, None),
    ("POST", "/api/v1/webUI/device/updateFALocation", "WebUI设备", "更新维修区位置", "更新两个维修区位置。", {}),
    ("GET", "/api/v1/webUI/device/getLiferList", "WebUI设备", "获取Lifter列表", None, None),
    ("POST", "/api/v1/webUI/device/updateLifterList", "WebUI设备", "更新Lifter列表", "更新 Lifter 信息。", {}),
    ("POST", "/api/v1/webUI/device/updateLifterIpOrLocation", "WebUI设备", "更新Lifter IP或位置", "更新 Lifter IP 或料口位置。", {}),

    # WebUI task
    ("POST", "/api/v1/webUI/task/getMainTaskList", "WebUI任务", "获取主任务列表", "按 taskID/agvID 过滤主任务。", {}),
    ("POST", "/api/v1/webUI/task/resetMainTaskList", "WebUI任务", "重置主任务", "前端手动取消主任务并解锁。", {}),
    ("GET", "/api/v1/webUI/task/getTimeLimit", "WebUI任务", "获取超时时间限制", None, None),
    ("POST", "/api/v1/webUI/task/updateTimeLimit", "WebUI任务", "更新超时时间限制", "limitType: 1移动/2对接/3Raw-Dispatched/4AGVRecover；limitTime 单位分钟。", {}),

    # WebUI alarm
    ("GET", "/api/v1/webUI/alarm/getAlarmList", "WebUI告警", "获取告警列表", None, None),
]


def _response_schema():
    return {"type": "object", "properties": GENERIC_RESPONSE_SCHEMA["properties"], "additionalProperties": True}


def _operation(method, path, summary, description, example):
    op = {
        "summary": summary,
        "description": description or summary,
        "responses": {
            "200": {
                "description": "成功",
                "content": {"application/json": {"schema": _response_schema()}},
            }
        },
        "tags": [description]
    }
    return op


def build():
    paths = {}
    tags = []
    for method, path, tag, summary, description, example in ENDPOINTS:
        if tag not in tags:
            tags.append(tag)
        op = {
            "summary": summary,
            "description": description or summary,
            "tags": [tag],
            "responses": {
                "200": {
                    "description": "成功",
                    "content": {
                        "application/json": {
                            "schema": {
                                "type": "object",
                                "properties": {
                                    "reqCode": {"type": "string"},
                                    "code": {"type": "string"},
                                    "message": {"type": "string"},
                                    "data": {},
                                },
                            }
                        }
                    },
                }
            },
        }
        if method == "GET":
            op["parameters"] = [
                {"name": "reqCode", "in": "query", "required": False, "schema": {"type": "string"}}
            ]
        else:
            content = {"schema": {"type": "object"}}
            if example is not None:
                content["example"] = example
            op["requestBody"] = {"required": False, "content": {"application/json": content}}
        paths.setdefault(path, {})[method.lower()] = op
    spec = {
        "openapi": "3.0.3",
        "info": {
            "title": "默认模块",
            "version": "1.0.0",
            "description": "pod2 中间件接口（由回归测试脚本生成）",
        },
        "tags": [{"name": tag} for tag in tags],
        "paths": paths,
    }
    OUT.write_text(json.dumps(spec, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"wrote {OUT} ({len(ENDPOINTS)} endpoints)")


if __name__ == "__main__":
    build()
