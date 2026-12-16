#!/usr/bin/env python3
from __future__ import annotations

import argparse
import json
import os
import shutil
import socket
import subprocess
import sys
import time
from datetime import datetime
from pathlib import Path

HARNESS_DIR = Path(__file__).resolve().parent / "harness"
sys.path.insert(0, str(HARNESS_DIR))

import common  # noqa: E402

BASELINE_SQL = Path(__file__).resolve().parent / "sql" / "baseline.sql"
POD2_BINARY = common.RUNTIME_DIR / "pod2.exe"
NO_WINDOW = {"creationflags": 0x08000000} if os.name == "nt" else {}
EMPTY_FLOORS = (
    '[{"floor":"1","taskCall":"None","materialType":"None"},'
    '{"floor":"2","taskCall":"None","materialType":"None"}]'
)


# --------------------------------------------------------------------------- helpers
def _tail(path: Path, lines: int = 40) -> str:
    try:
        data = path.read_text(encoding="utf-8", errors="replace").splitlines()
        return "\n".join(data[-lines:])
    except OSError:
        return ""


def _read_pids() -> dict:
    try:
        return json.loads(common.PIDS_FILE.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError):
        return {}


def _pid_alive(pid: int) -> bool:
    if os.name == "nt":
        proc = subprocess.run(
            ["tasklist", "/FI", f"PID eq {pid}", "/FO", "CSV", "/NH"],
            capture_output=True, text=True, encoding="utf-8", errors="replace",
            **NO_WINDOW,
        )
        return str(pid) in proc.stdout
    try:
        os.kill(pid, 0)
        return True
    except OSError:
        return False


def _spawn(name: str, cmd: list[str], cwd: Path) -> subprocess.Popen:
    log_path = common.LOGS_DIR / f"{name}.log"
    log_path.parent.mkdir(parents=True, exist_ok=True)
    out = open(log_path, "ab")
    kwargs = {
        "stdin": subprocess.DEVNULL,
        "stdout": out,
        "stderr": subprocess.STDOUT,
        "cwd": str(cwd),
        "close_fds": True,
    }
    if os.name == "nt":
        kwargs["creationflags"] = 0x00000008 | 0x00000200  # DETACHED_PROCESS | CREATE_NEW_PROCESS_GROUP
    else:
        kwargs["start_new_session"] = True
    proc = subprocess.Popen(cmd, **kwargs)
    out.close()
    return proc


def _kill_tree(pid: int) -> None:
    if os.name == "nt":
        subprocess.run(["taskkill", "/PID", str(pid), "/T", "/F"], capture_output=True, **NO_WINDOW)
    else:
        try:
            os.kill(pid, 15)
        except OSError:
            pass


def _write_pids(services: dict, agv_count: int = 1, device_mode: str = "minimal") -> None:
    payload = {
        "started_at": datetime.now().isoformat(timespec="seconds"),
        "agv_count": agv_count,
        "device_mode": device_mode,
        "services": services,
    }
    common.PIDS_FILE.write_text(json.dumps(payload, ensure_ascii=False, indent=2), encoding="utf-8")


def _ports_busy(ports: list[tuple[str, int]]) -> list[str]:
    busy = []
    for host, port in ports:
        try:
            with socket.create_connection((host, port), timeout=0.3):
                busy.append(f"{host}:{port}")
        except OSError:
            pass
    return busy


def _active_profiles(agv_count: int) -> list[dict]:
    if agv_count < 1 or agv_count > len(common.AGV_PROFILES):
        raise ValueError(f"agv_count must be between 1 and {len(common.AGV_PROFILES)}")
    return list(common.AGV_PROFILES[:agv_count])


def _roller_stage_dir(index: int, profile: dict) -> Path:
    if index == 0:
        return common.ROLLER_STAGE_DIR
    return common.RUNTIME_DIR / f"roller_pi_{profile['roller_id']}"


