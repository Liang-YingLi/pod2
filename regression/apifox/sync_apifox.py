#!/usr/bin/env python3
"""Create/update the pod2 regression assets in Apifox (AI branch).

Usage:
    python regression/apifox/sync_apifox.py

The script is intentionally idempotent:
  * endpoints are imported or created when the branch is missing OpenAPI endpoints
  * test cases are matched by name and updated (or created)
  * the regression scenario is recreated from the current test cases
"""
from __future__ import annotations

import json
import os
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / "harness"))
sys.path.insert(0, str(HERE))

import common  # noqa: E402
import build_openapi  # noqa: E402

PROJECT = common.APIFOX_PROJECT
BRANCH = common.APIFOX_BRANCH
ENV_NAME = "本地回归-127.0.0.1"
ENV_BASE_URL = common.POD2_BASE
DB_CONN_NAME = "pod2_regression MySQL"
SCENARIO_NAME = "业务回归-主链路与接口校验"
SCENARIO_DESCRIPTION = (
    "覆盖Buffer上/下层OK出料、NG出料与维修区取走、组装线Lifter单/双层供料、"
    "Buffer入料、包装线Lifter单/双层入料与双层握手，并校验任务/设备/AGV状态、"
    "等待区状态、回待命点以及WebUI接口与MySQL最终状态"
)
SCENARIO_FOLDER = "回归测试"
SCENARIO_KEY = "business_main"
MULTI_AGV_SCENARIO_KEY = "multi_agv"
MULTI_AGV_SCENARIO_NAME = "多AGV并发-双roller实例"
MULTI_AGV_SCENARIO_DESCRIPTION = (
    "需要以2台真实roller_pi启动测试环境；发送两个并行叫料请求，"
    "校验两个任务分别由不同AGV执行、执行时间重叠、全部完成后设备/AGV/worker状态正确"
)
CATEGORY_POSITIVE = 15230440
SERVICE_NAME = "pod2_regression"

AUTH_LOGIN_CASE = "回归-鉴权-管理员登录-含校验"
AUTH_PROFILE_CASE = "回归-鉴权-当前用户信息-含校验"
AUTH_USER_LIST_CASE = "回归-鉴权-用户列表-含校验"
ACTIVE_ALARM_CASE = "回归-告警-活跃告警列表-含校验"

SINGLE_SCENARIO_ORDER = [
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-业务主链路-Buffer下料到Roller完成-含DB校验"),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-业务主链路-Roller交付Lifter完成-含DB校验"),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-业务主链路-组装线Lifter单层供料-等待Buffer入料-含DB校验"),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-业务主链路-Buffer入料FG1单层-含DB校验"),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-业务主链路-NG物料维修-维修点取走-含DB校验"),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-业务主链路-组装线Lifter双层供料-双层握手-含DB校验"),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-业务主链路-Buffer入料FG1双层-含DB校验"),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-业务主链路-Buffer下层OK出料-含DB校验"),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-业务主链路-Buffer上层OK出料-含DB校验"),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-业务主链路-包装线Lifter双层入料-双层握手-含DB校验"),
    ("GET", "/api/v1/webUI/device/getRollerList", "回归-获取滚筒列表-含DB校验"),
    ("GET", "/api/v1/webUI/device/getBufferList", "回归-获取Buffer列表-含DB校验"),
    ("GET", "/api/v1/webUI/device/getLiferList", "回归-获取Lifter列表-含DB校验"),
    ("GET", "/api/v1/webUI/device/getFALocation", "回归-获取维修区位置-含DB校验"),
    ("GET", "/api/v1/webUI/task/getTimeLimit", "回归-超时配置查询-含DB校验"),
    ("GET", "/api/v1/webUI/alarm/getAlarmList", "回归-获取告警列表-含DB校验"),
    ("POST", "/api/v1/webUI/task/getMainTaskList", "回归-主任务列表-流程完成后-含DB校验"),
    ("POST", "/api/v1/webUI/auth/login", AUTH_LOGIN_CASE),
    ("GET", "/api/v1/webUI/auth/profile", AUTH_PROFILE_CASE),
    ("GET", "/api/v1/webUI/user/list", AUTH_USER_LIST_CASE),
    ("GET", "/api/v1/webUI/alarm/getActiveAlarmList", ACTIVE_ALARM_CASE),
]

MULTI_AGV_SCENARIO_ORDER = [
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-多AGV并发-Buffer出料请求"),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", "回归-多AGV并发-组装线供料-双AGV并发校验"),
]

ALL_DEVICES_SCENARIO_KEY = "all_devices"
ALL_DEVICES_SCENARIO_NAME = "全设备在线与Buffer/Lifter全量任务"
ALL_DEVICES_SCENARIO_DESCRIPTION = (
    "使用数据库中的全部设备：12台真实roller_pi、8台buffer、3台lifter同时在线；"
    "8台Buffer并发出料后，3台Lifter再同时执行，覆盖所有设备并校验任务/AGV状态"
)
LOCK_COMPETITION_SCENARIO_KEY = "lock_competition"
LOCK_COMPETITION_SCENARIO_NAME = "锁竞争-两台可用AGV"
LOCK_COMPETITION_SCENARIO_DESCRIPTION = (
    "12台roller/AGV和全部buffer/lifter在线，但其中10台AGV预先锁定、仅2台可用；"
    "提交3个任务形成竞争、再提交1个接料任务释放AGV，验证不会重复占用同一AGV"
)
PRIORITY_FIELDS_SCENARIO_KEY = "priority_fields"
PRIORITY_FIELDS_SCENARIO_NAME = "优先级字段与传递校验"
PRIORITY_FIELDS_SCENARIO_DESCRIPTION = (
    "提交NG(优先级3)、双层(优先级2)、单层(优先级1)任务，校验main_task和agv_task的priority字段；"
    "当前用例不校验AGV调度顺序"
)

ALL_DEVICES_ONLINE_CASE = "回归-全设备-12滚筒8Buffer3Lifter在线-含DB校验"
ALL_DEVICES_BUFFER_CASE_NAMES = [f"回归-全设备-Buffer{index:02d}出料请求" for index in range(1, 9)]
ALL_DEVICES_STAGE1_CASE = "回归-全设备-8台Buffer并发校验-含DB校验"
ALL_DEVICES_LIFTER_CASE_NAMES = [
    "回归-全设备-Lifter03供料请求",
    "回归-全设备-Lifter04供料请求",
    "回归-全设备-Lifter01接料请求",
]
ALL_DEVICES_STAGE2_CASE = "回归-全设备-3台Lifter并发校验-含DB校验"
ALL_DEVICES_SCENARIO_ORDER = [
    ("GET", "/api/v1/webUI/device/getRollerList", ALL_DEVICES_ONLINE_CASE),
    *[
        ("POST", "/api/v1/mcs/notify/deviceCallRequest", name)
        for name in ALL_DEVICES_BUFFER_CASE_NAMES
    ],
    ("GET", "/api/v1/webUI/device/getRollerList", ALL_DEVICES_STAGE1_CASE),
    *[
        ("POST", "/api/v1/mcs/notify/deviceCallRequest", name)
        for name in ALL_DEVICES_LIFTER_CASE_NAMES
    ],
    ("GET", "/api/v1/webUI/device/getRollerList", ALL_DEVICES_STAGE2_CASE),
]

LOCK_SCENARIO_PRECONDITION_CASE = "回归-锁竞争-两AGV可用十AGV锁定-含DB校验"
LOCK_SCENARIO_REQUEST_CASES = [
    "回归-锁竞争-Buffer01出料请求",
    "回归-锁竞争-Lifter03供料请求",
    "回归-锁竞争-Buffer02出料请求",
]
LOCK_SCENARIO_INTERMEDIATE_CASE = "回归-锁竞争-三任务两AGV竞争校验-含DB校验"
LOCK_SCENARIO_RELEASE_CASE = "回归-锁竞争-Lifter01接料请求"
LOCK_SCENARIO_VALIDATION_CASE = "回归-锁竞争-释放后四任务全部完成-含DB校验"
LOCK_COMPETITION_SCENARIO_ORDER = [
    ("GET", "/api/v1/webUI/device/getRollerList", LOCK_SCENARIO_PRECONDITION_CASE),
    *[
        ("POST", "/api/v1/mcs/notify/deviceCallRequest", name)
        for name in LOCK_SCENARIO_REQUEST_CASES
    ],
    ("GET", "/api/v1/webUI/device/getRollerList", LOCK_SCENARIO_INTERMEDIATE_CASE),
    ("POST", "/api/v1/mcs/notify/deviceCallRequest", LOCK_SCENARIO_RELEASE_CASE),
    ("GET", "/api/v1/webUI/device/getRollerList", LOCK_SCENARIO_VALIDATION_CASE),
]

PRIORITY_FIELDS_REQUEST_CASES = [
    "回归-优先级-NG任务请求",
    "回归-优先级-双层任务请求",
    "回归-优先级-单层任务请求",
]
PRIORITY_FIELDS_VALIDATION_CASE = "回归-优先级-优先级字段与传递校验-含DB校验"
PRIORITY_FIELDS_SCENARIO_ORDER = [
    *[
        ("POST", "/api/v1/mcs/notify/deviceCallRequest", name)
        for name in PRIORITY_FIELDS_REQUEST_CASES
    ],
    ("GET", "/api/v1/webUI/device/getRollerList", PRIORITY_FIELDS_VALIDATION_CASE),
]

WORK_DIR = HERE.parent / "runtime" / "apifox-sync"
WORK_DIR.mkdir(parents=True, exist_ok=True)


# --------------------------------------------------------------------------- CLI helpers
def _extract_json(text: str):
    start = text.find("{")
    if start < 0:
        raise ValueError(f"no JSON object in CLI output: {text[:500]}")
    value, _ = json.JSONDecoder().raw_decode(text[start:])
    return value


