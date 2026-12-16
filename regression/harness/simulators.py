from __future__ import annotations

import json
import logging
import socketserver
import threading
import time
import uuid
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlsplit

from common import (
    CONTROL_PORT,
    DEVICE_SIM_PORT,
    POD2_BASE,
    RCS_PORT,
    TEST_DB,
    http_request_json,
    mysql_scalar,
    wait_until,
)

log = logging.getLogger("simulators")


def _now():
    return time.strftime("%Y-%m-%d %H:%M:%S")


def _req_code(prefix: str) -> str:
    return f"{prefix}-{uuid.uuid4().hex[:12]}"


def sql_quote(value: str) -> str:
    return str(value).replace("\\", "\\\\").replace("'", "''")


def start_http_server(host: str, port: int, routes: dict, name: str):
    class Handler(BaseHTTPRequestHandler):
        server_version = "Pod2Sim/1.0"

        def _handle(self):
            parsed = urlsplit(self.path)
            route = self.server.routes.get((self.command, parsed.path))
            if route is None:
                self._send(404, {"code": "-1", "message": "not found"})
                return
            try:
                length = int(self.headers.get("Content-Length") or 0)
            except ValueError:
                length = 0
            raw = self.rfile.read(length) if length > 0 else b""
            body = None
            if raw:
                try:
                    body = json.loads(raw.decode("utf-8"))
                except (UnicodeDecodeError, json.JSONDecodeError):
                    body = None
            query = parse_qs(parsed.query, keep_blank_values=True)
            try:
                result = route(body, raw, query, self.headers)
                if isinstance(result, tuple):
                    status, payload = result
                else:
                    status, payload = 200, result
            except Exception as exc:  # noqa: BLE001
                log.exception("sim route failed: %s %s", self.command, parsed.path)
                status, payload = 500, {"code": "-1", "message": str(exc)}
            self._send(status, payload)

        def do_GET(self):
            self._handle()

        def do_POST(self):
            self._handle()

        def _send(self, status: int, payload):
            try:
                if isinstance(payload, bytes):
                    data = payload
                elif isinstance(payload, str):
                    data = payload.encode("utf-8")
                else:
                    data = json.dumps(payload, ensure_ascii=False).encode("utf-8")
            except (TypeError, ValueError) as exc:
                log.exception("failed to serialize simulator response")
                status = 500
                data = json.dumps({"code": "-1", "message": f"serialization failed: {exc}"}).encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)

        def log_message(self, fmt, *args):
            log.debug("%s %s", self.address_string(), fmt % args)

    class Server(ThreadingHTTPServer):
        allow_reuse_address = True
        daemon_threads = True

        def __init__(self, addr, routes):
            self.routes = routes
            super().__init__(addr, Handler)

        def server_bind(self):
            # Avoid HTTPServer's socket.getfqdn() reverse lookup. Binding a
            # loopback alias such as 127.0.0.21 can take several seconds on
            # Windows when many simulator servers start at once.
            socketserver.TCPServer.server_bind(self)
            host, port = self.server_address[:2]
            self.server_name = host
            self.server_port = port

    server = Server((host, port), routes)
    thread = threading.Thread(target=server.serve_forever, name=f"{name}-server", daemon=True)
    thread.start()
    log.info("%s listening on %s:%s", name, host, port)
    return server, thread


def post_to_pod2(path: str, payload: dict, *, attempts: int = 5, delay: float = 0.2, timeout: float = 4.0):
    last = None
    for _ in range(attempts):
        try:
            status, body = http_request_json(POD2_BASE + path, payload, timeout=timeout)
            last = (status, body)
            if isinstance(body, dict) and str(body.get("code")) == "0":
                return body
        except Exception as exc:  # noqa: BLE001
            last = exc
        time.sleep(delay)
    log.warning("POST %s did not succeed: %r", path, last)
    return None


def post_to_pod2_once(path: str, payload: dict, *, timeout: float = 3.0):
    try:
        return http_request_json(POD2_BASE + path, payload, timeout=timeout)
    except Exception as exc:  # noqa: BLE001
        log.debug("POST %s failed: %s", path, exc)
        return None