def _profiles_baseline_sql(profiles: list[dict]) -> str:
    lines = []
    for profile in profiles:
        roller_id = profile["roller_id"]
        agv_id = profile["agv_id"]
        worker_id = profile["worker_id"]
        host = profile["host"]
        lines.extend([
            "UPDATE roller "
            f"SET roller_ip='{host}', bind_agv_id='{agv_id}', upper_floor=2, lower_floor=2, "
            f"floors='{EMPTY_FLOORS}', mid_ware_net_status=2, plc_net_status=2, "
            "usable_status=1, enable_status=1, buffer_down_vulcan_task_limit_num=5, "
            "buffer_down_umbriel_task_limit_num=5, lifter_down_vulcan_task_limit_num=5, "
            "lifter_down_umbriel_task_limit_num=5, material_type_limit=1, update_time=NOW() "
            f"WHERE roller_id='{roller_id}';",
            f"DELETE FROM roller_status WHERE device_id='{roller_id}';",
            "UPDATE agv "
            "SET `lock`=-1, is_idle_schedule=-1, current_position=stay_point_a "
            f"WHERE agv_id='{agv_id}';",
            "UPDATE worker "
            f"SET status='RollerAbnormal', floors='{EMPTY_FLOORS}', update_time=NOW() "
            f"WHERE worker_id='{worker_id}';",
        ])
    return "\n".join(lines) + "\n"


def _all_devices_baseline_sql() -> str:
    lines = []
    for buffer_id in common.ALL_BUFFER_IDS:
        host = common.buffer_host(buffer_id)
        lines.append(
            "UPDATE buffer "
            f"SET buffer_ip='{host}', mid_ware_net_status=2, plc_net_status=2, "
            f"usable_status=1, enable_status=1, update_time=NOW() WHERE buffer_id='{buffer_id}';"
        )
    for lifter_id in common.ALL_LIFTER_IDS:
        host = common.lifter_host(lifter_id)
        lines.append(
            "UPDATE lifter "
            f"SET lifter_ip='{host}', mid_ware_net_status=2, plc_net_status=2, "
            f"usable_status=1, enable_status=1, update_time=NOW() WHERE lifter_id='{lifter_id}';"
        )
    lines.extend([
        "DELETE FROM buffer_status;",
        "DELETE FROM lifter_status;",
        "UPDATE port "
        f"SET `lock`=-1, status=-1, floors='{EMPTY_FLOORS}', update_time=NOW();",
    ])
    return "\n".join(lines) + "\n"


def _apply_generated_sql(name: str, sql: str) -> None:
    path = common.RUNTIME_DIR / name
    path.write_text(sql, encoding="utf-8")
    common.mysql_apply_file(path)


def _apply_scenario_locks(entry: dict | None) -> None:
    if not entry:
        return
    locked = [str(agv_id) for agv_id in entry.get("lockedAgvIds", [])]
    if not locked:
        return
    agv_ids = ", ".join(f"'{agv_id}'" for agv_id in locked)
    common.mysql_exec(
        f"UPDATE agv SET `lock`=1, is_idle_schedule=-1 WHERE agv_id IN ({agv_ids});"
    )
    common.mysql_exec(
        f"UPDATE worker SET status='Working', update_time=NOW() WHERE agv_id IN ({agv_ids});"
    )


# --------------------------------------------------------------------------- preparation
def stop_services(*, include_redis: bool = True) -> None:
    payload = _read_pids()
    for service in payload.get("services", {}).values():
        pid = service.get("pid")
        if pid and _pid_alive(int(pid)):
            _kill_tree(int(pid))
    try:
        common.PIDS_FILE.unlink()
    except OSError:
        pass
    if include_redis:
        common.stop_test_redis()


def build_pod2() -> None:
    common.ensure_runtime_dirs()
    proc = subprocess.run(
        ["go", "build", "-o", str(POD2_BINARY), "."],
        cwd=str(common.PROJECT_ROOT),
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        **NO_WINDOW,
    )
    if proc.returncode != 0:
        raise RuntimeError(f"go build failed:\n{proc.stdout}\n{proc.stderr}")
    if not POD2_BINARY.exists():
        raise RuntimeError("go build did not produce pod2.exe")