def apifox(args: list[str], *, allow_fail: bool = False):
    code, out = common.run_apifox(args)
    try:
        result = _extract_json(out)
    except Exception as exc:  # noqa: BLE001
        raise RuntimeError(f"apifox {' '.join(args)} did not return JSON (exit {code}):\n{out}") from exc
    if not result.get("success") and not allow_fail:
        raise RuntimeError(f"apifox {' '.join(args)} failed: {result.get('error')}\n{out}")
    return result


def temp_json(name: str, payload: dict) -> Path:
    path = WORK_DIR / f"{name}.json"
    path.write_text(json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    return path


# --------------------------------------------------------------------------- project resources
def ensure_environment() -> int:
    data = apifox(["environment", "list", "--project", str(PROJECT)]).get("data", [])
    for item in data:
        if item.get("name") == ENV_NAME:
            return int(item["id"])
    result = apifox([
        "environment", "create", ENV_NAME,
        "--project", str(PROJECT), "--base-url", ENV_BASE_URL,
    ])
    return int(result["data"]["id"])


def ensure_db_connection() -> int:
    data = apifox(["database-connection", "list", "--project", str(PROJECT)]).get("data", [])
    for item in data:
        if item.get("name") == DB_CONN_NAME:
            return int(item["id"])
    payload = {
        "name": DB_CONN_NAME,
        "type": "mysql",
        "description": "本地回归隔离库 pod2_regression",
        "configs": {
            "default": {
                "host": common.db_settings()["host"],
                "port": str(common.db_settings()["port"]),
                "username": common.db_settings()["user"],
                "password": common.db_settings()["password"],
                "database": common.TEST_DB,
            }
        },
    }
    path = temp_json("create-db-connection", payload)
    result = apifox(["database-connection", "create", "--project", str(PROJECT), "--file", str(path)])
    return int(result["data"]["id"])


def endpoint_map() -> dict[tuple[str, str], int]:
    result = apifox([
        "endpoint", "list", "--project", str(PROJECT), "--branch", BRANCH, "--page-size", "500",
    ])
    return {
        (str(item["method"]).upper(), item["path"]): int(item["id"])
        for item in result.get("data", [])
    }


def ensure_endpoints() -> dict[tuple[str, str], int]:
    spec_path = HERE / "openapi.json"
    if not spec_path.exists():
        build_openapi.build()
    spec = json.loads(spec_path.read_text(encoding="utf-8"))
    required = {
        (method.upper(), path)
        for path, operations in spec["paths"].items()
        for method in operations
    }
    current = endpoint_map()
    missing = required - set(current)
    if not current:
        apifox([
            "import", "--project", str(PROJECT), "--branch", BRANCH,
            "--format", "openapi", "--file", str(spec_path),
        ])
        current = endpoint_map()
        missing = required - set(current)
    elif missing:
        for method, path in sorted(missing):
            operation = spec["paths"][path][method.lower()]
            payload = {
                "name": operation.get("summary") or f"{method} {path}",
                "type": "http",
                "method": method.lower(),
                "path": path,
                "description": operation.get("description") or "",
                "tags": operation.get("tags") or [],
            }
            file_path = temp_json(
                f"endpoint-{method.lower()}-{abs(hash(path))}", payload
            )
            apifox([
                "endpoint", "create", "--project", str(PROJECT), "--branch", BRANCH,
                "--file", str(file_path),
            ])
        current = endpoint_map()
        missing = required - set(current)
    if missing:
        raise RuntimeError(f"Apifox endpoints still missing after sync: {sorted(missing)}")
    return {key: current[key] for key in required}


def ensure_branch_writable() -> None:
    result = apifox(["branch", "list", "--project", str(PROJECT), "--type", "all"])
    branch = next(
        (item for item in result.get("data", []) if item.get("name") == BRANCH),
        None,
    )
    if branch is None:
        raise RuntimeError(f"Apifox branch not found: {BRANCH}")
    if branch.get("isArchived") or branch.get("automationLifecycleStatus") == "ARCHIVED":
        raise RuntimeError(
            f"Apifox branch {BRANCH} is archived and read-only; "
            "restore it in Apifox or switch APIFOX_BRANCH/common.APIFOX_BRANCH to a writable branch"
        )


# --------------------------------------------------------------------------- test cases
def assertion(name: str, subject: str, comparison: str, value: str = "", path: str = "") -> dict:
    return {
        "type": "assertion",
        "data": {
            "name": name,
            "subject": subject,
            "comparison": comparison,
            "value": value,
            "path": path,
        },
        "defaultEnable": True,
        "enable": True,
    }


def response_check(name: str, path: str, value: str) -> dict:
    return assertion(name, "responseJson", "equal", value, path)


def http_200() -> dict:
    return assertion("HTTP 200", "httpCode", "equal", "200", "")


def db_check(name: str, sql: str, variable: str, expected: str = "OK") -> list[dict]:
    return [
        {
            "type": "database",
            "data": {
                "name": name,
                "type": "mysql",
                "connectionId": int(common.load_apifox_ids().get("dbConnectionId", common.APIFOX_DB_CONNECTION)),
                "expression": sql,
                "extractors": [{"variableName": variable, "variableType": "local", "jsonPath": "$[0].result"}],
                "printResults": True,
            },
            "defaultEnable": True,
            "enable": True,
        },
        assertion(f"DB校验-{name}", "local", "equal", expected, variable),
    ]


def ok_sql(where: str, *, table: str, exact_one: bool = True) -> str:
    condition = "COUNT(*) = 1" if exact_one else "COUNT(*) > 0"
    return (
        f"SELECT IF({condition}, 'OK', CONCAT('FAIL:', COUNT(*))) AS result "
        f"FROM {table} WHERE {where}"
    )


def count_sql(expected: int, table: str, where: str = "1=1") -> str:
    return (
        f"SELECT IF(COUNT(*) = {expected}, 'OK', CONCAT('FAIL:', COUNT(*))) AS result "
        f"FROM {table} WHERE {where}"
    )


def post_with_delay(delay_ms: int, checks: list[tuple[str, str, str]]) -> list[dict]:
    post = [
        http_200(),
        response_check("接口code=0", "$.code", "0"),
        {"type": "delay", "data": delay_ms, "defaultEnable": True, "enable": True},
    ]
    for name, sql, variable in checks:
        post.extend(db_check(name, sql, variable))
    return post


def make_body(payload: dict | None) -> dict:
    if payload is None:
        return {"type": "none"}
    return {"type": "application/json", "data": json.dumps(payload, ensure_ascii=False)}


def make_test_case(name: str, endpoint: tuple[str, str], *, body=None, query: list | None = None,
                   post: list | None = None, endpoint_ids: dict | None = None) -> dict:
    if endpoint_ids is None:
        raise ValueError("endpoint_ids is required")
    method, path = endpoint
    endpoint_id = endpoint_ids.get((method.upper(), path))
    if endpoint_id is None:
        raise RuntimeError(f"endpoint {method} {path} not found in Apifox")
    headers = []
    if path.startswith("/api/v1/webUI/") and path != "/api/v1/webUI/auth/login":
        headers.append({
            "name": "Authorization",
            "value": "Bearer {{authToken}}",
            "type": "string",
            "enable": True,
        })
    return {
        "name": name,
        "categoryId": CATEGORY_POSITIVE,
        "apiDetailId": endpoint_id,
        "method": method.lower(),
        "path": path,
        "parameters": {
            "query": query or [],
            "path": [],
            "header": headers,
            "cookie": [],
        },
        "commonParameters": {},
        "requestBody": make_body(body),
        "preProcessors": [],
        "postProcessors": post or [],
        "tagIds": [],
    }


def q(name: str, value: str) -> dict:
    return {"name": name, "value": value, "type": "string", "enable": True}


def desired_test_cases(ids: dict) -> list[dict]:
    endpoint_ids = {
        (key.split(" ", 1)[0], key.split(" ", 1)[1]): value
        for key, value in ids["endpointIds"].items()
    }

    buffer_down_body = {
        "reqCode": "reg-business-down",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "02",
        "deviceId": "01",
        "param": [{
            "portId": "0201FD2",
            "loadType": "1",
            "floors": [
                {"floor": "1", "taskCall": "None", "materialType": "None"},
                {"floor": "2", "taskCall": "TestOk", "materialType": "Vulcan"},
            ],
        }],
    }

    db_checks = [
        ("main_task已完成", ok_sql(
            "status='Finished' AND task_type='Down' AND caller='Buffer' AND device_id='01' "
            "AND port_id='0201FD2' AND agv_id='2194' AND roller_id='01'", table="main_task"),
         "db_main_finished"),
        ("roller_task已完成", ok_sql(
            "roller_task_status='Finished' AND finish_floors LIKE '%\"finishStatus\":\"finish\"%'",
            table="roller_task"), "db_roller_finished"),
        ("tcs_task已完成", ok_sql(
            "port_task_status='Finished' AND finish_floors LIKE '%\"finishStatus\":\"finish\"%'",
            table="tcs_task"), "db_tcs_finished"),
        ("agv_task已完成", ok_sql(
            "task_status='Finished' AND agv_code='2194' AND task_type='Down'", table="agv_task"),
         "db_agv_finished"),
        ("料口需求已清空并解锁", ok_sql(
            "port_id='0201FD2' AND status=-1 AND `lock`=-1 "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'", table="port"),
         "db_port_cleared"),
        ("AGV已解锁", ok_sql("agv_id='2194' AND `lock`=-1", table="agv"), "db_agv_unlocked"),
        ("Worker已恢复空闲", ok_sql("worker_id='2194' AND status='Waiting'", table="worker"),
         "db_worker_waiting"),
        ("Roller已收到物料", ok_sql(
            "roller_id='01' AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%'",
            table="roller"), "db_roller_material"),
        ("没有产生重复主任务", ok_sql("1=1", table="main_task"), "db_main_count"),
    ]

    e2e_post = [
        http_200(),
        response_check("接口code=0", "$.code", "0"),
        {"type": "delay", "data": 12000, "defaultEnable": True, "enable": True},
    ]
    for name, sql, variable in db_checks:
        e2e_post.extend(db_check(name, sql, variable))

    cases = []
    cases.append(make_test_case(
        "回归-业务主链路-Buffer下料到Roller完成-含DB校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=buffer_down_body, post=e2e_post, endpoint_ids=endpoint_ids,
    ))

    lifter_up_body = {
        "reqCode": "reg-business-lifter-up",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "03",
        "deviceId": "01",
        "param": {
            "portId": "0301FG1",
            "loadType": "2",
            "callFloor": "1",
            "materialType": "1",
        },
    }
    lifter_checks = [
        ("main_task交付完成", ok_sql(
            "status='Finished' AND task_type='Give' AND caller='Lifter' AND device_id='01' "
            "AND port_id='0301FG1' AND agv_id='2194' AND roller_id='01'", table="main_task"),
         "db_lifter_main_finished"),
        ("roller_task交付完成", ok_sql(
            "roller_task_type='Give' AND roller_task_status='Finished' "
            "AND finish_floors LIKE '%\"finishStatus\":\"finish\"%'", table="roller_task"),
         "db_lifter_roller_finished"),
        ("tcs_task交付完成", ok_sql(
            "device_type='Lifter' AND port_task_status='Finished' "
            "AND finish_floors LIKE '%\"finishStatus\":\"finish\"%'", table="tcs_task"),
         "db_lifter_tcs_finished"),
        ("agv_task交付完成", ok_sql(
            "task_status='Finished' AND task_type='Give' AND agv_code='2194'", table="agv_task"),
         "db_lifter_agv_finished"),
        ("Roller物料已清空", ok_sql(
            "roller_id='01' AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'", table="roller"),
         "db_lifter_roller_cleared"),
        ("Lifter料口需求已清空并解锁", ok_sql(
            "port_id='0301FG1' AND status=-1 AND `lock`=-1 "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'", table="port"),
         "db_lifter_port_cleared"),
        ("AGV已解锁", ok_sql("agv_id='2194' AND `lock`=-1", table="agv"), "db_lifter_agv_unlocked"),
        ("Worker已恢复空闲", ok_sql("worker_id='2194' AND status='Waiting'", table="worker"),
         "db_lifter_worker_waiting"),
    ]
    e2e_post2 = [
        http_200(),
        response_check("接口code=0", "$.code", "0"),
        {"type": "delay", "data": 12000, "defaultEnable": True, "enable": True},
    ]
    for name, sql, variable in lifter_checks:
        e2e_post2.extend(db_check(name, sql, variable))
    e2e_post2.extend(db_check(
        "两条业务主任务无重复",
        "SELECT IF(COUNT(*)=2, 'OK', CONCAT('FAIL:', COUNT(*))) AS result FROM main_task",
        "db_lifter_task_count",
    ))
    cases.append(make_test_case(
        "回归-业务主链路-Roller交付Lifter完成-含DB校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=lifter_up_body, post=e2e_post2, endpoint_ids=endpoint_ids,
    ))

    assembly_single_body = {
        "reqCode": "reg-assembly-single",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "03",
        "deviceId": "03",
        "param": {
            "portId": "0303FD1",
            "loadType": "1",
            "callFloor": "1",
            "materialType": "1",
        },
    }
    assembly_single_checks = [
        ("组装线单层供料主任务完成", ok_sql(
            "status='Finished' AND task_type='Down' AND caller='Lifter' AND device_id='03' "
            "AND port_id='0303FD1' AND agv_id='2194' AND roller_id='01' AND port_floor=2 "
            "AND execute_floors LIKE '%\"floor\":\"2\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%'",
            table="main_task"), "db_asm_single_main"),
        ("组装线单层tcs_task完成", ok_sql(
            "device_type='Lifter' AND device_id='03' AND port_task_status='Finished' "
            "AND finish_floors LIKE '%\"floor\":\"2\",\"finishStatus\":\"finish\"%'",
            table="tcs_task"), "db_asm_single_tcs"),
        ("组装线料口已清空并解锁", ok_sql(
            "port_id='0303FD1' AND status=-1 AND `lock`=-1 "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="port"), "db_asm_single_port"),
        ("Roller上层等待Buffer入料", ok_sql(
            "roller_id='01' AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%' "
            "AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%'",
            table="roller"), "db_asm_single_wait"),
        ("AGV已解锁", ok_sql("agv_id='2194' AND `lock`=-1", table="agv"),
         "db_asm_single_agv"),
        ("Worker已恢复空闲", ok_sql("worker_id='2194' AND status='Waiting'", table="worker"),
         "db_asm_single_worker"),
        ("组装线单层供料后主任务总数", count_sql(3, "main_task"), "db_asm_single_count"),
    ]
    cases.append(make_test_case(
        "回归-业务主链路-组装线Lifter单层供料-等待Buffer入料-含DB校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=assembly_single_body,
        post=post_with_delay(20000, assembly_single_checks),
        endpoint_ids=endpoint_ids,
    ))

    buffer_in_single_body = {
        "reqCode": "reg-buffer-in-single",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "02",
        "deviceId": "01",
        "param": [{
            "portId": "0201FG1",
            "loadType": "2",
            "floors": [
                {"floor": "1", "taskCall": "None", "materialType": "None"},
                {"floor": "2", "taskCall": "WaitTest", "materialType": "Vulcan"},
            ],
        }],
    }
    buffer_in_single_checks = [
        ("Buffer单层入料主任务完成", ok_sql(
            "status='Finished' AND task_type='Give' AND caller='Buffer' AND device_id='01' "
            "AND port_id='0201FG1' AND agv_id='2194' AND roller_id='01' AND port_floor=2 "
            "AND execute_floors LIKE '%\"floor\":\"2\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%'",
            table="main_task"), "db_buf_in_single_main"),
        ("Buffer入料口已清空并解锁", ok_sql(
            "port_id='0201FG1' AND status=-1 AND `lock`=-1 "
            "AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="port"), "db_buf_in_single_port"),
        ("Roller双层均为空", ok_sql(
            "roller_id='01' AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="roller"), "db_buf_in_single_roller"),
        ("AGV已解锁", ok_sql("agv_id='2194' AND `lock`=-1", table="agv"),
         "db_buf_in_single_agv"),
        ("Worker已恢复空闲", ok_sql("worker_id='2194' AND status='Waiting'", table="worker"),
         "db_buf_in_single_worker"),
        ("Buffer单层入料后主任务总数", count_sql(4, "main_task"), "db_buf_in_single_count"),
    ]
    cases.append(make_test_case(
        "回归-业务主链路-Buffer入料FG1单层-含DB校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=buffer_in_single_body,
        post=post_with_delay(20000, buffer_in_single_checks),
        endpoint_ids=endpoint_ids,
    ))

    ng_body = {
        "reqCode": "reg-ng-upper",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "02",
        "deviceId": "01",
        "param": [{
            "portId": "0201FD2",
            "loadType": "1",
            "floors": [
                {"floor": "1", "taskCall": "None", "materialType": "None"},
                {"floor": "2", "taskCall": "TestNg", "materialType": "Vulcan"},
            ],
        }],
    }
    ng_checks = [
        ("NG维修主任务完成", ok_sql(
            "status='Finished' AND task_type='DownNg' AND caller='Buffer' AND device_id='01' "
            "AND port_id='0201FD2' AND agv_id='2194' AND roller_id='01' AND port_floor=2 "
            "AND execute_floors LIKE '%\"floor\":\"2\",\"taskCall\":\"TestNg\",\"materialType\":\"Vulcan\"%'",
            table="main_task"), "db_ng_main"),
        ("NG agv_task完成", ok_sql(
            "task_type='DownNg' AND task_status='Finished' AND agv_code='2194'",
            table="agv_task"), "db_ng_agv_task"),
        ("维修区状态已结束", count_sql(
            0, "main_task", "status IN ('AgvMovingToRepair','AgvArrivedInRepair')"),
         "db_ng_left_repair"),
        ("NG任务后Roller双层均为空", ok_sql(
            "roller_id='01' AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="roller"), "db_ng_roller"),
        ("NG料口已清空并解锁", ok_sql(
            "port_id='0201FD2' AND status=-1 AND `lock`=-1 "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="port"), "db_ng_port"),
        ("AGV已解锁", ok_sql("agv_id='2194' AND `lock`=-1", table="agv"), "db_ng_agv"),
        ("Worker已恢复空闲", ok_sql("worker_id='2194' AND status='Waiting'", table="worker"),
         "db_ng_worker"),
        ("维修区计数已回落",
         "SELECT IF(COALESCE(SUM(task_num),0)=0, 'OK', CONCAT('FAIL:', COALESCE(SUM(task_num),0))) "
         "AS result FROM repair_area",
         "db_ng_repair_area"),
        ("NG维修后主任务总数", count_sql(5, "main_task"), "db_ng_count"),
    ]
    cases.append(make_test_case(
        "回归-业务主链路-NG物料维修-维修点取走-含DB校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=ng_body, post=post_with_delay(20000, ng_checks), endpoint_ids=endpoint_ids,
    ))

    assembly_double_body = {
        "reqCode": "reg-assembly-double",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "03",
        "deviceId": "03",
        "param": {
            "portId": "0303FD1",
            "loadType": "1",
            "callFloor": "2",
            "materialType": "1",
        },
    }
    assembly_double_checks = [
        ("组装线双层供料主任务完成", ok_sql(
            "status='Finished' AND task_type='Down' AND caller='Lifter' AND device_id='03' "
            "AND port_id='0303FD1' AND agv_id='2194' AND roller_id='01' AND port_floor=3 "
            "AND task_cancel_status=1 "
            "AND execute_floors LIKE '%\"floor\":\"1\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%' "
            "AND execute_floors LIKE '%\"floor\":\"2\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%'",
            table="main_task"), "db_asm_double_main"),
        ("组装线双层tcs_task完成", ok_sql(
            "device_type='Lifter' AND device_id='03' AND port_task_status='Finished' "
            "AND finish_floors LIKE '%\"floor\":\"1\",\"finishStatus\":\"finish\"%' "
            "AND finish_floors LIKE '%\"floor\":\"2\",\"finishStatus\":\"finish\"%'",
            table="tcs_task"), "db_asm_double_tcs"),
        ("Roller双层均等待Buffer入料", ok_sql(
            "roller_id='01' "
            "AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%'",
            table="roller"), "db_asm_double_wait"),
        ("组装线料口已清空并解锁", ok_sql(
            "port_id='0303FD1' AND status=-1 AND `lock`=-1 "
            "AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="port"), "db_asm_double_port"),
        ("AGV已解锁", ok_sql("agv_id='2194' AND `lock`=-1", table="agv"),
         "db_asm_double_agv"),
        ("Worker已恢复空闲", ok_sql("worker_id='2194' AND status='Waiting'", table="worker"),
         "db_asm_double_worker"),
        ("组装线双层供料后主任务总数", count_sql(6, "main_task"), "db_asm_double_count"),
    ]
    cases.append(make_test_case(
        "回归-业务主链路-组装线Lifter双层供料-双层握手-含DB校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=assembly_double_body,
        post=post_with_delay(20000, assembly_double_checks),
        endpoint_ids=endpoint_ids,
    ))

    buffer_in_double_body = {
        "reqCode": "reg-buffer-in-double",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "02",
        "deviceId": "01",
        "param": [{
            "portId": "0201FG1",
            "loadType": "2",
            "floors": [
                {"floor": "1", "taskCall": "WaitTest", "materialType": "Vulcan"},
                {"floor": "2", "taskCall": "WaitTest", "materialType": "Vulcan"},
            ],
        }],
    }
    buffer_in_double_checks = [
        ("Buffer双层入料主任务完成", ok_sql(
            "status='Finished' AND task_type='Give' AND caller='Buffer' AND device_id='01' "
            "AND port_id='0201FG1' AND agv_id='2194' AND roller_id='01' AND port_floor=3 "
            "AND execute_floors LIKE '%\"floor\":\"1\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%' "
            "AND execute_floors LIKE '%\"floor\":\"2\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%'",
            table="main_task"), "db_buf_in_double_main"),
        ("Buffer入料口已清空并解锁", ok_sql(
            "port_id='0201FG1' AND status=-1 AND `lock`=-1 "
            "AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="port"), "db_buf_in_double_port"),
        ("Roller双层均为空", ok_sql(
            "roller_id='01' AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="roller"), "db_buf_in_double_roller"),
        ("AGV已解锁", ok_sql("agv_id='2194' AND `lock`=-1", table="agv"),
         "db_buf_in_double_agv"),
        ("Worker已恢复空闲", ok_sql("worker_id='2194' AND status='Waiting'", table="worker"),
         "db_buf_in_double_worker"),
        ("Buffer双层入料后主任务总数", count_sql(7, "main_task"), "db_buf_in_double_count"),
    ]
    cases.append(make_test_case(
        "回归-业务主链路-Buffer入料FG1双层-含DB校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=buffer_in_double_body,
        post=post_with_delay(25000, buffer_in_double_checks),
        endpoint_ids=endpoint_ids,
    ))

    buffer_ok_lower_body = {
        "reqCode": "reg-buffer-ok-lower",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "02",
        "deviceId": "01",
        "param": [{
            "portId": "0201FD2",
            "loadType": "1",
            "floors": [
                {"floor": "1", "taskCall": "TestOk", "materialType": "Vulcan"},
                {"floor": "2", "taskCall": "None", "materialType": "None"},
            ],
        }],
    }
    buffer_ok_lower_checks = [
        ("Buffer下层OK出料主任务完成", ok_sql(
            "status='Finished' AND task_type='Down' AND caller='Buffer' AND device_id='01' "
            "AND port_id='0201FD2' AND agv_id='2194' AND roller_id='01' AND port_floor=1 "
            "AND execute_floors LIKE '%\"floor\":\"1\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%'",
            table="main_task"), "db_buf_ok_lower_main"),
        ("Roller下层收到OK", ok_sql(
            "roller_id='01' "
            "AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="roller"), "db_buf_ok_lower_roller"),
        ("Buffer出料口已清空并解锁", ok_sql(
            "port_id='0201FD2' AND status=-1 AND `lock`=-1 "
            "AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="port"), "db_buf_ok_lower_port"),
        ("AGV已解锁", ok_sql("agv_id='2194' AND `lock`=-1", table="agv"),
         "db_buf_ok_lower_agv"),
        ("Worker已恢复空闲", ok_sql("worker_id='2194' AND status='Waiting'", table="worker"),
         "db_buf_ok_lower_worker"),
        ("Buffer下层OK出料后主任务总数", count_sql(8, "main_task"), "db_buf_ok_lower_count"),
    ]
    cases.append(make_test_case(
        "回归-业务主链路-Buffer下层OK出料-含DB校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=buffer_ok_lower_body,
        post=post_with_delay(20000, buffer_ok_lower_checks),
        endpoint_ids=endpoint_ids,
    ))

    buffer_ok_upper_body = {
        "reqCode": "reg-buffer-ok-upper",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "02",
        "deviceId": "01",
        "param": [{
            "portId": "0201FD2",
            "loadType": "1",
            "floors": [
                {"floor": "1", "taskCall": "None", "materialType": "None"},
                {"floor": "2", "taskCall": "TestOk", "materialType": "Vulcan"},
            ],
        }],
    }
    buffer_ok_upper_checks = [
        ("Buffer上层OK出料任务累计完成", count_sql(
            2, "main_task",
            "status='Finished' AND task_type='Down' AND caller='Buffer' AND device_id='01' "
            "AND port_id='0201FD2' AND agv_id='2194' AND roller_id='01' AND port_floor=2 "
            "AND execute_floors LIKE '%\"floor\":\"2\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%'"),
         "db_buf_ok_upper_main"),
        ("Roller双层均为TestOk", ok_sql(
            "roller_id='01' "
            "AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%'",
            table="roller"), "db_buf_ok_upper_roller"),
        ("Buffer出料口已清空并解锁", ok_sql(
            "port_id='0201FD2' AND status=-1 AND `lock`=-1 "
            "AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="port"), "db_buf_ok_upper_port"),
        ("AGV已解锁", ok_sql("agv_id='2194' AND `lock`=-1", table="agv"),
         "db_buf_ok_upper_agv"),
        ("Worker已恢复空闲", ok_sql("worker_id='2194' AND status='Waiting'", table="worker"),
         "db_buf_ok_upper_worker"),
        ("Buffer上层OK出料后主任务总数", count_sql(9, "main_task"), "db_buf_ok_upper_count"),
    ]
    cases.append(make_test_case(
        "回归-业务主链路-Buffer上层OK出料-含DB校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=buffer_ok_upper_body,
        post=post_with_delay(20000, buffer_ok_upper_checks),
        endpoint_ids=endpoint_ids,
    ))

    lifter_double_body = {
        "reqCode": "reg-lifter-double",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "03",
        "deviceId": "01",
        "param": {
            "portId": "0301FG1",
            "loadType": "2",
            "callFloor": "2",
            "materialType": "1",
        },
    }
    lifter_double_checks = [
        ("包装线双层入料主任务完成", ok_sql(
            "status='Finished' AND task_type='Give' AND caller='Lifter' AND device_id='01' "
            "AND port_id='0301FG1' AND agv_id='2194' AND roller_id='01' AND port_floor=3 "
            "AND task_cancel_status=1 "
            "AND execute_floors LIKE '%\"floor\":\"1\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%' "
            "AND execute_floors LIKE '%\"floor\":\"2\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%'",
            table="main_task"), "db_lifter_double_main"),
        ("包装线双层tcs_task完成", ok_sql(
            "device_type='Lifter' AND device_id='01' AND port_task_status='Finished' "
            "AND finish_floors LIKE '%\"floor\":\"1\",\"finishStatus\":\"finish\"%' "
            "AND finish_floors LIKE '%\"floor\":\"2\",\"finishStatus\":\"finish\"%'",
            table="tcs_task"), "db_lifter_double_tcs"),
        ("Roller双层均为空", ok_sql(
            "roller_id='01' AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="roller"), "db_lifter_double_roller"),
        ("Lifter料口已清空并解锁", ok_sql(
            "port_id='0301FG1' AND status=-1 AND `lock`=-1 "
            "AND floors LIKE '%\"floor\":\"1\",\"taskCall\":\"None\"%' "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"None\"%'",
            table="port"), "db_lifter_double_port"),
        ("AGV已解锁", ok_sql("agv_id='2194' AND `lock`=-1", table="agv"),
         "db_lifter_double_agv"),
        ("Worker已恢复空闲", ok_sql("worker_id='2194' AND status='Waiting'", table="worker"),
         "db_lifter_double_worker"),
        ("包装线双层入料后主任务总数", count_sql(10, "main_task"), "db_lifter_double_count"),
    ]
    cases.append(make_test_case(
        "回归-业务主链路-包装线Lifter双层入料-双层握手-含DB校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=lifter_double_body,
        post=post_with_delay(20000, lifter_double_checks),
        endpoint_ids=endpoint_ids,
    ))

    cases.append(make_test_case(
        "回归-获取滚筒列表-含DB校验",
        ("GET", "/api/v1/webUI/device/getRollerList"),
        query=[q("reqCode", "reg-roller-list")],
        post=[
            http_200(), response_check("接口code=0", "$.code", "0"),
            response_check("滚筒01在线", "$.data[0].rollerStatus", "yes"),
            response_check("滚筒01物料类型", "$.data[0].materialType", "Vulcan"),
            response_check("滚筒01启用", "$.data[0].enableStatus", "1"),
            *db_check("滚筒01状态", ok_sql(
                "roller_id='01' AND usable_status=1 AND enable_status=1 AND material_type_limit=1",
                table="roller"), "db_roller_row"),
            {"type": "delay", "data": 12000, "defaultEnable": True, "enable": True},
            *db_check("AGV已回待命点", ok_sql(
                "agv_id='2194' AND current_position=stay_point_a "
                "AND is_idle_schedule=-1 AND `lock`=-1", table="agv"), "db_agv_standby"),
            *db_check("Worker空闲等待", ok_sql(
                "worker_id='2194' AND status='Waiting'", table="worker"), "db_worker_standby"),
        ],
        endpoint_ids=endpoint_ids,
    ))

    cases.append(make_test_case(
        "回归-获取Buffer列表-含DB校验",
        ("GET", "/api/v1/webUI/device/getBufferList"),
        query=[q("reqCode", "reg-buffer-list")],
        post=[
            http_200(), response_check("接口code=0", "$.code", "0"),
            response_check("Buffer 01", "$.data[0].machineName", "01"),
            response_check("Buffer 01可用", "$.data[0].agvMode", "yes"),
            response_check("Buffer 01启用", "$.data[0].enableStatus", "1"),
            response_check("Buffer 01中间件在线", "$.data[0].midwareRunning", "yes"),
            response_check("Buffer 01 PLC在线", "$.data[0].plcNetStatus", "connected"),
            *db_check("Buffer 01状态", ok_sql(
                "buffer_id='01' AND usable_status=1 AND enable_status=1 "
                "AND mid_ware_net_status=1 AND plc_net_status=1", table="buffer"), "db_buffer_row"),
        ],
        endpoint_ids=endpoint_ids,
    ))

    cases.append(make_test_case(
        "回归-获取Lifter列表-含DB校验",
        ("GET", "/api/v1/webUI/device/getLiferList"),
        query=[q("reqCode", "reg-lifter-list")],
        post=[
            http_200(), response_check("接口code=0", "$.code", "0"),
            response_check("Lifter名称", "$.data[0].machineName", "PK-L001"),
            response_check("Lifter 01可用", "$.data[0].agvMode", "yes"),
            response_check("Lifter 01启用", "$.data[0].enableStatus", "1"),
            response_check("Lifter 01中间件在线", "$.data[0].midwareRunning", "yes"),
            response_check("Lifter 01 PLC在线", "$.data[0].plcNetStatus", "connected"),
            *db_check("Lifter 01状态", ok_sql(
                "lifter_id='01' AND usable_status=1 AND enable_status=1 "
                "AND mid_ware_net_status=1 AND plc_net_status=1", table="lifter"), "db_lifter_row"),
        ],
        endpoint_ids=endpoint_ids,
    ))

    cases.append(make_test_case(
        "回归-获取维修区位置-含DB校验",
        ("GET", "/api/v1/webUI/device/getFALocation"),
        query=[q("reqCode", "reg-fa-location")],
        post=[
            http_200(), response_check("接口code=0", "$.code", "0"),
            response_check("维修区1", "$.data.FALocation1", "244500DD037270"),
            response_check("维修区2", "$.data.FALocation2", "244500DD037270"),
            *db_check("维修区记录",
                      "SELECT IF(COUNT(*)=2, 'OK', CONCAT('FAIL:', COUNT(*))) AS result "
                      "FROM repair_area WHERE repair_location='244500DD037270'",
                      "db_repair_area"),
        ],
        endpoint_ids=endpoint_ids,
    ))

    cases.append(make_test_case(
        "回归-超时配置查询-含DB校验",
        ("GET", "/api/v1/webUI/task/getTimeLimit"),
        query=[q("reqCode", "reg-time-limit")],
        post=[
            http_200(), response_check("接口code=0", "$.code", "0"),
            response_check("移动超时60分钟", "$.data.timeLimitForAgvMoving", "60"),
            response_check("对接超时60分钟", "$.data.timeLimitForDocking", "60"),
            response_check("Raw/Dispatched超时60分钟", "$.data.timeLimitForRawAndDispatched", "60"),
            *db_check("time_limit配置", "SELECT CONCAT_WS(',', time_limit_for_agv_moving, "
                      "time_limit_for_docking, time_limit_for_raw_and_dispatched) AS result "
                      "FROM time_limit WHERE id=1", "db_time_limit", "60,60,60"),
        ],
        endpoint_ids=endpoint_ids,
    ))

    cases.append(make_test_case(
        "回归-获取告警列表-含DB校验",
        ("GET", "/api/v1/webUI/alarm/getAlarmList"),
        query=[q("reqCode", "reg-alarm-list")],
        post=[
            http_200(), response_check("接口code=0", "$.code", "0"),
            *db_check("无设备告警记录",
                      "SELECT IF(COUNT(*)=0, 'OK', CONCAT('FAIL:', COUNT(*))) AS result "
                      "FROM alarm_record", "db_alarm_empty"),
        ],
        endpoint_ids=endpoint_ids,
    ))

    cases.append(make_test_case(
        "回归-主任务列表-流程完成后-含DB校验",
        ("POST", "/api/v1/webUI/task/getMainTaskList"),
        body={},
        post=[
            http_200(), response_check("接口code=0", "$.code", "0"),
            response_check("主任务完成", "$.data[0].taskStatus", "Finished"),
            response_check("任务类型Load", "$.data[0].taskType", "Load"),
            response_check("呼叫方Lifter", "$.data[0].caller", "Lifter"),
            response_check("设备01", "$.data[0].deviceID", "01"),
            response_check("料口0301FG1", "$.data[0].portID", "0301FG1"),
            response_check("AGV2194", "$.data[0].agvID", "2194"),
            response_check("Roller01", "$.data[0].rollerID", "01"),
            response_check("任务内容", "$.data[0].taskContent", "output from assembly lifter"),
            *db_check("主任务最终状态", ok_sql(
                "status='Finished' AND task_type='Give' AND caller='Lifter' AND port_id='0301FG1' "
                "AND agv_id='2194' AND roller_id='01' AND port_floor=3", table="main_task"),
                "db_main_list"),
            *db_check("主任务总数为10",
                      "SELECT IF(COUNT(*)=10, 'OK', CONCAT('FAIL:', COUNT(*))) AS result FROM main_task",
                      "db_main_list_count"),
        ],
        endpoint_ids=endpoint_ids,
    ))

    multi_buffer_body = {
        "reqCode": "reg-multi-buffer",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "02",
        "deviceId": "01",
        "param": [{
            "portId": "0201FD2",
            "loadType": "1",
            "floors": [
                {"floor": "1", "taskCall": "None", "materialType": "None"},
                {"floor": "2", "taskCall": "TestOk", "materialType": "Vulcan"},
            ],
        }],
    }
    cases.append(make_test_case(
        "回归-多AGV并发-Buffer出料请求",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=multi_buffer_body,
        post=[http_200(), response_check("接口code=0", "$.code", "0")],
        endpoint_ids=endpoint_ids,
    ))

    multi_lifter_body = {
        "reqCode": "reg-multi-lifter",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "03",
        "deviceId": "03",
        "param": {
            "portId": "0303FD1",
            "loadType": "1",
            "callFloor": "1",
            "materialType": "1",
        },
    }
    multi_checks = [
        ("两个主任务全部完成", count_sql(2, "main_task", "status='Finished'"),
         "db_multi_finished"),
        ("并发任务分给两台不同AGV",
         "SELECT IF(COUNT(*)=2 AND COUNT(DISTINCT agv_id)=2 "
         "AND SUM(agv_id IN ('2194','2195'))=2, 'OK', "
         "CONCAT('FAIL:', COUNT(*), ',', COUNT(DISTINCT agv_id), ',', "
         "COALESCE(GROUP_CONCAT(DISTINCT agv_id),''))) AS result "
         "FROM main_task WHERE status='Finished'",
         "db_multi_agvs"),
        ("两个任务执行时间重叠",
         "SELECT IF(COUNT(*)=2 AND MAX(rcs_start_time) < MIN(update_time), 'OK', "
         "CONCAT('FAIL:', COUNT(*), ',', COALESCE(MAX(rcs_start_time),''), ',', "
         "COALESCE(MIN(update_time),''))) AS result "
         "FROM main_task WHERE status='Finished'",
         "db_multi_overlap"),
        ("Buffer出料任务完成", ok_sql(
            "status='Finished' AND task_type='Down' AND caller='Buffer' AND device_id='01' "
            "AND port_id='0201FD2' AND port_floor=2 "
            "AND execute_floors LIKE '%\"floor\":\"2\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%'",
            table="main_task"), "db_multi_buffer_task"),
        ("组装线供料任务完成", ok_sql(
            "status='Finished' AND task_type='Down' AND caller='Lifter' AND device_id='03' "
            "AND port_id='0303FD1' AND port_floor=2 "
            "AND execute_floors LIKE '%\"floor\":\"2\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%'",
            table="main_task"), "db_multi_lifter_task"),
        ("一台Roller收到TestOk", ok_sql(
            "roller_id IN ('01','02') "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%'",
            table="roller"), "db_multi_roller_ok"),
        ("一台Roller收到WaitTest", ok_sql(
            "roller_id IN ('01','02') "
            "AND floors LIKE '%\"floor\":\"2\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%'",
            table="roller"), "db_multi_roller_wait"),
        ("两台AGV已解锁", count_sql(
            2, "agv", "agv_id IN ('2194','2195') AND `lock`=-1"), "db_multi_agv_unlocked"),
        ("两个Worker空闲", count_sql(
            2, "worker", "worker_id IN ('2194','2195') AND status='Waiting'"), "db_multi_workers"),
        ("两个AGV任务完成", count_sql(
            2, "agv_task",
            "task_status='Finished' AND task_type='Down' AND agv_code IN ('2194','2195')"),
         "db_multi_agv_tasks"),
        ("两个料口需求已清空", count_sql(
            2, "port",
            "port_id IN ('0201FD2','0303FD1') AND status=-1 AND `lock`=-1"),
         "db_multi_ports"),
    ]
    cases.append(make_test_case(
        "回归-多AGV并发-组装线供料-双AGV并发校验",
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=multi_lifter_body,
        post=post_with_delay(25000, multi_checks),
        endpoint_ids=endpoint_ids,
    ))

    all_buffer_ids_sql = ", ".join(f"'{index:02d}'" for index in range(1, 9))
    all_buffer_ports_sql = ", ".join(f"'02{index:02d}FD2'" for index in range(1, 9))
    all_devices_online_post = [
        http_200(),
        response_check("接口code=0", "$.code", "0"),
        *db_check("12台滚筒全部在线", count_sql(
            12, "roller",
            "enable_status=1 AND usable_status=1 AND mid_ware_net_status=1 AND plc_net_status=1"),
            "db_all_rollers"),
        *db_check("8台Buffer全部在线", count_sql(
            8, "buffer",
            "enable_status=1 AND usable_status=1 AND mid_ware_net_status=1 AND plc_net_status=1"),
            "db_all_buffers"),
        *db_check("3台Lifter全部在线", count_sql(
            3, "lifter",
            "enable_status=1 AND usable_status=1 AND mid_ware_net_status=1 AND plc_net_status=1"),
            "db_all_lifters"),
        *db_check("12个Worker空闲", count_sql(12, "worker", "status='Waiting'"),
                  "db_all_workers"),
        *db_check("12台AGV均已解锁", count_sql(12, "agv", "`lock`=-1"), "db_all_agvs"),
    ]
    cases.append(make_test_case(
        ALL_DEVICES_ONLINE_CASE,
        ("GET", "/api/v1/webUI/device/getRollerList"),
        query=[q("reqCode", "reg-all-online")],
        post=all_devices_online_post,
        endpoint_ids=endpoint_ids,
    ))

    for index in range(1, 9):
        bid = f"{index:02d}"
        buffer_body = {
            "reqCode": f"reg-all-buffer-{bid}",
            "reqTime": "2026-12-15 18:00:00",
            "deviceType": "02",
            "deviceId": bid,
            "param": [{
                "portId": f"02{bid}FD2",
                "loadType": "1",
                "floors": [
                    {"floor": "1", "taskCall": "None", "materialType": "None"},
                    {"floor": "2", "taskCall": "TestOk", "materialType": "Vulcan"},
                ],
            }],
        }
        cases.append(make_test_case(
            ALL_DEVICES_BUFFER_CASE_NAMES[index - 1],
            ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
            body=buffer_body,
            post=[http_200(), response_check("接口code=0", "$.code", "0")],
            endpoint_ids=endpoint_ids,
        ))

    all_buffer_checks = [
        ("8个Buffer任务全部完成", count_sql(
            8, "main_task", "status='Finished' AND caller='Buffer' AND task_type='Down'"),
         "db_all_buffer_finished"),
        ("8台Buffer均参与且分给8台AGV",
         "SELECT IF(COUNT(*)=8 AND COUNT(DISTINCT device_id)=8 AND COUNT(DISTINCT agv_id)=8 "
         f"AND SUM(device_id IN ({all_buffer_ids_sql}))=8, 'OK', "
         "CONCAT('FAIL:', COUNT(*), ',', COUNT(DISTINCT device_id), ',', "
         "COUNT(DISTINCT agv_id))) AS result FROM main_task "
         "WHERE status='Finished' AND caller='Buffer' AND task_type='Down'",
         "db_all_buffer_agvs"),
        ("8个Buffer出料口已清空并解锁", count_sql(
            8, "port",
            f"port_id IN ({all_buffer_ports_sql}) AND status=-1 AND `lock`=-1"),
         "db_all_buffer_ports"),
        ("8台Roller已收到TestOk物料", count_sql(
            8, "roller",
            "floors LIKE '%\"floor\":\"2\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%'"),
         "db_all_buffer_ok"),
        ("没有Roller收到WaitTest物料", count_sql(
            0, "roller",
            "floors LIKE '%\"floor\":\"2\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%'"),
         "db_all_buffer_wait"),
        ("12个Worker空闲", count_sql(12, "worker", "status='Waiting'"), "db_all_buffer_workers"),
        ("12台AGV已解锁", count_sql(12, "agv", "`lock`=-1"), "db_all_buffer_agvs"),
    ]
    cases.append(make_test_case(
        ALL_DEVICES_STAGE1_CASE,
        ("GET", "/api/v1/webUI/device/getRollerList"),
        query=[q("reqCode", "reg-all-stage1")],
        post=post_with_delay(50000, all_buffer_checks),
        endpoint_ids=endpoint_ids,
    ))

    for name, lifter_id, port_id, load_type, call_floor in [
        (ALL_DEVICES_LIFTER_CASE_NAMES[0], "03", "0303FD1", "1", "1"),
        (ALL_DEVICES_LIFTER_CASE_NAMES[1], "04", "0304FD1", "1", "1"),
        (ALL_DEVICES_LIFTER_CASE_NAMES[2], "01", "0301FG1", "2", "1"),
    ]:
        lifter_body = {
            "reqCode": f"reg-all-lifter-{lifter_id}",
            "reqTime": "2026-12-15 18:00:00",
            "deviceType": "03",
            "deviceId": lifter_id,
            "param": {
                "portId": port_id,
                "loadType": load_type,
                "callFloor": call_floor,
                "materialType": "1",
            },
        }
        cases.append(make_test_case(
            name,
            ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
            body=lifter_body,
            post=[http_200(), response_check("接口code=0", "$.code", "0")],
            endpoint_ids=endpoint_ids,
        ))

    all_lifter_checks = [
        ("11个主任务全部完成", count_sql(11, "main_task", "status='Finished'"),
         "db_all_lifter_total"),
        ("3台Lifter任务均完成",
         "SELECT IF(COUNT(*)=3 AND SUM(device_id='01' AND task_type='Give')=1 "
         "AND SUM(device_id='03' AND task_type='Down')=1 "
         "AND SUM(device_id='04' AND task_type='Down')=1, 'OK', "
         "CONCAT('FAIL:', COUNT(*), ',', COALESCE(GROUP_CONCAT(CONCAT(device_id, ':', task_type)), ''))) "
         "AS result FROM main_task WHERE status='Finished' AND caller='Lifter'",
         "db_all_lifter_tasks"),
        ("7台Roller持有TestOk", count_sql(
            7, "roller",
            "floors LIKE '%\"floor\":\"2\",\"taskCall\":\"TestOk\",\"materialType\":\"Vulcan\"%'"),
         "db_all_lifter_ok"),
        ("2台Roller持有WaitTest", count_sql(
            2, "roller",
            "floors LIKE '%\"floor\":\"2\",\"taskCall\":\"WaitTest\",\"materialType\":\"Vulcan\"%'"),
         "db_all_lifter_wait"),
        ("3个Lifter料口已清空并解锁", count_sql(
            3, "port",
            "port_id IN ('0301FG1','0303FD1','0304FD1') AND status=-1 AND `lock`=-1"),
         "db_all_lifter_ports"),
        ("12个Worker空闲", count_sql(12, "worker", "status='Waiting'"),
         "db_all_lifter_workers"),
        ("12台AGV已解锁", count_sql(12, "agv", "`lock`=-1"), "db_all_lifter_agvs"),
    ]
    cases.append(make_test_case(
        ALL_DEVICES_STAGE2_CASE,
        ("GET", "/api/v1/webUI/device/getRollerList"),
        query=[q("reqCode", "reg-all-stage2")],
        post=post_with_delay(30000, all_lifter_checks),
        endpoint_ids=endpoint_ids,
    ))

    lock_pre_checks = [
        ("12台滚筒全部在线", count_sql(
            12, "roller",
            "enable_status=1 AND usable_status=1 AND mid_ware_net_status=1 AND plc_net_status=1"),
         "db_lock_rollers"),
        ("8台Buffer全部在线", count_sql(
            8, "buffer",
            "enable_status=1 AND usable_status=1 AND mid_ware_net_status=1 AND plc_net_status=1"),
         "db_lock_buffers"),
        ("3台Lifter全部在线", count_sql(
            3, "lifter",
            "enable_status=1 AND usable_status=1 AND mid_ware_net_status=1 AND plc_net_status=1"),
         "db_lock_lifters"),
        ("仅2台AGV空闲", count_sql(
            2, "worker", "agv_id IN ('2194','2195') AND status='Waiting'"),
         "db_lock_workers_free"),
        ("10台AGV的Worker忙碌", count_sql(
            10, "worker", "agv_id NOT IN ('2194','2195') AND status='Working'"),
         "db_lock_workers_busy"),
        ("仅2台AGV未锁定", count_sql(
            2, "agv", "agv_id IN ('2194','2195') AND `lock`=-1"),
         "db_lock_agv_free"),
        ("10台AGV已锁定", count_sql(
            10, "agv", "agv_id NOT IN ('2194','2195') AND `lock`=1"),
         "db_lock_agv_locked"),
    ]
    cases.append(make_test_case(
        LOCK_SCENARIO_PRECONDITION_CASE,
        ("GET", "/api/v1/webUI/device/getRollerList"),
        query=[q("reqCode", "reg-lock-pre")],
        post=[
            http_200(), response_check("接口code=0", "$.code", "0"),
            *[item for name, sql, variable in lock_pre_checks for item in db_check(name, sql, variable)],
        ],
        endpoint_ids=endpoint_ids,
    ))

    lock_bodies = [
        (LOCK_SCENARIO_REQUEST_CASES[0], {
            "reqCode": "reg-lock-buffer01",
            "reqTime": "2026-12-15 18:00:00",
            "deviceType": "02",
            "deviceId": "01",
            "param": [{
                "portId": "0201FD2",
                "loadType": "1",
                "floors": [
                    {"floor": "1", "taskCall": "None", "materialType": "None"},
                    {"floor": "2", "taskCall": "TestOk", "materialType": "Vulcan"},
                ],
            }],
        }),
        (LOCK_SCENARIO_REQUEST_CASES[1], {
            "reqCode": "reg-lock-lifter03",
            "reqTime": "2026-12-15 18:00:00",
            "deviceType": "03",
            "deviceId": "03",
            "param": {
                "portId": "0303FD1",
                "loadType": "1",
                "callFloor": "1",
                "materialType": "1",
            },
        }),
        (LOCK_SCENARIO_REQUEST_CASES[2], {
            "reqCode": "reg-lock-buffer02",
            "reqTime": "2026-12-15 18:00:00",
            "deviceType": "02",
            "deviceId": "02",
            "param": [{
                "portId": "0202FD2",
                "loadType": "1",
                "floors": [
                    {"floor": "1", "taskCall": "None", "materialType": "None"},
                    {"floor": "2", "taskCall": "TestOk", "materialType": "Vulcan"},
                ],
            }],
        }),
    ]
    for name, body in lock_bodies:
        cases.append(make_test_case(
            name,
            ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
            body=body,
            post=[http_200(), response_check("接口code=0", "$.code", "0")],
            endpoint_ids=endpoint_ids,
        ))

    lock_intermediate_checks = [
        ("3个任务中2个完成1个等待",
         "SELECT IF(COUNT(*)=3 AND SUM(status='Finished')=2 AND SUM(status='Raw')=1, "
         "'OK', CONCAT('FAIL:', COUNT(*), ',', SUM(status='Finished'), ',', "
         "SUM(status='Raw'))) AS result FROM main_task",
         "db_lock_intermediate_status"),
        ("已完成任务使用两台可用AGV",
         "SELECT IF(COUNT(*)=2 AND COUNT(DISTINCT agv_id)=2 "
         "AND SUM(agv_id IN ('2194','2195'))=2, 'OK', "
         "CONCAT('FAIL:', COUNT(*), ',', COUNT(DISTINCT agv_id), ',', "
         "COALESCE(GROUP_CONCAT(DISTINCT agv_id), ''))) AS result "
         "FROM main_task WHERE status='Finished'",
         "db_lock_intermediate_agvs"),
    ]
    cases.append(make_test_case(
        LOCK_SCENARIO_INTERMEDIATE_CASE,
        ("GET", "/api/v1/webUI/device/getRollerList"),
        query=[q("reqCode", "reg-lock-intermediate")],
        post=post_with_delay(25000, lock_intermediate_checks),
        endpoint_ids=endpoint_ids,
    ))

    lock_release_body = {
        "reqCode": "reg-lock-lifter01",
        "reqTime": "2026-12-15 18:00:00",
        "deviceType": "03",
        "deviceId": "01",
        "param": {
            "portId": "0301FG1",
            "loadType": "2",
            "callFloor": "1",
            "materialType": "1",
        },
    }
    cases.append(make_test_case(
        LOCK_SCENARIO_RELEASE_CASE,
        ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
        body=lock_release_body,
        post=[http_200(), response_check("接口code=0", "$.code", "0")],
        endpoint_ids=endpoint_ids,
    ))

    lock_checks = [
        ("4个锁竞争任务全部完成", count_sql(4, "main_task", "status='Finished'"),
         "db_lock_finished"),
        ("1个Lifter接料任务完成", count_sql(
            1, "main_task",
            "status='Finished' AND caller='Lifter' AND device_id='01' AND task_type='Give'"),
         "db_lock_release_task"),
        ("4个任务只使用2台可用AGV",
         "SELECT IF(COUNT(*)=4 AND COUNT(DISTINCT agv_id)=2 "
         "AND SUM(agv_id IN ('2194','2195'))=4, 'OK', "
         "CONCAT('FAIL:', COUNT(*), ',', COUNT(DISTINCT agv_id), ',', "
         "COALESCE(GROUP_CONCAT(DISTINCT agv_id), ''))) AS result "
         "FROM main_task WHERE status='Finished'",
         "db_lock_agvs"),
        ("锁定的10台AGV保持锁定", count_sql(
            10, "agv", "agv_id NOT IN ('2194','2195') AND `lock`=1"),
         "db_lock_still_locked"),
        ("2台可用AGV结束后解锁", count_sql(
            2, "agv", "agv_id IN ('2194','2195') AND `lock`=-1"),
         "db_lock_released"),
        ("10个锁定Worker保持忙碌", count_sql(
            10, "worker", "agv_id NOT IN ('2194','2195') AND status='Working'"),
         "db_lock_workers_still_busy"),
        ("2个可用Worker恢复空闲", count_sql(
            2, "worker", "agv_id IN ('2194','2195') AND status='Waiting'"),
         "db_lock_workers_free"),
        ("同一AGV任务执行时间无重叠",
         "SELECT IF(COUNT(*)=0, 'OK', CONCAT('FAIL:', COUNT(*))) AS result "
         "FROM main_task a JOIN main_task b "
         "ON a.agv_id=b.agv_id AND a.id<b.id "
         "WHERE a.status='Finished' AND b.status='Finished' "
         "AND a.rcs_start_time < b.update_time AND b.rcs_start_time < a.update_time",
         "db_lock_no_agv_overlap"),
        ("4个料口已清空并解锁", count_sql(
            4, "port",
            "port_id IN ('0201FD2','0303FD1','0202FD2','0301FG1') "
            "AND status=-1 AND `lock`=-1"),
         "db_lock_ports"),
    ]
    cases.append(make_test_case(
        LOCK_SCENARIO_VALIDATION_CASE,
        ("GET", "/api/v1/webUI/device/getRollerList"),
        query=[q("reqCode", "reg-lock-post")],
        post=post_with_delay(35000, lock_checks),
        endpoint_ids=endpoint_ids,
    ))

    priority_bodies = [
        (PRIORITY_FIELDS_REQUEST_CASES[0], {
            "reqCode": "reg-priority-ng",
            "reqTime": "2026-12-15 18:00:00",
            "deviceType": "02",
            "deviceId": "01",
            "param": [{
                "portId": "0201FD2",
                "loadType": "1",
                "floors": [
                    {"floor": "1", "taskCall": "None", "materialType": "None"},
                    {"floor": "2", "taskCall": "TestNg", "materialType": "Vulcan"},
                ],
            }],
        }),
        (PRIORITY_FIELDS_REQUEST_CASES[1], {
            "reqCode": "reg-priority-double",
            "reqTime": "2026-12-15 18:00:00",
            "deviceType": "02",
            "deviceId": "02",
            "param": [{
                "portId": "0202FD2",
                "loadType": "1",
                "floors": [
                    {"floor": "1", "taskCall": "TestOk", "materialType": "Vulcan"},
                    {"floor": "2", "taskCall": "TestOk", "materialType": "Vulcan"},
                ],
            }],
        }),
        (PRIORITY_FIELDS_REQUEST_CASES[2], {
            "reqCode": "reg-priority-single",
            "reqTime": "2026-12-15 18:00:00",
            "deviceType": "03",
            "deviceId": "03",
            "param": {
                "portId": "0303FD1",
                "loadType": "1",
                "callFloor": "1",
                "materialType": "1",
            },
        }),
    ]
    for name, body in priority_bodies:
        cases.append(make_test_case(
            name,
            ("POST", "/api/v1/mcs/notify/deviceCallRequest"),
            body=body,
            post=[http_200(), response_check("接口code=0", "$.code", "0")],
            endpoint_ids=endpoint_ids,
        ))

    priority_checks = [
        ("3个优先级任务完成", count_sql(3, "main_task", "status='Finished'"),
         "db_priority_finished"),
        ("任务优先级3/2/1各一条",
         "SELECT IF(COUNT(*)=3 AND SUM(priority=3)=1 AND SUM(priority=2)=1 AND SUM(priority=1)=1 "
         "AND SUM(priority=3 AND task_type='DownNg')=1 "
         "AND SUM(priority=2 AND caller='Buffer' AND task_type='Down')=1 "
         "AND SUM(priority=1 AND caller='Lifter' AND task_type='Down')=1, 'OK', "
         "CONCAT('FAIL:', COUNT(*), ',', COALESCE(GROUP_CONCAT(CONCAT(priority, ':', task_type)), ''))) "
         "AS result FROM main_task WHERE status='Finished'",
         "db_priority_values"),
        ("AGV任务继承优先级3/2/1各一条",
         "SELECT IF(COUNT(*)=3 AND SUM(priority=3)=1 AND SUM(priority=2)=1 AND SUM(priority=1)=1, "
         "'OK', CONCAT('FAIL:', COUNT(*), ',', COALESCE(GROUP_CONCAT(priority), ''))) "
         "AS result FROM agv_task WHERE task_status='Finished'",
         "db_priority_agv_tasks"),
        ("12个Worker空闲", count_sql(12, "worker", "status='Waiting'"),
         "db_priority_workers"),
        ("12台AGV已解锁", count_sql(12, "agv", "`lock`=-1"), "db_priority_agvs"),
    ]
    cases.append(make_test_case(
        PRIORITY_FIELDS_VALIDATION_CASE,
        ("GET", "/api/v1/webUI/device/getRollerList"),
        query=[q("reqCode", "reg-priority-post")],
        post=post_with_delay(30000, priority_checks),
        endpoint_ids=endpoint_ids,
    ))
    cases.append(make_test_case(
        AUTH_LOGIN_CASE,
        ("POST", "/api/v1/webUI/auth/login"),
        body={
            "username": common.TEST_ADMIN_USERNAME,
            "password": common.TEST_ADMIN_PASSWORD,
        },
        post=[
            http_200(),
            response_check("接口code=0", "$.code", "0"),
            response_check("登录用户名", "$.data.user.username", common.TEST_ADMIN_USERNAME),
        ],
        endpoint_ids=endpoint_ids,
    ))
    cases.append(make_test_case(
        AUTH_PROFILE_CASE,
        ("GET", "/api/v1/webUI/auth/profile"),
        query=[q("reqCode", "reg-auth-profile")],
        post=[
            http_200(),
            response_check("接口code=0", "$.code", "0"),
            response_check("当前用户名", "$.data.username", common.TEST_ADMIN_USERNAME),
        ],
        endpoint_ids=endpoint_ids,
    ))
    cases.append(make_test_case(
        AUTH_USER_LIST_CASE,
        ("GET", "/api/v1/webUI/user/list"),
        query=[q("reqCode", "reg-auth-users")],
        post=[
            http_200(),
            response_check("接口code=0", "$.code", "0"),
        ],
        endpoint_ids=endpoint_ids,
    ))
    cases.append(make_test_case(
        ACTIVE_ALARM_CASE,
        ("GET", "/api/v1/webUI/alarm/getActiveAlarmList"),
        query=[q("reqCode", "reg-active-alarm-list")],
        post=[
            http_200(),
            response_check("接口code=0", "$.code", "0"),
        ],
        endpoint_ids=endpoint_ids,
    ))
    return cases


def sync_test_cases(ids: dict) -> dict[str, int]:
    existing_result = apifox([
        "test-case", "list", "--project", str(PROJECT), "--branch", BRANCH, "--page-size", "500",
    ])
    existing = {item["name"]: int(item["id"]) for item in existing_result.get("data", [])}
    case_ids = {}
    for payload in desired_test_cases(ids):
        name = payload["name"]
        path = temp_json(f"test-case-{abs(hash(name))}", payload)
        if name in existing:
            apifox([
                "test-case", "update", str(existing[name]),
                "--project", str(PROJECT), "--branch", BRANCH, "--file", str(path),
            ])
            case_ids[name] = existing[name]
            print(f"updated test case {existing[name]} {name}")
        else:
            result = apifox([
                "test-case", "create", "--project", str(PROJECT), "--branch", BRANCH, "--file", str(path),
            ])
            case_ids[name] = int(result["data"]["id"])
            print(f"created test case {case_ids[name]} {name}")
    return case_ids


# --------------------------------------------------------------------------- scenario
def ensure_scenario_folder() -> int:
    data = apifox([
        "folder", "list", "--project", str(PROJECT), "--type", "test-scenario", "--branch", BRANCH,
    ]).get("data", [])
    for item in data:
        if item.get("name") == SCENARIO_FOLDER:
            return int(item["id"])
    result = apifox([
        "folder", "create", "--project", str(PROJECT), "--type", "test-scenario",
        "--name", SCENARIO_FOLDER, "--branch", BRANCH,
    ])
    return int(result["data"]["id"])


def build_scenario(ids: dict, case_ids: dict[str, int], endpoint_ids: dict[tuple[str, str], int], *,
                   name: str, description: str, order: list[tuple[str, str, str]]) -> int:
    folder_id = ensure_scenario_folder()
    existing = apifox([
        "test-scenario", "list", "--project", str(PROJECT), "--branch", BRANCH,
    ]).get("data", [])
    for item in existing:
        if item.get("name") == name:
            apifox(["test-scenario", "delete", str(item["id"]), "--project", str(PROJECT), "--branch", BRANCH])

    create_payload = {
        "name": name,
        "description": description,
        "folderId": folder_id,
        "priority": 0,
    }
    path = temp_json("create-scenario", create_payload)
    result = apifox([
        "test-scenario", "create", "--project", str(PROJECT), "--branch", BRANCH, "--file", str(path),
    ])
    scenario_id = int(result["data"]["id"])

    for method, endpoint_path, case_name in order:
        endpoint_id = endpoint_ids[(method, endpoint_path)]
        case_id = case_ids[case_name]
        apifox([
            "test-scenario", "import-steps", str(scenario_id),
            "--project", str(PROJECT), "--branch", BRANCH,
            "--source", "test-case", "--endpoint", str(endpoint_id),
            "--ids", str(case_id), "--sync", "manual",
        ])
        print(f"scenario step added: {case_name}")

    final = apifox([
        "test-scenario", "get", str(scenario_id), "--project", str(PROJECT),
        "--branch", BRANCH, "--with-case-detail",
    ])
    steps = final.get("data", {}).get("steps", [])
    print(f"scenario {scenario_id} ({name}) has {len(steps)} steps")
    return scenario_id


def main() -> int:
    common.ensure_runtime_dirs()
    ensure_branch_writable()
    environment_id = ensure_environment()
    db_connection_id = ensure_db_connection()
    endpoint_ids = ensure_endpoints()
    ids = {
        "projectId": PROJECT,
        "branch": BRANCH,
        "environmentId": environment_id,
        "dbConnectionId": db_connection_id,
        "endpointIds": {f"{method} {path}": val for (method, path), val in endpoint_ids.items()},
    }
    # db_check() reads the connection id from the existing ids file first.
    common.IDS_FILE.write_text(json.dumps(ids, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    case_ids = sync_test_cases(ids)
    ids["testCaseIds"] = case_ids
    common.IDS_FILE.write_text(json.dumps(ids, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    scenario_id = build_scenario(
        ids, case_ids, endpoint_ids,
        name=SCENARIO_NAME, description=SCENARIO_DESCRIPTION, order=SINGLE_SCENARIO_ORDER,
    )
    multi_agv_scenario_id = build_scenario(
        ids, case_ids, endpoint_ids,
        name=MULTI_AGV_SCENARIO_NAME, description=MULTI_AGV_SCENARIO_DESCRIPTION,
        order=MULTI_AGV_SCENARIO_ORDER,
    )
    all_devices_scenario_id = build_scenario(
        ids, case_ids, endpoint_ids,
        name=ALL_DEVICES_SCENARIO_NAME, description=ALL_DEVICES_SCENARIO_DESCRIPTION,
        order=ALL_DEVICES_SCENARIO_ORDER,
    )
    lock_competition_scenario_id = build_scenario(
        ids, case_ids, endpoint_ids,
        name=LOCK_COMPETITION_SCENARIO_NAME, description=LOCK_COMPETITION_SCENARIO_DESCRIPTION,
        order=LOCK_COMPETITION_SCENARIO_ORDER,
    )
    priority_fields_scenario_id = build_scenario(
        ids, case_ids, endpoint_ids,
        name=PRIORITY_FIELDS_SCENARIO_NAME, description=PRIORITY_FIELDS_SCENARIO_DESCRIPTION,
        order=PRIORITY_FIELDS_SCENARIO_ORDER,
    )
    locked_agv_ids = [
        profile["agv_id"] for profile in common.AGV_PROFILES
        if profile["agv_id"] not in ("2194", "2195")
    ]
    ids["scenarioId"] = scenario_id
    ids["multiAgvScenarioId"] = multi_agv_scenario_id
    ids["allDevicesScenarioId"] = all_devices_scenario_id
    ids["lockCompetitionScenarioId"] = lock_competition_scenario_id
    ids["priorityFieldsScenarioId"] = priority_fields_scenario_id
    ids["scenarios"] = {
        SCENARIO_KEY: {
            "name": SCENARIO_NAME, "id": scenario_id, "agvCount": 1, "deviceMode": "minimal",
        },
        MULTI_AGV_SCENARIO_KEY: {
            "name": MULTI_AGV_SCENARIO_NAME, "id": multi_agv_scenario_id, "agvCount": 2,
            "deviceMode": "minimal",
        },
        ALL_DEVICES_SCENARIO_KEY: {
            "name": ALL_DEVICES_SCENARIO_NAME, "id": all_devices_scenario_id,
            "agvCount": len(common.AGV_PROFILES), "deviceMode": "all",
        },
        LOCK_COMPETITION_SCENARIO_KEY: {
            "name": LOCK_COMPETITION_SCENARIO_NAME, "id": lock_competition_scenario_id,
            "agvCount": len(common.AGV_PROFILES), "deviceMode": "all",
            "lockedAgvIds": locked_agv_ids,
        },
        PRIORITY_FIELDS_SCENARIO_KEY: {
            "name": PRIORITY_FIELDS_SCENARIO_NAME, "id": priority_fields_scenario_id,
            "agvCount": len(common.AGV_PROFILES), "deviceMode": "all",
        },
    }
    common.IDS_FILE.write_text(json.dumps(ids, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print("wrote", common.IDS_FILE)
    print(json.dumps({k: ids[k] for k in (
        "projectId", "branch", "environmentId", "dbConnectionId", "scenarioId",
        "multiAgvScenarioId", "allDevicesScenarioId", "lockCompetitionScenarioId",
        "priorityFieldsScenarioId", "scenarios",
    )},
                     ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
