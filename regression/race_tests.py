#!/usr/bin/env python3
"""Regression tests for callback/timeout boundary behavior."""
from __future__ import annotations

import argparse
import json
import sys
import time
from datetime import datetime
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
sys.path.insert(0, str(HERE / "harness"))

import common  # noqa: E402
import regression as harness  # noqa: E402

AGV_COUNT = 12
DEVICE_MODE = "all"

MAIN_FIELDS = (
    "id", "main_task_id", "status", "cancel_reason", "agv_id", "agv_task_id",
    "tcs_task_id", "roller_task_id", "port_id",
)
TCS_FIELDS = ("tcs_task_id", "device_id", "port_id", "port_task_status")
ROLLER_FIELDS = ("roller_task_id", "roller_id", "roller_task_status")
AGV_TASK_FIELDS = ("agv_task_id", "agv_code", "task_status", "arrival_time")


def _latest(table: str, fields: tuple[str, ...]) -> dict:
    raw = common.mysql_query(
        f"SELECT {', '.join(fields)} FROM {table} ORDER BY id DESC LIMIT 1"
    )
    return _parse_row(raw, fields)


def _by_code(table: str, id_field: str, code: str, fields: tuple[str, ...]) -> dict:
    escaped = str(code).replace("\\", "\\\\").replace("'", "''")
    raw = common.mysql_query(
        f"SELECT {', '.join(fields)} FROM {table} "
        f"WHERE {id_field}='{escaped}' ORDER BY id DESC LIMIT 1"
    )
    return _parse_row(raw, fields)


def _parse_row(raw: str, fields: tuple[str, ...]) -> dict:
    if not raw:
        return {}
    values = raw.split("\t")
    if len(values) != len(fields):
        raise AssertionError(f"unexpected row shape: fields={fields}, raw={raw!r}")
    return dict(zip(fields, values))


def _agv_position_code(agv_task_id: str) -> str:
    escaped = str(agv_task_id).replace("\\", "\\\\").replace("'", "''")
    return common.mysql_scalar(
        "SELECT JSON_UNQUOTE(JSON_EXTRACT(from_position, '$.positionCode')) "
        f"FROM agv_task WHERE agv_task_id='{escaped}' ORDER BY id DESC LIMIT 1"
    )


def latest_main() -> dict:
    return _latest("main_task", MAIN_FIELDS)


def latest_tcs() -> dict:
    return _latest("tcs_task", TCS_FIELDS)


def latest_roller() -> dict:
    return _latest("roller_task", ROLLER_FIELDS)


def latest_agv_task() -> dict:
    return _latest("agv_task", AGV_TASK_FIELDS)


def main_by_id(main_task_id: str) -> dict:
    return _by_code("main_task", "main_task_id", main_task_id, MAIN_FIELDS)


def tcs_by_code(tcs_task_id: str) -> dict:
    return _by_code("tcs_task", "tcs_task_id", tcs_task_id, TCS_FIELDS)


def roller_by_code(roller_task_id: str) -> dict:
    return _by_code("roller_task", "roller_task_id", roller_task_id, ROLLER_FIELDS)


def first_main_id() -> str:
    return common.mysql_scalar("SELECT main_task_id FROM main_task ORDER BY id ASC LIMIT 1")


def main_snapshot() -> dict:
    row = latest_main()
    return {key: row.get(key) for key in (
        "id", "main_task_id", "status", "cancel_reason", "agv_id",
        "agv_task_id", "tcs_task_id", "roller_task_id", "port_id",
    )}


def _now_text() -> str:
    return time.strftime("%Y-%m-%d %H:%M:%S")


def _req_code(prefix: str) -> str:
    return f"{prefix}-{time.time_ns()}"


def api_post(path: str, payload: dict) -> dict:
    headers = common.auth_headers() if path.startswith("/api/v1/webUI/") else None
    status, body = common.http_request_json(common.POD2_BASE + path, payload, headers=headers)
    if status != 200 or not isinstance(body, dict) or str(body.get("code")) != "0":
        raise AssertionError(f"POST {path} failed: HTTP {status}, body={body!r}")
    return body