def stage_rollers(agv_count: int = 1) -> None:
    common.ensure_runtime_dirs()
    if not common.ROLLER_SOURCE.exists():
        raise RuntimeError(f"roller_pi source not found: {common.ROLLER_SOURCE}")
    for index, profile in enumerate(_active_profiles(agv_count)):
        stage_dir = _roller_stage_dir(index, profile)
        if stage_dir.exists():
            shutil.rmtree(stage_dir, ignore_errors=True)
        shutil.copytree(
            common.ROLLER_SOURCE,
            stage_dir,
            ignore=shutil.ignore_patterns("__pycache__", "*.pyc", "logfile", "*.log", ".gitignore", "README.md"),
        )
        (stage_dir / "log" / "logfile").mkdir(parents=True, exist_ok=True)
        config = {
            "pi_id": profile["roller_id"],
            "device_type": "01",
            "roller_wired_ip": "127.0.0.1",
            "roller_port": str(profile["plc_port"]),
            "mcs_wlan_ip": "127.0.0.1",
            "mcs_port": str(common.POD2_PORT),
        }
        (stage_dir / "config" / "rollerConfig.json").write_text(
            json.dumps(config, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
        )


def write_test_config() -> None:
    cfg = common.load_ini()
    get = lambda section, key, default="": cfg.get(section, key, fallback=default)  # noqa: E731
    text = f"""[server]
AppMode = release
HTTPPort = :{common.POD2_PORT}

[database]
Db = {get('database', 'Db', 'mysql')}
DbHost = {get('database', 'DbHost', '127.0.0.1')}
DbPort = {get('database', 'DbPort', '3306')}
DbUser = {get('database', 'DbUser', 'root')}
DbPassWord = {get('database', 'DbPassWord', '123456')}
DbName = {common.TEST_DB}
RedisHost = {get('database', 'RedisHost', '127.0.0.1')}
RedisPort = {common.TEST_REDIS_PORT}
UseUUID = {get('database', 'UseUUID', 'true')}
DbCharset = {get('database', 'DbCharset', 'utf8mb4')}

[global]
RcsIP = 127.0.0.1
RcsPort = {common.RCS_PORT}
RcsToken = {get('global', 'RcsToken', '')}
RollerPort = {common.ROLLER_PORT}
TcsPort = {common.DEVICE_SIM_PORT}
BufferPort = {common.DEVICE_SIM_PORT}
LifterPort = {common.DEVICE_SIM_PORT}
MiddlewareSystemPort = {common.POD2_PORT}
BountyBaseCount = {get('global', 'BountyBaseCount', '100')}
PriorityOne = {get('global', 'PriorityOne', '1')}
PriorityTwo = {get('global', 'PriorityTwo', '2')}
PriorityThree = {get('global', 'PriorityThree', '3')}
PriorityBase = {get('global', 'PriorityBase', '1')}

[config]
Load = {get('config', 'Load', '2')}
UnLoad = {get('config', 'UnLoad', '1')}
NgUnLoad = {get('config', 'NgUnLoad', '3')}
LeftInput = {get('config', 'LeftInput', '1')}
RightInput = {get('config', 'RightInput', '2')}
"""
    config_dir = common.WORK_DIR / "config"
    config_dir.mkdir(parents=True, exist_ok=True)
    (config_dir / "config.ini").write_text(text, encoding="utf-8")
    (common.WORK_DIR / "log" / "logfile").mkdir(parents=True, exist_ok=True)


def prepare(
    build: bool = True,
    agv_count: int = 1,
    device_mode: str = "minimal",
    *,
    restart_redis: bool = True,
) -> None:
    _active_profiles(agv_count)
    if device_mode not in ("minimal", "all"):
        raise ValueError(f"device_mode must be 'minimal' or 'all', got {device_mode!r}")
    common.ensure_runtime_dirs()
    common.write_apifox_db_config(common.RUNTIME_DIR / "database-connections.json")
    stop_services(include_redis=restart_redis)
    common.clone_test_db()
    common.migrate_test_db()
    common.mysql_apply_file(BASELINE_SQL)
    if agv_count > 1:
        profiles = _active_profiles(agv_count)
        _apply_generated_sql("baseline_profiles.sql", _profiles_baseline_sql(profiles[1:]))
    if device_mode == "all":
        _apply_generated_sql("baseline_all_devices.sql", _all_devices_baseline_sql())
    common.ensure_test_redis()
    common.flush_test_redis()
    if build:
        build_pod2()
    stage_rollers(agv_count)
    write_test_config()


# --------------------------------------------------------------------------- service lifecycle
def start_services(
    agv_count: int = 1,
    device_mode: str = "minimal",
    *,
    device_callback_delay: float = 0.35,
    duplicate_callback_after_finish_delay: float = 0.0,
) -> None:
    common.ensure_runtime_dirs()
    profiles = _active_profiles(agv_count)
    if device_mode not in ("minimal", "all"):
        raise ValueError(f"device_mode must be 'minimal' or 'all', got {device_mode!r}")
    if _read_pids():
        stop_services(include_redis=True)
    endpoints = [
        ("127.0.0.1", common.POD2_PORT),
        ("127.0.0.1", common.RCS_PORT),
        ("127.0.0.1", common.CONTROL_PORT),
        ("127.0.0.1", common.DEVICE_SIM_PORT),
        ("127.0.0.1", common.ROLLER_PORT),
    ]
    for profile in profiles:
        endpoints.append(("127.0.0.1", profile["plc_port"]))
        endpoints.append((profile["host"], common.ROLLER_PORT))
    device_hosts = []
    if device_mode == "all":
        device_hosts = [common.buffer_host(bid) for bid in common.ALL_BUFFER_IDS]
        device_hosts += [common.lifter_host(lid) for lid in common.ALL_LIFTER_IDS]
        endpoints.extend((host, common.DEVICE_SIM_PORT) for host in device_hosts)
    busy = _ports_busy(endpoints)
    if busy:
        raise RuntimeError(f"test ports already in use: {busy}")

    common.ensure_test_redis()
    services = {}

    sim = _spawn(
        "sim",
        [sys.executable, str(HARNESS_DIR / "sim_daemon.py"),
         "--agv-count", str(agv_count), "--device-mode", device_mode,
         "--device-callback-delay", str(device_callback_delay),
         "--duplicate-callback-after-finish-delay", str(duplicate_callback_after_finish_delay)],
        common.PROJECT_ROOT,
    )
    services["sim"] = {"pid": sim.pid}
    try:
        common.wait_port("127.0.0.1", common.CONTROL_PORT, timeout=30, description="control server")
        for profile in profiles:
            common.wait_port("127.0.0.1", profile["plc_port"], timeout=30,
                             description=f"virtual PLC {profile['roller_id']}")
        if device_mode == "all":
            for host in device_hosts:
                common.wait_port(host, common.DEVICE_SIM_PORT, timeout=30,
                                 description=f"device simulator {host}")
        else:
            common.wait_port("127.0.0.1", common.DEVICE_SIM_PORT, timeout=30,
                             description="device simulator")
        common.wait_port("127.0.0.1", common.RCS_PORT, timeout=30, description="RCS simulator")

        pod2 = _spawn("pod2", [str(POD2_BINARY)], common.WORK_DIR)
        services["pod2"] = {"pid": pod2.pid}
        common.wait_port("127.0.0.1", common.POD2_PORT, timeout=20, description="pod2 backend")

        for index, profile in enumerate(profiles):
            stage_dir = _roller_stage_dir(index, profile)
            if not (stage_dir / "config" / "rollerConfig.json").exists():
                raise RuntimeError(f"roller_pi stage not prepared: {stage_dir}")
            name = f"roller_{profile['roller_id']}"
            roller = _spawn(
                name,
                [sys.executable, str(HARNESS_DIR / "roller_launcher.py"),
                 "--dir", str(stage_dir), "--port", str(common.ROLLER_PORT),
                 "--host", profile["host"]],
                stage_dir,
            )
            services[name] = {
                "pid": roller.pid,
                "roller_id": profile["roller_id"],
                "host": profile["host"],
            }
        for profile in profiles:
            common.wait_port(profile["host"], common.ROLLER_PORT, timeout=25,
                             description=f"roller_pi {profile['roller_id']}")

        deadline = time.time() + (90 if agv_count > 4 else 45)
        last = ""
        roller_ids = ", ".join(f"'{profile['roller_id']}'" for profile in profiles)
        worker_ids = ", ".join(f"'{profile['worker_id']}'" for profile in profiles)
        expected = str(len(profiles))
        while time.time() < deadline:
            try:
                roller_ok = common.mysql_scalar(
                    "SELECT COUNT(*) FROM roller "
                    f"WHERE roller_id IN ({roller_ids}) AND mid_ware_net_status=1 "
                    "AND plc_net_status=1 AND usable_status=1 AND enable_status=1"
                )
                worker_ok = common.mysql_scalar(
                    f"SELECT COUNT(*) FROM worker WHERE worker_id IN ({worker_ids}) AND status='Waiting'"
                )
                parts = [f"rollers={roller_ok}/{expected}", f"workers={worker_ok}/{expected}"]
                ready = roller_ok == expected and worker_ok == expected
                if device_mode == "all":
                    buffer_ids = ", ".join(f"'{bid}'" for bid in common.ALL_BUFFER_IDS)
                    lifter_ids = ", ".join(f"'{lid}'" for lid in common.ALL_LIFTER_IDS)
                    buffer_ok = common.mysql_scalar(
                        "SELECT COUNT(*) FROM buffer "
                        f"WHERE buffer_id IN ({buffer_ids}) AND mid_ware_net_status=1 "
                        "AND plc_net_status=1 AND usable_status=1 AND enable_status=1"
                    )
                    lifter_ok = common.mysql_scalar(
                        "SELECT COUNT(*) FROM lifter "
                        f"WHERE lifter_id IN ({lifter_ids}) AND mid_ware_net_status=1 "
                        "AND plc_net_status=1 AND usable_status=1 AND enable_status=1"
                    )
                    parts.extend([
                        f"buffers={buffer_ok}/{len(common.ALL_BUFFER_IDS)}",
                        f"lifters={lifter_ok}/{len(common.ALL_LIFTER_IDS)}",
                    ])
                    ready = (
                        ready
                        and buffer_ok == str(len(common.ALL_BUFFER_IDS))
                        and lifter_ok == str(len(common.ALL_LIFTER_IDS))
                    )
                last = ", ".join(parts)
                if ready:
                    break
            except Exception as exc:  # noqa: BLE001
                last = str(exc)
            time.sleep(1.0)
        else:
            raise TimeoutError(f"devices did not become online/waiting: {last}")
        _write_pids(services, agv_count, device_mode)
        print("services started:", ", ".join(f"{k}={v['pid']}" for k, v in services.items()))
    except Exception:
        for service in services.values():
            pid = service.get("pid")
            if pid and _pid_alive(int(pid)):
                _kill_tree(int(pid))
        try:
            common.PIDS_FILE.unlink()
        except OSError:
            pass
        for name in services:
            tail = _tail(common.LOGS_DIR / f"{name}.log", 60)
            if tail:
                print(f"----- {name}.log -----\n{tail}", file=sys.stderr)
        raise


def status() -> None:
    payload = _read_pids()
    services = payload.get("services", {})
    agv_count = int(payload.get("agv_count", 1))
    if not services:
        print("no service pid file")
    for name, service in services.items():
        pid = service.get("pid")
        print(f"{name}: pid={pid} alive={_pid_alive(int(pid)) if pid else False}")
    endpoints = [
        ("pod2", "127.0.0.1", common.POD2_PORT),
        ("control", "127.0.0.1", common.CONTROL_PORT),
        ("rcs", "127.0.0.1", common.RCS_PORT),
        ("device_sim", "127.0.0.1", common.DEVICE_SIM_PORT),
        ("redis", "127.0.0.1", common.TEST_REDIS_PORT),
    ]
    for profile in _active_profiles(agv_count):
        endpoints.append((f"roller_{profile['roller_id']}", profile["host"], common.ROLLER_PORT))
        endpoints.append((f"plc_{profile['roller_id']}", "127.0.0.1", profile["plc_port"]))
    for label, host, port in endpoints:
        try:
            with socket.create_connection((host, port), timeout=0.3):
                open_ = True
        except OSError:
            open_ = False
        print(f"{label}: {host}:{port} open={open_}")


# --------------------------------------------------------------------------- apifox run
def _parse_report(report_dir: Path) -> dict:
    files = sorted(report_dir.glob("*.json"), key=lambda p: p.stat().st_mtime)
    if not files:
        return {"ok": False, "error": "no JSON report generated"}
    data = json.loads(files[-1].read_text(encoding="utf-8-sig"))
    result = data.get("result", {})
    steps = result.get("stats", {}).get("steps", {})
    failures = result.get("failures", [])
    return {
        "ok": int(steps.get("failed", 1)) == 0 and not failures,
        "steps": steps,
        "failures": failures,
        "report": str(files[-1]),
    }


def run_apifox_suite(scenario_id: int, *, keep: bool = False) -> int:
    ids = common.load_apifox_ids()
    environment_id = ids.get("environmentId", common.APIFOX_ENV)
    db_conf = common.write_apifox_db_config(common.RUNTIME_DIR / "database-connections.json")
    cli = common.find_apifox_cli()
    stamp = datetime.now().strftime("%Y%m%d-%H%M%S")
    out_dir = common.REPORTS_DIR / stamp
    out_dir.mkdir(parents=True, exist_ok=True)
    cmd = [
        cli, "run",
        "--project", str(common.APIFOX_PROJECT),
        "--branch", common.APIFOX_BRANCH,
        "-t", str(scenario_id),
        "-e", str(environment_id),
        "-r", "cli,json",
        "--out-dir", str(out_dir),
        "--database-connection", str(db_conf),
        "--timeout-request", "60000",
    ]
    proc = subprocess.run(cmd, capture_output=True, timeout=600, **NO_WINDOW)
    output = proc.stdout.decode("utf-8", errors="replace")
    (out_dir / "apifox-cli.log").write_text(output, encoding="utf-8")
    print(output)
    summary = _parse_report(out_dir)
    print(f"report: {summary.get('report', out_dir)}")
    if summary.get("ok"):
        print(f"RESULT: PASS {summary.get('steps')}")
        return 0
    print(f"RESULT: FAIL {summary.get('steps')} {summary.get('error', '')}")
    for failure in summary.get("failures", [])[:10]:
        err = failure.get("error", failure)
        print("  -", json.dumps(err, ensure_ascii=False)[:1000])
    return 1


def cmd_prepare(args) -> int:
    prepare(build=not args.no_build, agv_count=args.agv_count, device_mode=args.device_mode)
    print("prepare complete")
    return 0


def cmd_start(args) -> int:
    common.ensure_runtime_dirs()
    profiles = _active_profiles(args.agv_count)
    missing = [
        profile["roller_id"]
        for index, profile in enumerate(profiles)
        if not (_roller_stage_dir(index, profile) / "config" / "rollerConfig.json").exists()
    ]
    if not POD2_BINARY.exists() or missing:
        print("runtime not prepared yet; running prepare first")
        prepare(build=True, agv_count=args.agv_count, device_mode=args.device_mode)
    start_services(
        args.agv_count,
        args.device_mode,
        device_callback_delay=args.device_callback_delay,
        duplicate_callback_after_finish_delay=args.duplicate_callback_after_finish_delay,
    )
    return 0


def cmd_run(args) -> int:
    ids = common.load_apifox_ids()
    scenarios = ids.get("scenarios", {})
    entry = None
    scenario_id = args.scenario
    if scenario_id:
        for item in scenarios.values():
            if int(item.get("id", 0)) == int(scenario_id):
                entry = item
                break
    else:
        scenario_key = args.scenario_key
        if scenario_key is None:
            scenario_key = "business_main"
        if scenario_key in scenarios:
            entry = scenarios[scenario_key]
            scenario_id = int(entry["id"])
        elif args.scenario_key is not None:
            print(f"scenario key not found in ids.json: {scenario_key}", file=sys.stderr)
            return 2
        else:
            scenario_id = ids.get("scenarioId")
    if not scenario_id:
        print("scenarioId not found in regression/apifox/ids.json; run the Apifox sync script first", file=sys.stderr)
        return 2
    agv_count = args.agv_count
    if agv_count is None:
        agv_count = int(entry.get("agvCount", 1)) if entry else 1
    device_mode = args.device_mode
    if device_mode is None:
        device_mode = entry.get("deviceMode", "minimal") if entry else "minimal"
    device_callback_delay = args.device_callback_delay
    if device_callback_delay is None:
        device_callback_delay = float(entry.get("deviceCallbackDelay", 0.35)) if entry else 0.35
    duplicate_callback_after_finish_delay = args.duplicate_callback_after_finish_delay
    if duplicate_callback_after_finish_delay is None:
        duplicate_callback_after_finish_delay = (
            float(entry.get("duplicateCallbackAfterFinishDelay", 0.0)) if entry else 0.0
        )
    print(
        f"scenario={scenario_id} name={entry.get('name') if entry else 'legacy'} "
        f"agv_count={agv_count} device_mode={device_mode}"
    )
    common.ensure_runtime_dirs()
    manage_redis = not getattr(args, "reuse_redis", False)
    stop_services(include_redis=manage_redis)
    try:
        prepare(
            build=not args.no_build,
            agv_count=agv_count,
            device_mode=device_mode,
            restart_redis=manage_redis,
        )
        start_services(
            agv_count,
            device_mode,
            device_callback_delay=device_callback_delay,
            duplicate_callback_after_finish_delay=duplicate_callback_after_finish_delay,
        )
        _apply_scenario_locks(entry)
        return run_apifox_suite(int(scenario_id), keep=args.keep)
    finally:
        if not args.keep:
            stop_services(include_redis=manage_redis)


def main(argv=None) -> int:
    parser = argparse.ArgumentParser(description="pod2 business regression harness")
    sub = parser.add_subparsers(dest="command", required=True)

    p_prepare = sub.add_parser("prepare", help="build pod2 and reset the isolated DB")
    p_prepare.add_argument("--no-build", action="store_true")
    p_prepare.add_argument("--agv-count", type=int, default=1,
                           choices=range(1, len(common.AGV_PROFILES) + 1))
    p_prepare.add_argument("--device-mode", choices=("minimal", "all"), default="minimal")
    p_prepare.set_defaults(func=cmd_prepare)

    p_start = sub.add_parser("start", help="start simulator, pod2 and roller_pi")
    p_start.add_argument("--agv-count", type=int, default=1,
                         choices=range(1, len(common.AGV_PROFILES) + 1))
    p_start.add_argument("--device-mode", choices=("minimal", "all"), default="minimal")
    p_start.add_argument("--device-callback-delay", type=float, default=0.35)
    p_start.add_argument("--duplicate-callback-after-finish-delay", type=float, default=0.0)
    p_start.set_defaults(func=cmd_start)

    p_stop = sub.add_parser("stop", help="stop test processes and the test Redis container")
    p_stop.set_defaults(func=lambda args: (stop_services(include_redis=True), print("stopped"), 0)[-1])

    p_status = sub.add_parser("status", help="show process/port status")
    p_status.set_defaults(func=lambda args: (status(), 0)[-1])

    p_run = sub.add_parser("run", help="prepare + start + run Apifox scenario + stop")
    p_run.add_argument("--scenario", type=int, help="Apifox scenario id (defaults to ids.json)")
    p_run.add_argument("--scenario-key", help="scenario key in ids.json (e.g. business_main, multi_agv)")
    p_run.add_argument("--keep", action="store_true", help="leave services running after the run")
    p_run.add_argument("--no-build", action="store_true", help="skip go build; reuse runtime/pod2.exe")
    p_run.add_argument("--reuse-redis", action="store_true",
                       help="reuse the running test Redis container instead of removing/recreating it")
    p_run.add_argument("--agv-count", type=int, default=None,
                       choices=range(1, len(common.AGV_PROFILES) + 1))
    p_run.add_argument("--device-mode", choices=("minimal", "all"), default=None,
                       help="simulator device profile (defaults to the scenario metadata)")
    p_run.add_argument("--device-callback-delay", type=float, default=None,
                       help="delay before the simulated device sends its completion callback")
    p_run.add_argument("--duplicate-callback-after-finish-delay", type=float, default=None,
                       help="re-send a completed device callback this many seconds after main task Finished")
    p_run.set_defaults(func=cmd_run)

    args = parser.parse_args(argv)
    return args.func(args)


if __name__ == "__main__":
    raise SystemExit(main())