class RcsSimulator:
    def __init__(self):
        self._lock = threading.RLock()
        self.tasks: dict[str, dict] = {}
        self._stop = threading.Event()
        self.auto_arrive = True
        self.auto_finish = True
        self.finish_delay = 0.3
        self.arrival_delay = 0.0
        self.cancel_delay = 0.0
        self.idle_delay = 0.3
        self.arrival_timeout = 15.0
        self.repair_clear_delay = 0.5
        self.repair_clear_callback = None
        self._seq = 0
        base = "/rcms/services/rest/hikRpcService"
        routes = {
            ("POST", f"{base}/genAgvSchedulingTask"): self._handle_gen,
            ("POST", f"{base}/queryTaskStatus"): self._handle_query,
            ("POST", f"{base}/cancelTask"): self._handle_cancel,
            ("POST", f"{base}/continueTask"): self._handle_continue,
        }
        self._server, self._thread = start_http_server("127.0.0.1", RCS_PORT, routes, "rcs-sim")

    # ---------------------------------------------------------------- helpers
    def _task_status(self, task_code: str):
        return {
            "taskCode": task_code,
            "taskTyp": self.tasks.get(task_code, {}).get("task_typ", ""),
            "taskStatus": "5" if self.tasks.get(task_code, {}).get("canceled")
            else ("3" if self.tasks.get(task_code, {}).get("finished") else "1"),
            "agvCode": self.tasks.get(task_code, {}).get("agv_code", ""),
        }

    def _db_main_status(self, task_code: str):
        sql = (
            "SELECT CONCAT_WS('|', m.status, a.task_status) FROM main_task m "
            "JOIN agv_task a ON a.main_task_id = m.main_task_id "
            f"WHERE a.agv_task_id = '{sql_quote(task_code)}' ORDER BY m.id DESC LIMIT 1"
        )
        out = mysql_scalar(sql)
        if not out:
            return None
        parts = out.split("|")
        if len(parts) < 2:
            return None
        return parts[0], parts[1]

    def _wait_pair(self, task_code: str, wanted: set[tuple[str, str]], timeout: float):
        deadline = time.time() + timeout
        while time.time() < deadline:
            if self.tasks.get(task_code, {}).get("canceled"):
                return None
            pair = self._db_main_status(task_code)
            if pair in wanted:
                return pair
            time.sleep(0.25)
        return None

    def _callback(self, task_code: str, position: str, *, idle: bool = False, method: str = "agvArrived"):
        task = self.tasks.get(task_code, {})
        path = "/api/v1/mcs/agv/agvCallbackService/agvIdle" if idle else "/api/v1/mcs/agv/agvCallbackService/agvCallback"
        payload = {
            "reqCode": _req_code("rcs"),
            "reqTime": _now(),
            "method": method,
            "robotCode": task.get("agv_code", ""),
            "taskCode": task_code,
            "currentPositionCode": position,
        }
        status, body = http_request_json(POD2_BASE + path, payload, timeout=4.0)
        return status, body

    # ---------------------------------------------------------------- HTTP handlers
    def _handle_gen(self, body, raw, query, headers):
        body = body or {}
        req_code = str(body.get("reqCode") or "")
        task_code = str(body.get("taskCode") or uuid.uuid4().hex)
        task_typ = str(body.get("taskTyp") or "")
        agv_code = str(body.get("agvCode") or "")
        path = body.get("positionCodePath") or []
        with self._lock:
            self._seq += 1
            self.tasks[task_code] = {
                "task_code": task_code,
                "req_task_code": task_code,
                "agv_code": agv_code,
                "task_typ": task_typ,
                "priority": body.get("priority"),
                "path": path,
                "seq": self._seq,
                "canceled": False,
                "arrived": False,
                "finished": False,
                "is_idle": task_typ == "IdleMove",
            }
        log.info("RCS gen task=%s agv=%s type=%s path=%s", task_code, agv_code, task_typ, path)
        if task_typ == "IdleMove":
            threading.Thread(target=self._auto_idle, args=(task_code,), daemon=True).start()
        elif self.auto_arrive:
            threading.Thread(target=self._auto_arrive, args=(task_code,), daemon=True).start()
        return 200, {"reqCode": req_code, "code": "0", "message": "success", "data": task_code}

    def _handle_query(self, body, raw, query, headers):
        body = body or {}
        codes = body.get("taskCodes") or []
        with self._lock:
            data = [self._task_status(str(code)) for code in codes]
        return 200, {
            "reqCode": str(body.get("reqCode") or ""),
            "code": "0",
            "message": "success",
            "data": data,
        }

    def _handle_cancel(self, body, raw, query, headers):
        body = body or {}
        task_code = str(body.get("taskCode") or "")
        with self._lock:
            if task_code in self.tasks:
                self.tasks[task_code]["canceled"] = True
            cancel_delay = self.cancel_delay
        log.info("RCS cancel task=%s", task_code)
        if cancel_delay > 0:
            time.sleep(cancel_delay)
        return 200, {"reqCode": str(body.get("reqCode") or ""), "code": "0", "message": "success"}

    def _handle_continue(self, body, raw, query, headers):
        body = body or {}
        task_code = str(body.get("taskCode") or "")
        log.info("RCS continue task=%s", task_code)
        if self.auto_finish:
            threading.Thread(target=self._auto_continue, args=(task_code,), daemon=True).start()
        return 200, {"reqCode": str(body.get("reqCode") or ""), "code": "0", "message": "success"}

    # ---------------------------------------------------------------- auto behaviours
    def _auto_arrive(self, task_code: str):
        if self.arrival_delay > 0:
            time.sleep(self.arrival_delay)
        if self._wait_pair(task_code, {("AgvMoving", "AgvMoving")}, self.arrival_timeout) is None:
            log.warning("RCS arrival skipped: task %s never reached AgvMoving", task_code)
            return
        task = self.tasks.get(task_code, {})
        path = task.get("path") or []
        position = path[0].get("positionCode", "") if path else ""
        for _ in range(3):
            if task.get("canceled"):
                return
            try:
                status, body = self._callback(task_code, position, method="agvArrived")
            except Exception as exc:  # noqa: BLE001
                log.warning("RCS arrival callback failed: %s", exc)
                time.sleep(0.2)
                continue
            if isinstance(body, dict) and str(body.get("code")) == "0":
                task["arrived"] = True
                pair = self._db_main_status(task_code)
                if pair and pair[0] in ("AgvArrived", "Docking", "DockingCompleted"):
                    log.info("RCS task %s arrived at %s", task_code, position)
                    return
            time.sleep(0.2)
        log.warning("RCS arrival callback did not advance task %s", task_code)

    def _auto_continue(self, task_code: str):
        if self.finish_delay > 0:
            time.sleep(self.finish_delay)
        task = self.tasks.get(task_code, {})
        path = task.get("path") or []
        if task.get("task_typ") == "IdleMove":
            return
        pair = self._wait_pair(
            task_code,
            {("AgvContinue", "AgvContinue"), ("AgvMovingToRepair", "AgvMovingToRepair")},
            self.arrival_timeout,
        )
        if pair is None or task.get("canceled"):
            log.warning("RCS continue skipped: task %s not in expected state", task_code)
            return
        if pair[0] == "AgvMovingToRepair":
            position = path[1].get("positionCode", "") if len(path) > 1 else (path[-1].get("positionCode", "") if path else "")
            for _ in range(3):
                try:
                    self._callback(task_code, position, method="agvArrivedInRepair")
                except Exception as exc:  # noqa: BLE001
                    log.warning("RCS repair callback failed: %s", exc)
                    time.sleep(0.2)
                    continue
                if self._wait_pair(task_code, {("AgvArrivedInRepair", "AgvArrivedInRepair")}, 3.0) is not None:
                    break
                time.sleep(0.2)
            else:
                log.warning("RCS repair arrival did not reach AgvArrivedInRepair for task %s", task_code)
                return
            if self.repair_clear_callback is not None:
                # Test automation for the operator taking the NG material away.
                time.sleep(self.repair_clear_delay)
                self.repair_clear_callback(str(task.get("agv_code") or ""))
            return
        position = path[-1].get("positionCode", "") if path else ""
        for _ in range(3):
            try:
                status, body = self._callback(task_code, position, method="agvTaskCompelete")
            except Exception as exc:  # noqa: BLE001
                log.warning("RCS finish callback failed: %s", exc)
                time.sleep(0.2)
                continue
            if isinstance(body, dict) and str(body.get("code")) == "0":
                pair2 = self._db_main_status(task_code)
                if pair2 and pair2[0] == "Finished":
                    task["finished"] = True
                    log.info("RCS task %s finished at %s", task_code, position)
                    return
            time.sleep(0.2)
        log.warning("RCS finish callback did not finish task %s", task_code)

    def _auto_idle(self, task_code: str):
        if self.idle_delay > 0:
            time.sleep(self.idle_delay)
        deadline = time.time() + self.arrival_timeout
        while time.time() < deadline:
            if self.tasks.get(task_code, {}).get("canceled"):
                return
            cnt = mysql_scalar(
                "SELECT COUNT(*) FROM agv_idle_schedule_task WHERE "
                f"agv_task_id = '{sql_quote(task_code)}' "
                "AND deleted_time IS NULL"
            )
            if cnt not in ("", "0"):
                break
            time.sleep(0.25)
        else:
            log.warning("RCS idle task %s was not recorded by pod2", task_code)
            return
        task = self.tasks.get(task_code, {})
        path = task.get("path") or []
        position = path[-1].get("positionCode", "") if path else ""
        try:
            self._callback(task_code, position, idle=True, method="agvIdle")
            self.tasks[task_code]["finished"] = True
            log.info("RCS idle task %s finished", task_code)
        except Exception as exc:  # noqa: BLE001
            log.warning("RCS idle callback failed: %s", exc)

    def configure(self, **kwargs):
        with self._lock:
            for key in ("auto_arrive", "auto_finish", "finish_delay", "arrival_delay",
                        "cancel_delay", "idle_delay", "arrival_timeout"):
                if key in kwargs and kwargs[key] is not None:
                    setattr(self, key, kwargs[key])

    def set_repair_clear_callback(self, callback):
        with self._lock:
            self.repair_clear_callback = callback

    def reset(self):
        with self._lock:
            self.tasks.clear()
            self._seq = 0

    def force_arrive(self, task_code: str | None = None):
        codes = [task_code] if task_code else [
            code for code, task in self.tasks.items()
            if not task.get("is_idle") and not task.get("canceled") and not task.get("arrived")
        ]
        for code in codes:
            threading.Thread(target=self._auto_arrive, args=(code,), daemon=True).start()

    def snapshot(self):
        with self._lock:
            return {"tasks": dict(self.tasks)}