def configure_rcs(**kwargs) -> None:
    status, body = common.http_request_json(common.CONTROL_BASE + "/rcs/config", kwargs)
    if status != 200 or not isinstance(body, dict) or not body.get("ok"):
        raise AssertionError(f"control rcs config failed: HTTP {status}, body={body!r}")


def control_state() -> dict:
    status, body = common.http_request_json(common.CONTROL_BASE + "/state", method="GET")
    if status != 200 or not isinstance(body, dict):
        raise AssertionError(f"control state failed: HTTP {status}, body={body!r}")
    return body


def set_time_limit(limit_type: str, value: str) -> None:
    api_post("/api/v1/webUI/task/updateTimeLimit", {
        "reqCode": _req_code("race-limit"),
        "reqTime": _now_text(),
        "limitType": limit_type,
        "limitTime": value,
    })


def submit_buffer01_fd2() -> None:
    api_post("/api/v1/mcs/notify/deviceCallRequest", {
        "reqCode": _req_code("race-buffer"),
        "reqTime": _now_text(),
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
    })


def reset_main_task(main_task_id: str) -> None:
    api_post("/api/v1/webUI/task/resetMainTaskList", {
        "reqCode": _req_code("race-reset"),
        "reqTime": _now_text(),
        "mainTaskID": main_task_id,
    })


def send_late_buffer_callback(main_row: dict, tcs_row: dict) -> None:
    api_post("/api/v1/mcs/notify/deviceTaskCallback", {
        "reqCode": _req_code("race-late-cb"),
        "reqTime": _now_text(),
        "deviceType": "02",
        "deviceId": str(tcs_row.get("device_id") or "01"),
        "param": {
            "taskCode": str(tcs_row.get("tcs_task_id") or ""),
            "portId": str(tcs_row.get("port_id") or "0201FD2"),
            "floor": "2",
            "agvId": str(main_row.get("agv_id") or ""),
            "taskStatus": "7",
        },
    })


def send_late_roller_callback(roller_row: dict) -> None:
    for floor in ("1", "2"):
        api_post("/api/v1/mcs/notify/deviceTaskCallback", {
            "reqCode": _req_code("race-late-roller"),
            "reqTime": _now_text(),
            "deviceType": "01",
            "deviceId": str(roller_row.get("roller_id") or "01"),
            "param": {
                "floor": floor,
                "loadType": "1",
                "taskCode": str(roller_row.get("roller_task_id") or ""),
                "taskStatus": "7",
                "productStatus": "1",
            },
        })


def send_agv_arrival(agv_task: dict) -> None:
    task_code = str(agv_task.get("agv_task_id") or "")
    position_code = _agv_position_code(task_code)
    api_post("/api/v1/mcs/agv/agvCallbackService/agvCallback", {
        "reqCode": _req_code("race-arrival"),
        "reqTime": _now_text(),
        "method": "agvArrived",
        "robotCode": str(agv_task.get("agv_code") or ""),
        "taskCode": task_code,
        "currentPositionCode": position_code,
    })


def check(condition: bool, message: str) -> None:
    if not condition:
        raise AssertionError(message)


class EdgeEnv:
    def __init__(self, *, device_callback_delay: float = 0.35,
                 duplicate_callback_after_finish_delay: float = 0.0):
        self.device_callback_delay = device_callback_delay
        self.duplicate_callback_after_finish_delay = duplicate_callback_after_finish_delay

    def __enter__(self):
        try:
            harness.stop_services(include_redis=False)
            harness.prepare(
                build=False, agv_count=AGV_COUNT, device_mode=DEVICE_MODE,
                restart_redis=False,
            )
            harness.start_services(
                AGV_COUNT, DEVICE_MODE,
                device_callback_delay=self.device_callback_delay,
                duplicate_callback_after_finish_delay=self.duplicate_callback_after_finish_delay,
            )
        except Exception:
            harness.stop_services(include_redis=False)
            raise
        return self

    def __exit__(self, exc_type, exc, tb):
        harness.stop_services(include_redis=False)
        return False


def _wait_finished_main() -> dict:
    return common.wait_until(
        lambda: (row if (row := latest_main()).get("status") == "Finished" else None),
        timeout=35, description="main task Finished",
    )


def test_duplicate_callback_after_finished() -> dict:
    """Late device callbacks after main/subtask Finished must be ignored."""
    with EdgeEnv():
        submit_buffer01_fd2()
        main = _wait_finished_main()
        common.wait_until(
            lambda: (latest_tcs().get("port_task_status") == "Finished"
                     and latest_roller().get("roller_task_status") == "Finished"),
            timeout=5, description="subtasks Finished",
        )
        tcs_before = latest_tcs()
        roller_before = latest_roller()
        send_late_buffer_callback(main, tcs_before)
        send_late_roller_callback(roller_before)
        main_after = latest_main()
        tcs_after = latest_tcs()
        roller_after = latest_roller()
        check(tcs_before.get("port_task_status") == "Finished", "TCS was not Finished before duplicate")
        check(roller_before.get("roller_task_status") == "Finished", "roller was not Finished before duplicate")
        check(main_after.get("status") == "Finished", "main task did not stay Finished")
        check(tcs_after.get("port_task_status") == "Finished",
              "late callback changed TCS out of Finished")
        check(roller_after.get("roller_task_status") == "Finished",
              "late callback changed roller out of Finished")
        return {
            "before": {"main": main.get("status"), "tcs": tcs_before.get("port_task_status"),
                       "roller": roller_before.get("roller_task_status")},
            "after": {"main": main_after.get("status"), "tcs": tcs_after.get("port_task_status"),
                      "roller": roller_after.get("roller_task_status")},
        }


def test_docking_timeout_then_late_device_success() -> dict:
    """Docking timeout wins; late device success must not complete subtasks."""
    with EdgeEnv(device_callback_delay=20.0):
        set_time_limit("2", "0")
        submit_buffer01_fd2()
        main = common.wait_until(
            lambda: (row if (row := latest_main()).get("status") == "24" else None),
            timeout=30, description="main DockingTimeOut",
        )
        tcs_before = latest_tcs()
        roller_before = latest_roller()
        check(tcs_before.get("port_task_status") != "DockingCompleted",
              "TCS completed before the late callback")
        send_late_buffer_callback(main, tcs_before)
        send_late_roller_callback(roller_before)
        main_after = latest_main()
        tcs_after = latest_tcs()
        roller_after = latest_roller()
        agv_task = _by_code("agv_task", "agv_task_id", main.get("agv_task_id", ""), AGV_TASK_FIELDS)
        agv_lock = common.mysql_scalar(
            f"SELECT `lock` FROM agv WHERE agv_id='{str(main.get('agv_id') or '').replace(chr(39), chr(39)*2)}'"
        )
        worker_status = common.mysql_scalar(
            f"SELECT status FROM worker WHERE agv_id='{str(main.get('agv_id') or '').replace(chr(39), chr(39)*2)}'"
        )
        check(main_after.get("status") == "24", "main task is not DockingTimeOut")
        check(tcs_after.get("port_task_status") == tcs_before.get("port_task_status"),
              "late callback changed TCS status")
        check(roller_after.get("roller_task_status") == roller_before.get("roller_task_status"),
              "late callback changed roller status")
        check(agv_task.get("task_status") == "AgvArrived", "agv task is not AgvArrived")
        check(agv_lock == "1", "AGV is not locked")
        check(worker_status == "Working", "worker is not Working")
        return {
            "main": main_after.get("status"),
            "tcs_before": tcs_before.get("port_task_status"),
            "tcs_after": tcs_after.get("port_task_status"),
            "roller_before": roller_before.get("roller_task_status"),
            "roller_after": roller_after.get("roller_task_status"),
            "agv_task": agv_task.get("task_status"),
            "agv_lock": agv_lock, "worker": worker_status,
        }