class DeviceSimulator:
    """HTTP-side simulation of buffer and lifter middleware.

    Both device types share one listening port, matching the project's config
    where BufferPort/LifterPort/TcsPort are all the same value. The payload shape
    (array vs object, and the portId prefix) identifies the device type.
    """

    BUFFER_IDS = ("01",)
    LIFTER_IDS = ("01", "03", "04")

    def __init__(self, control_ports: tuple[str, ...] = ("0201FG1", "0201FD2", "0301FG1",
                                                          "0303FD1", "0304FD1"), *,
                 buffer_ids: tuple[str, ...] | None = None,
                 lifter_ids: tuple[str, ...] | None = None,
                 host: str = "127.0.0.1",
                 auto_complete_delay: float = 0.35,
                 duplicate_callback_after_finish_delay: float = 0.0):
        self._lock = threading.RLock()
        self._callback_lock = threading.Lock()
        self.buffer_ids = tuple(buffer_ids) if buffer_ids is not None else self.BUFFER_IDS
        self.lifter_ids = tuple(lifter_ids) if lifter_ids is not None else self.LIFTER_IDS
        self.buffer_tasks: dict[str, dict] = {}
        self.lifter_tasks: dict[str, dict] = {}
        self._seq = 0
        self.auto_complete_delay = float(auto_complete_delay)
        self.duplicate_callback_after_finish_delay = float(duplicate_callback_after_finish_delay)
        self._stop = threading.Event()
        self._device_keys = [("02", device_id) for device_id in self.buffer_ids] + [
            ("03", device_id) for device_id in self.lifter_ids
        ]
        self._status_initialized = {f"{dt}:{did}": False for dt, did in self._device_keys}
        self._write_task_code = {
            **{f"02:{did}": {"FG11": "", "FG12": "", "FD21": "", "FD22": ""} for did in self.buffer_ids},
            **{f"03:{did}": "" for did in self.lifter_ids},
        }
        paths = "/api/v1/midware"
        routes = {
            ("POST", f"{paths}/taskControl/genDeviceTask"): self._handle_gen,
            ("POST", f"{paths}/taskControl/agvArrived"): self._handle_agv_arrived,
            ("POST", f"{paths}/taskControl/deviceTaskCancel"): self._handle_cancel,
            ("POST", f"{paths}/warningAlarm/setDeviceWarningAlarm"): self._handle_warning,
            ("GET", f"{paths}/info/getDeviceInfo"): self._handle_device_info,
        }
        server_name = "device-sim-" + "-".join(self.buffer_ids + self.lifter_ids)
        self._server, self._thread = start_http_server(host, DEVICE_SIM_PORT, routes, server_name)
        self._heartbeat_thread = threading.Thread(target=self._heartbeat_loop, name="device-heartbeat", daemon=True)
        self._heartbeat_thread.start()

    # ---------------------------------------------------------------- helpers
    @staticmethod
    def _device_id(port_id: str) -> str:
        return str(port_id)[2:4] if len(str(port_id)) >= 4 else ""

    def _buffer_task_code_map(self, device_id: str) -> dict:
        mapping = {"FG11": "", "FG12": "", "FD21": "", "FD22": ""}
        with self._lock:
            tasks = sorted(
                (t for t in self.buffer_tasks.values() if t["device_id"] == device_id and not t["canceled"]),
                key=lambda t: t["seq"],
            )
            for task in tasks:
                code = task["task_code"]
                port_id = task["port_id"]
                family = port_id[4:6] if len(port_id) >= 7 else ""
                port_num = port_id[6:7] if len(port_id) >= 7 else ""
                if family not in ("FG", "FD"):
                    continue
                for floor in task["floors"]:
                    key = f"{family}{port_num}{floor}"
                    if key in mapping:
                        mapping[key] = code
            # pod2's buffer online check reads a fixed pair of keys per direction.
            # Mirror the current task number so that a single-floor request is
            # also seen when the code looks at the other floor key.
            for direction in ("FG", "FD"):
                latest = [t for t in tasks if t["port_id"][4:6] == direction]
                if latest:
                    code = latest[-1]["task_code"]
                    prefix = f"{direction}1" if direction == "FG" else "FD2"
                    for suffix in ("1", "2"):
                        key = f"{prefix}{suffix}"
                        if key in mapping:
                            mapping[key] = code
        return mapping

    def _lifter_task_code(self, device_id: str) -> str:
        with self._lock:
            tasks = sorted(
                (t for t in self.lifter_tasks.values() if t["device_id"] == device_id and not t["canceled"]),
                key=lambda t: t["seq"],
            )
            return tasks[-1]["task_code"] if tasks else "0"

    def _send_status(self, device_type: str, device_id: str) -> bool:
        if device_type == "02":
            write_task_code = self._buffer_task_code_map(device_id)
            param = {
                "writeAliveCount": "1",
                "writeWarningCode1": "0000000000000000",
                "writeAlarmCode1": "0000000000000000",
                "writeTaskStatus": {"FG11": "0", "FG12": "0", "FD21": "0", "FD22": "0"},
                "writeTaskCode": write_task_code,
                "writeAgvCode": {"FG11": "0", "FG12": "0", "FD21": "0", "FD22": "0"},
                "writeAgvArrived": {"FG11": "0", "FG12": "0", "FD21": "0", "FD22": "0"},
                "writeMcsTaskCancel": "0",
                "readAliveCount": "1",
                "readUsableStatus": "1",
                "readWarningCode1": "0000000000000000",
                "readWarningCode2": "0000000000000000",
                "readAlarmCode1": "0000000000000000",
                "readAlarmCode2": "0000000000000000",
                "readTaskCall": {"FG11": "0", "FG12": "0", "FD21": "0", "FD22": "0"},
                "readLoadType": {"FG11": "2", "FG12": "2", "FD21": "1", "FD22": "1"},
                "readMaterialType": {"FG11": "None", "FG12": "None", "FD21": "None", "FD22": "None"},
                "readTaskStatus": {"FG11": "0", "FG12": "0", "FD21": "0", "FD22": "0"},
                "readMcsTaskCancel": "0",
            }
        else:
            write_task_code = self._lifter_task_code(device_id)
            param = {
                "writeAliveCount": "1",
                "writeWarningCode1": "0000000000000000",
                "writeAlarmCode1": "0000000000000000",
                "writeTaskStatus": "0",
                "writeTaskCode": write_task_code,
                "writeAgvWorkFloor": "0",
                "writeAgvCode": "0",
                "writeAgvArrived": "0",
                "writeMcsTaskCancel": "0",
                "writePlcAutoTaskAbort": "0",
                "readAliveCount": "1",
                "readUsableStatus": "1",
                "readWarningCode1": "0000000000000000",
                "readWarningCode2": "0000000000000000",
                "readAlarmCode1": "0000000000000000",
                "readAlarmCode2": "0000000000000000",
                "readAlarmCode3": "0000000000000000",
                "readAlarmCode4": "0000000000000000",
                "readAlarmCode5": "0000000000000000",
                "readCallFloor": "0",
                "readLoadType": "0",
                "readMaterialType": "0",
                "readTaskStatus": "0",
                "readMcsTaskCancel": "0",
                "readPlcAutoTaskAbort": "0",
            }
        payload = {
            "reqCode": _req_code("sim-status"),
            "reqTime": _now(),
            "deviceType": device_type,
            "deviceId": device_id,
            "param": param,
        }
        body = post_to_pod2_once("/api/v1/mcs/notify/deviceStatusChange", payload)
        return isinstance(body, tuple) and body[0] == 200 and isinstance(body[1], dict) and str(body[1].get("code")) == "0"

    def _heartbeat_loop(self):
        counter = 10
        while not self._stop.wait(3.0):
            counter += 1
            for device_type, device_id in self._device_keys:
                key = f"{device_type}:{device_id}"
                if not self._status_initialized[key]:
                    self._status_initialized[key] = self._send_status(device_type, device_id)
                for path, payload in (
                    ("/api/v1/mcs/notify/midwareHeartbeat", {
                        "reqCode": _req_code("sim-midhb"), "reqTime": _now(),
                        "deviceType": device_type, "deviceId": device_id,
                    }),
                    ("/api/v1/mcs/notify/deviceHeartbeat", {
                        "reqCode": _req_code("sim-devhb"), "reqTime": _now(),
                        "deviceType": device_type, "deviceId": device_id,
                        "readAliveCount": str(counter),
                    }),
                ):
                    post_to_pod2_once(path, payload)

    # ---------------------------------------------------------------- HTTP handlers
    def _handle_gen(self, body, raw, query, headers):
        body = body or {}
        req_code = str(body.get("reqCode") or "")
        param = body.get("param")
        if isinstance(param, list):
            grouped: dict[str, dict] = {}
            data = []
            with self._lock:
                for item in param:
                    if not isinstance(item, dict):
                        continue
                    port_id = str(item.get("portId") or "")
                    task_code = str(item.get("taskCode") or "")
                    if not port_id or not task_code:
                        continue
                    device_id = self._device_id(port_id)
                    self._seq += 1
                    task = grouped.get(task_code)
                    if task is None:
                        task = {
                            "task_code": task_code,
                            "port_id": port_id,
                            "device_id": device_id,
                            "device_type": "02",
                            "agv_id": str(item.get("agvId") or ""),
                            "floors": [],
                            "arrived": set(),
                            "sequenced": set(),
                            "finished": set(),
                            "cleared": False,
                            "seq": self._seq,
                            "canceled": False,
                        }
                        grouped[task_code] = task
                    floor = str(item.get("floor") or "")
                    if floor and floor not in task["floors"]:
                        task["floors"].append(floor)
                    data.append({
                        "portId": port_id, "taskCode": task_code,
                        "agvId": str(item.get("agvId") or ""), "taskTriggerReply": "1",
                    })
                self.buffer_tasks.update(grouped)
            for task in grouped.values():
                threading.Thread(target=self._send_status_deferred, args=("02", task["device_id"]), daemon=True).start()
            log.info("buffer genDeviceTask %s", {k: v["floors"] for k, v in grouped.items()})
            return 200, {"reqCode": req_code, "code": "0", "message": "success", "data": data}
        if isinstance(param, dict):
            port_id = str(param.get("portId") or "")
            task_code = str(param.get("taskCode") or "")
            device_id = self._device_id(port_id)
            with self._lock:
                self._seq += 1
                self.lifter_tasks[task_code] = {
                    "task_code": task_code,
                    "port_id": port_id,
                    "device_id": device_id,
                    "device_type": "03",
                    "agv_id": str(param.get("agvId") or ""),
                    "agv_work_floor": str(param.get("agvWorkFloor") or ""),
                    "arrived": False,
                    "cleared": False,
                    "seq": self._seq,
                    "canceled": False,
                }
            threading.Thread(target=self._send_status_deferred, args=("03", device_id), daemon=True).start()
            log.info("lifter genDeviceTask %s", task_code)
            return 200, {"reqCode": req_code, "code": "0", "message": "success"}
        log.warning("genDeviceTask with unexpected param: %r", param)
        return 200, {"reqCode": req_code, "code": "0", "message": "success"}

    def _send_status_deferred(self, device_type: str, device_id: str):
        time.sleep(0.05)
        self._send_status(device_type, device_id)

    def _handle_agv_arrived(self, body, raw, query, headers):
        body = body or {}
        req_code = str(body.get("reqCode") or "")
        param = body.get("param")
        if isinstance(param, list):
            for item in param:
                if not isinstance(item, dict):
                    continue
                task_code = str(item.get("taskCode") or "")
                floor = str(item.get("floor") or "")
                with self._lock:
                    task = self.buffer_tasks.get(task_code)
                    if task is None or task["canceled"] or floor in task["arrived"]:
                        continue
                    task["arrived"].add(floor)
                threading.Thread(target=self._complete_buffer_floor, args=(task_code, floor), daemon=True).start()
            log.info("buffer agvArrived %s", [i.get("taskCode") for i in param if isinstance(i, dict)])
            return 200, {"reqCode": req_code, "code": "0", "message": "success", "data": []}
        if isinstance(param, dict):
            task_code = str(param.get("taskCode") or "")
            with self._lock:
                task = self.lifter_tasks.get(task_code)
                if task is not None and not task["canceled"] and not task["arrived"]:
                    task["arrived"] = True
                    schedule = True
                    dual_floor = task.get("agv_work_floor") == "3"
                    device_id = task["device_id"]
                else:
                    schedule = False
                    dual_floor = False
            if schedule:
                threading.Thread(target=self._complete_lifter_task, args=(task_code,), daemon=True).start()
                if dual_floor:
                    # For a two-layer lifter task pod2 waits for the lifter's
                    # "ready for the second layer" request before sending the
                    # lower roller floor arrival signal.
                    threading.Thread(target=self._send_auto_task_abort,
                                     args=(device_id, task_code), daemon=True).start()
            log.info("lifter agvArrived %s", task_code)
            return 200, {"reqCode": req_code, "code": "0", "message": "success"}
        return 200, {"reqCode": req_code, "code": "0", "message": "success"}

    def _send_auto_task_abort(self, device_id: str, task_code: str):
        time.sleep(0.1)
        payload = {
            "reqCode": _req_code("sim-autoabort"),
            "reqTime": _now(),
            "deviceType": "03",
            "deviceId": device_id,
            "param": {"taskCode": task_code, "autoTaskAbort": "1"},
        }
        body = post_to_pod2("/api/v1/mcs/plc/autoTaskAbort", payload, attempts=5, delay=0.2)
        log.info("lifter dual-floor autoTaskAbort task=%s result=%r", task_code, body is not None)

    def _complete_buffer_floor(self, task_code: str, floor: str):
        time.sleep(self.auto_complete_delay)
        with self._lock:
            task = self.buffer_tasks.get(task_code)
            if task is None or task["canceled"] or floor in task["sequenced"]:
                return
            task["sequenced"].add(floor)
            device_id = task["device_id"]
            port_id = task["port_id"]
            agv_id = task["agv_id"]
        payload = {
            "reqCode": _req_code("sim-cb"),
            "reqTime": _now(),
            "deviceType": "02",
            "deviceId": device_id,
            "param": {
                "taskCode": task_code,
                "portId": port_id,
                "floor": floor,
                "agvId": agv_id,
                "taskStatus": "7",
            },
        }
        with self._callback_lock:
            body = post_to_pod2("/api/v1/mcs/notify/deviceTaskCallback", payload, attempts=10, delay=0.2)
        log.info("buffer floor callback %s floor=%s result=%r", task_code, floor, body is not None)
        if body is not None:
            self._schedule_duplicate_callback(task_code, payload)
        if body is not None:
            send_clear = False
            with self._lock:
                task = self.buffer_tasks.get(task_code)
                if task is not None:
                    task["finished"].add(floor)
                    if len(task["finished"]) >= len(task["floors"]) and not task["cleared"]:
                        task["cleared"] = True
                        send_clear = True
            if send_clear:
                self._clear_buffer_demand(task_code)

    def _complete_lifter_task(self, task_code: str):
        time.sleep(self.auto_complete_delay)
        with self._lock:
            task = self.lifter_tasks.get(task_code)
            if task is None or task["canceled"]:
                return
            device_id = task["device_id"]
        payload = {
            "reqCode": _req_code("sim-cb"),
            "reqTime": _now(),
            "deviceType": "03",
            "deviceId": device_id,
            "param": {"taskCode": task_code, "taskStatus": "7"},
        }
        with self._callback_lock:
            body = post_to_pod2("/api/v1/mcs/notify/deviceTaskCallback", payload, attempts=10, delay=0.2)
        log.info("lifter task callback %s result=%r", task_code, body is not None)
        if body is not None:
            self._schedule_duplicate_callback(task_code, payload)
        if body is not None:
            with self._lock:
                task = self.lifter_tasks.get(task_code)
                send_clear = task is not None and not task.get("cleared", False)
                if task is not None:
                    task["cleared"] = True
            if send_clear:
                self._clear_lifter_demand(task_code)

    def _schedule_duplicate_callback(self, task_code: str, payload: dict) -> None:
        if self.duplicate_callback_after_finish_delay <= 0:
            return

        def send_duplicate() -> None:
            deadline = time.time() + 120
            status = ""
            while time.time() < deadline:
                status = mysql_scalar(
                    "SELECT m.status FROM tcs_task t "
                    "JOIN main_task m ON m.main_task_id=t.main_task_id "
                    f"WHERE t.tcs_task_id='{sql_quote(task_code)}' LIMIT 1"
                )
                if status == "Finished":
                    break
                time.sleep(0.5)
            if status != "Finished":
                log.warning("duplicate callback skipped: main task for %s is not Finished (status=%r)", task_code, status)
                return
            time.sleep(self.duplicate_callback_after_finish_delay)
            with self._callback_lock:
                body = post_to_pod2("/api/v1/mcs/notify/deviceTaskCallback", payload, attempts=10, delay=0.2)
            log.info("late duplicate device callback %s result=%r", task_code, body is not None)

        threading.Thread(target=send_duplicate, daemon=True).start()

    def _clear_buffer_demand(self, task_code: str):
        with self._lock:
            task = self.buffer_tasks.get(task_code)
            if task is None:
                return
            port_id = task["port_id"]
            device_id = task["device_id"]
        load_type = "2" if "FG" in port_id else "1"
        payload = {
            "reqCode": _req_code("sim-clear"),
            "reqTime": _now(),
            "deviceType": "02",
            "deviceId": device_id,
            "param": [{
                "portId": port_id,
                "loadType": load_type,
                "floors": [
                    {"floor": "1", "taskCall": "None", "materialType": "None"},
                    {"floor": "2", "taskCall": "None", "materialType": "None"},
                ],
            }],
        }
        post_to_pod2("/api/v1/mcs/notify/deviceCallRequest", payload, attempts=5, delay=0.2)
        self._send_status("02", device_id)
        log.info("buffer demand cleared after %s (port=%s)", task_code, port_id)

    def _clear_lifter_demand(self, task_code: str):
        with self._lock:
            task = self.lifter_tasks.get(task_code)
            if task is None:
                return
            port_id = task["port_id"]
            device_id = task["device_id"]
        load_type = "2" if "FG" in port_id else "1"
        payload = {
            "reqCode": _req_code("sim-clear"),
            "reqTime": _now(),
            "deviceType": "03",
            "deviceId": device_id,
            "param": {
                "portId": port_id,
                "loadType": load_type,
                "callFloor": "0",
                "materialType": "0",
            },
        }
        post_to_pod2("/api/v1/mcs/notify/deviceCallRequest", payload, attempts=5, delay=0.2)
        self._send_status("03", device_id)
        log.info("lifter demand cleared after %s (port=%s)", task_code, port_id)

    def _handle_cancel(self, body, raw, query, headers):
        body = body or {}
        req_code = str(body.get("reqCode") or "")
        if "mcsTaskCancel" in body:
            with self._lock:
                for task in self.lifter_tasks.values():
                    if not task["canceled"]:
                        task["canceled"] = True
            log.info("lifter cancel")
        else:
            param = body.get("param") or {}
            port_id = str(param.get("portId") or "")
            with self._lock:
                for task in self.buffer_tasks.values():
                    if not task["canceled"] and (not port_id or task["port_id"] == port_id):
                        task["canceled"] = True
            log.info("buffer cancel port=%s", port_id)
        return 200, {"reqCode": req_code, "code": "0", "message": "success"}

    def _handle_warning(self, body, raw, query, headers):
        body = body or {}
        log.info("setDeviceWarningAlarm %s", body)
        return 200, {
            "reqCode": str(body.get("reqCode") or ""),
            "code": "0",
            "message": "success",
        }

    def _handle_device_info(self, body, raw, query, headers):
        req_code = ""
        if body and isinstance(body, dict):
            req_code = str(body.get("reqCode") or "")
        elif raw:
            try:
                text = raw.decode("utf-8", errors="replace")
                if "reqCode=" in text:
                    req_code = text.split("reqCode=", 1)[1].split("&", 1)[0]
            except Exception:  # noqa: BLE001
                pass
        write_task_code = self._buffer_task_code_map(self.buffer_ids[0]) if self.buffer_ids else {
            "FG11": "", "FG12": "", "FD21": "", "FD22": "",
        }
        return 200, {
            "reqCode": req_code,
            "code": "0",
            "message": "success",
            "data": {
                "writeAliveCount": "1",
                "writeWarningCode1": "0000000000000000",
                "writeAlarmCode1": "0000000000000000",
                "writeTaskStatus": {"FG11": "0", "FG12": "0", "FD21": "0", "FD22": "0"},
                "writeTaskCode": write_task_code,
                "writeAgvCode": {"FG11": "0", "FG12": "0", "FD21": "0", "FD22": "0"},
                "writeAgvArrived": {"FG11": "0", "FG12": "0", "FD21": "0", "FD22": "0"},
                "writeMcsTaskCancel": "0",
                "readAliveCount": "1",
                "readUsableStatus": "1",
                "readWarningCode1": "0000000000000000",
                "readWarningCode2": "0000000000000000",
                "readAlarmCode1": "0000000000000000",
                "readAlarmCode2": "0000000000000000",
                "readTaskCall": {"FG11": "0", "FG12": "0", "FD21": "0", "FD22": "0"},
                "readLoadType": {"FG11": "2", "FG12": "2", "FD21": "1", "FD22": "1"},
                "readTaskStatus": {"FG11": "0", "FG12": "0", "FD21": "0", "FD22": "0"},
                "readMcsTaskCancel": "0",
            },
        }

    # ---------------------------------------------------------------- public helpers
    def reset(self):
        with self._lock:
            self.buffer_tasks.clear()
            self.lifter_tasks.clear()
            self._seq = 0
            self._status_initialized = {f"{dt}:{did}": False for dt, did in self._device_keys}
            self._write_task_code = {
                **{f"02:{did}": {"FG11": "", "FG12": "", "FD21": "", "FD22": ""} for did in self.buffer_ids},
                **{f"03:{did}": "" for did in self.lifter_ids},
            }

    def snapshot(self):
        with self._lock:
            return {
                "buffer_tasks": {
                    k: {
                        **v,
                        "arrived": sorted(v["arrived"]),
                        "sequenced": sorted(v["sequenced"]),
                        "finished": sorted(v["finished"]),
                    }
                    for k, v in self.buffer_tasks.items()
                },
                "lifter_tasks": dict(self.lifter_tasks),
                "buffer_write_task_code": (
                    self._buffer_task_code_map(self.buffer_ids[0]) if self.buffer_ids else {}
                ),
                "lifter_write_task_code": (
                    self._lifter_task_code(self.lifter_ids[0]) if self.lifter_ids else "0"
                ),
            }