def test_cancel_after_timeout_then_late_device_success() -> dict:
    with EdgeEnv(device_callback_delay=20.0):
        set_time_limit("2", "0")
        submit_buffer01_fd2()
        main_id = common.wait_until(lambda: first_main_id() or None, timeout=10,
                                    description="main task creation")
        common.wait_until(
            lambda: main_by_id(main_id).get("status") == "24",
            timeout=30, description="main DockingTimeOut",
        )
        main = main_by_id(main_id)
        tcs_code = str(main.get("tcs_task_id") or "")
        roller_code = str(main.get("roller_task_id") or "")
        reset_main_task(str(main.get("main_task_id") or ""))
        common.wait_until(
            lambda: (main_by_id(main_id).get("status") == "Failed"
                     and tcs_by_code(tcs_code).get("port_task_status") == "Failed"
                     and roller_by_code(roller_code).get("roller_task_status") == "Failed"),
            timeout=10, description="manual reset cancellation",
        )
        cancelled = main_by_id(main_id)
        cancelled_tcs = tcs_by_code(tcs_code)
        cancelled_roller = roller_by_code(roller_code)
        check(cancelled.get("status") == "Failed", "main task was not cancelled")
        send_late_buffer_callback(cancelled, cancelled_tcs)
        send_late_roller_callback(cancelled_roller)
        after_main = main_by_id(main_id)
        after_tcs = tcs_by_code(tcs_code)
        after_roller = roller_by_code(roller_code)
        check(after_main.get("status") == "Failed", "main task changed after late callback")
        check(after_tcs.get("port_task_status") == "Failed",
              "late callback changed TCS out of Failed")
        check(after_roller.get("roller_task_status") == "Failed",
              "late callback changed roller out of Failed")
        return {
            "after_cancel": {"main": cancelled.get("status"),
                             "tcs": cancelled_tcs.get("port_task_status"),
                             "roller": cancelled_roller.get("roller_task_status")},
            "after_late_callback": {"main": after_main.get("status"),
                                    "tcs": after_tcs.get("port_task_status"),
                                    "roller": after_roller.get("roller_task_status")},
        }


def test_moving_timeout_then_late_agv_arrival() -> dict:
    with EdgeEnv():
        configure_rcs(auto_arrive=False)
        set_time_limit("1", "0")
        submit_buffer01_fd2()
        main_id = common.wait_until(lambda: first_main_id() or None, timeout=10,
                                    description="main task creation")
        common.wait_until(
            lambda: (main_by_id(main_id).get("status") == "Failed"
                     and "AgvMoving" in str(main_by_id(main_id).get("cancel_reason") or "")),
            timeout=20, description="AgvMoving timeout",
        )
        main = main_by_id(main_id)
        agv_task_id = str(main.get("agv_task_id") or "")
        common.wait_until(
            lambda: _by_code("agv_task", "agv_task_id", agv_task_id, AGV_TASK_FIELDS).get("task_status") == "Failed",
            timeout=15, description="agv task timeout cleanup",
        )
        agv_task = _by_code("agv_task", "agv_task_id", agv_task_id, AGV_TASK_FIELDS)
        before = {"main": main.get("status"), "agv_task": agv_task.get("task_status")}
        send_agv_arrival(agv_task)
        time.sleep(1.0)
        after_main = main_by_id(main_id)
        after_agv_task = _by_code("agv_task", "agv_task_id", agv_task_id, AGV_TASK_FIELDS)
        agv_lock = common.mysql_scalar(
            f"SELECT `lock` FROM agv WHERE agv_id='{str(main.get('agv_id') or '').replace(chr(39), chr(39)*2)}'"
        )
        check(after_main.get("status") == "Failed", "late arrival revived the failed task")
        check(after_agv_task.get("task_status") == agv_task.get("task_status"),
              "late arrival changed agv_task status")
        check(agv_lock == "1", "AGV lock was released by late arrival")
        return {
            "before": before,
            "after": {"main": after_main.get("status"),
                      "agv_task": after_agv_task.get("task_status"),
                      "agv_lock": agv_lock},
        }