class ControlServer:
    def __init__(self, plc, rcs: RcsSimulator, devices: DeviceSimulator):
        self.plc = plc
        self.rcs = rcs
        self.devices = devices
        routes = {
            ("GET", "/health"): self._health,
            ("GET", "/wait"): self._wait,
            ("GET", "/state"): self._state,
            ("POST", "/reset"): self._reset,
            ("POST", "/plc/manual-next-station"): self._manual_next_station,
            ("POST", "/plc/product"): self._product,
            ("POST", "/plc/alarm"): self._alarm,
            ("POST", "/plc/auto-online"): self._auto_online,
            ("POST", "/plc/complete"): self._complete,
            ("POST", "/rcs/config"): self._rcs_config,
            ("POST", "/rcs/arrive"): self._rcs_arrive,
        }
        self._server, self._thread = start_http_server("127.0.0.1", CONTROL_PORT, routes, "control")

    def _health(self, body, raw, query, headers):
        return 200, {"ok": True, "time": _now()}

    def _wait(self, body, raw, query, headers):
        sql = (query.get("sql") or [""])[0]
        expect = (query.get("expect") or [""])[0]
        timeout_raw = (query.get("timeout") or ["30"])[0]
        if not sql or not sql.lstrip().lower().startswith(("select", "show")):
            return 400, {"ok": False, "error": "only SELECT/SHOW is allowed"}
        try:
            timeout = float(timeout_raw)
        except ValueError:
            timeout = 30.0
        deadline = time.time() + timeout
        last = ""
        while time.time() < deadline:
            try:
                last = mysql_scalar(sql)
                if last == expect:
                    return 200, {"ok": True, "value": last}
            except Exception as exc:  # noqa: BLE001
                last = f"ERROR: {exc}"
            time.sleep(0.25)
        return 408, {"ok": False, "value": last, "timeout": timeout}

    def _state(self, body, raw, query, headers):
        return 200, {"plc": self.plc.snapshot(), "rcs": self.rcs.snapshot(), "devices": self.devices.snapshot()}

    def _reset(self, body, raw, query, headers):
        self.plc.reset()
        self.rcs.reset()
        self.devices.reset()
        return 200, {"ok": True}

    def _manual_next_station(self, body, raw, query, headers):
        body = body or {}
        self.plc.manual_next_station(int(body["floor"]), int(body["nextStationType"]), int(body["materialType"]))
        return 200, {"ok": True}

    def _product(self, body, raw, query, headers):
        body = body or {}
        self.plc.set_product(int(body["floor"]), bool(body.get("present", True)))
        return 200, {"ok": True}

    def _alarm(self, body, raw, query, headers):
        body = body or {}
        self.plc.set_alarm(body["kind"], int(body["value"]))
        return 200, {"ok": True}

    def _auto_online(self, body, raw, query, headers):
        body = body or {}
        self.plc.set_auto_online(int(body.get("value", 1)))
        return 200, {"ok": True}

    def _complete(self, body, raw, query, headers):
        body = body or {}
        self.plc.force_complete(int(body["floor"]))
        return 200, {"ok": True}

    def _rcs_config(self, body, raw, query, headers):
        body = body or {}
        self.rcs.configure(**body)
        return 200, {"ok": True}

    def _rcs_arrive(self, body, raw, query, headers):
        body = body or {}
        self.rcs.force_arrive(body.get("taskCode"))
        return 200, {"ok": True}