def test_moving_timeout_vs_arrival_overlap() -> dict:
    """Arrival received after the timeout claims the main task must be ignored."""
    with EdgeEnv():
        configure_rcs(auto_arrive=False, cancel_delay=5)
        set_time_limit("1", "0")
        submit_buffer01_fd2()
        main_id = common.wait_until(lambda: first_main_id() or None, timeout=10,
                                    description="main task creation")
        common.wait_until(
            lambda: main_by_id(main_id).get("agv_task_id") or None,
            timeout=25, description="main task with agv task",
        )
        main = main_by_id(main_id)
        agv_task_id = str(main.get("agv_task_id") or "")
        common.wait_until(
            lambda: bool(
                ((control_state().get("rcs") or {}).get("tasks") or {})
                .get(agv_task_id, {}).get("canceled")
            ),
            timeout=15, interval=0.1, description="RCS cancel in progress",
        )
        main_after_claim = main_by_id(main_id)
        check(main_after_claim.get("status") == "Failed",
              "timeout did not claim the main task before cancelling RCS")
        agv_task = _by_code("agv_task", "agv_task_id", agv_task_id, AGV_TASK_FIELDS)
        send_agv_arrival(agv_task)
        time.sleep(0.5)
        main_after_arrival = main_by_id(main_id)
        check(main_after_arrival.get("status") == "Failed",
              "arrival was accepted after timeout claimed the main task")
        common.wait_until(
            lambda: _by_code("agv_task", "agv_task_id", agv_task_id, AGV_TASK_FIELDS).get("task_status") == "Failed",
            timeout=15, description="timeout cleanup",
        )
        final_main = main_by_id(main_id)
        final_agv_task = _by_code("agv_task", "agv_task_id", agv_task_id, AGV_TASK_FIELDS)
        agv_lock = common.mysql_scalar(
            f"SELECT `lock` FROM agv WHERE agv_id='{str(main.get('agv_id') or '').replace(chr(39), chr(39)*2)}'"
        )
        check(final_main.get("status") == "Failed", "final main status is not Failed")
        check(agv_lock == "1", "AGV was not left locked")
        return {
            "arrival_after_timeout": "ignored",
            "final_main": final_main.get("status"),
            "final_agv_task": final_agv_task.get("task_status"),
            "agv_lock": agv_lock,
        }


TESTS = {
    "duplicate_callback_after_finished": test_duplicate_callback_after_finished,
    "docking_timeout_then_late_device_success": test_docking_timeout_then_late_device_success,
    "cancel_after_timeout_then_late_device_success": test_cancel_after_timeout_then_late_device_success,
    "moving_timeout_then_late_agv_arrival": test_moving_timeout_then_late_agv_arrival,
    "moving_timeout_vs_arrival_overlap": test_moving_timeout_vs_arrival_overlap,
}


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--case", action="append", choices=sorted(TESTS),
                        help="run only the named case (repeatable)")
    parser.add_argument("--report", type=Path, help="write the result JSON here")
    parser.add_argument("--no-build", action="store_true", help="skip go build; reuse runtime/pod2.exe")
    args = parser.parse_args(argv)
    selected = args.case or list(TESTS)
    results = []
    if not args.no_build:
        print("building pod2", flush=True)
        harness.build_pod2()

    for name in selected:
        print(f"RUN  {name}", flush=True)
        started = time.time()
        try:
            observations = TESTS[name]()
            result = {"name": name, "passed": True, "seconds": round(time.time() - started, 2),
                      "observations": observations, "kind": "target_behavior"}
            print("PASS", flush=True)
        except Exception as exc:  # noqa: BLE001
            result = {"name": name, "passed": False, "seconds": round(time.time() - started, 2),
                      "error": str(exc), "kind": "target_behavior"}
            print(f"FAIL: {exc}", flush=True)
        results.append(result)

    passed = sum(1 for item in results if item["passed"])
    print(f"RESULT: {passed}/{len(results)} passed")
    report = {
        "started_at": datetime.now().isoformat(timespec="seconds"),
        "kind": "target_behavior",
        "results": results,
    }
    if args.report:
        args.report.parent.mkdir(parents=True, exist_ok=True)
        args.report.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
        print(f"report: {args.report}")
    return 0 if passed == len(results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
