from __future__ import annotations

import json
import os
import re
import shutil
import socket
import subprocess
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

REGRESSION_DIR = Path(__file__).resolve().parent.parent
PROJECT_ROOT = REGRESSION_DIR.parent
RUNTIME_DIR = REGRESSION_DIR / "runtime"
LOGS_DIR = RUNTIME_DIR / "logs"
REPORTS_DIR = REGRESSION_DIR / "reports"
WORK_DIR = RUNTIME_DIR / "pod2_workdir"
ROLLER_STAGE_DIR = RUNTIME_DIR / "roller_pi"
PIDS_FILE = RUNTIME_DIR / "pids.json"
IDS_FILE = REGRESSION_DIR / "apifox" / "ids.json"
PROJECT_CONFIG = PROJECT_ROOT / "config" / "config.yaml"

POD2_PORT = 18000
POD2_BASE = f"http://127.0.0.1:{POD2_PORT}"
RCS_PORT = 18080
RCS_BASE = f"http://127.0.0.1:{RCS_PORT}"
CONTROL_PORT = 18081
CONTROL_BASE = f"http://127.0.0.1:{CONTROL_PORT}"
DEVICE_SIM_PORT = 18082
ROLLER_PORT = 18090
PLC_PORT = 15020
AGV_PROFILES = (
    {
        "roller_id": "01",
        "agv_id": "2194",
        "worker_id": "2194",
        "host": "127.0.0.1",
        "plc_port": PLC_PORT,
    },
    {
        "roller_id": "02",
        "agv_id": "2195",
        "worker_id": "2195",
        "host": "127.0.0.2",
        "plc_port": PLC_PORT + 1,
    },
    {
        "roller_id": "03",
        "agv_id": "2196",
        "worker_id": "2196",
        "host": "127.0.0.3",
        "plc_port": PLC_PORT + 2,
    },
    {
        "roller_id": "04",
        "agv_id": "2197",
        "worker_id": "2197",
        "host": "127.0.0.4",
        "plc_port": PLC_PORT + 3,
    },
    {
        "roller_id": "05",
        "agv_id": "2198",
        "worker_id": "2198",
        "host": "127.0.0.5",
        "plc_port": PLC_PORT + 4,
    },
    {
        "roller_id": "06",
        "agv_id": "2199",
        "worker_id": "2199",
        "host": "127.0.0.6",
        "plc_port": PLC_PORT + 5,
    },
    {
        "roller_id": "07",
        "agv_id": "2203",
        "worker_id": "2203",
        "host": "127.0.0.7",
        "plc_port": PLC_PORT + 6,
    },
    {
        "roller_id": "08",
        "agv_id": "2204",
        "worker_id": "2204",
        "host": "127.0.0.8",
        "plc_port": PLC_PORT + 7,
    },
    {
        "roller_id": "09",
        "agv_id": "2205",
        "worker_id": "2205",
        "host": "127.0.0.9",
        "plc_port": PLC_PORT + 8,
    },
    {
        "roller_id": "10",
        "agv_id": "2206",
        "worker_id": "2206",
        "host": "127.0.0.10",
        "plc_port": PLC_PORT + 9,
    },
    {
        "roller_id": "11",
        "agv_id": "2207",
        "worker_id": "2207",
        "host": "127.0.0.11",
        "plc_port": PLC_PORT + 10,
    },
    {
        "roller_id": "12",
        "agv_id": "2208",
        "worker_id": "2208",
        "host": "127.0.0.12",
        "plc_port": PLC_PORT + 11,
    },
)
ALL_BUFFER_IDS = tuple(f"{index:02d}" for index in range(1, 9))
ALL_LIFTER_IDS = ("01", "03", "04")
_LIFTER_HOSTS = {lifter_id: f"127.0.0.{31 + index}" for index, lifter_id in enumerate(ALL_LIFTER_IDS)}


def buffer_host(buffer_id: str) -> str:
    return f"127.0.0.{20 + int(buffer_id)}"


def lifter_host(lifter_id: str) -> str:
    return _LIFTER_HOSTS[str(lifter_id)]


TEST_REDIS_PORT = 16379
TEST_REDIS_CONTAINER = "pod2-regression-redis"
TEST_REDIS_IMAGE = "redis:6.2.7"
MYSQL_CONTAINER = "mysql"
SOURCE_DB = "pod2"
TEST_DB = "pod2_regression"
ROLLER_SOURCE = Path(r"C:\MyFile\Project\GoProject\roller_pi")

APIFOX_PROJECT = 9150080
APIFOX_BRANCH = "ai/20261217-from-main-pod2-regression"
APIFOX_ENV = 51105550
APIFOX_DB_CONNECTION = 154028

TEST_ADMIN_USERNAME = "admin"
TEST_ADMIN_INITIAL_PASSWORD = "admin123"
TEST_ADMIN_PASSWORD = "Pod2Regression123"
TEST_JWT_SECRET = "pod2-regression-jwt-secret-for-tests"

NUMERIC_CONFIG_KEYS = {
    "bountyBaseCount",
    "priorityOne",
    "priorityTwo",
    "priorityThree",
    "priorityBase",
    "load",
    "unLoad",
    "ngUnLoad",
    "leftInput",
    "rightInput",
}

_AUTH_TOKEN: str | None = None


def ensure_runtime_dirs() -> None:
    for path in (RUNTIME_DIR, LOGS_DIR, WORK_DIR, REPORTS_DIR):
        path.mkdir(parents=True, exist_ok=True)


def _parse_config_value(raw: str) -> str:
    value = raw.strip()
    if not value:
        return ""
    if value.startswith('"'):
        try:
            return json.loads(value)
        except json.JSONDecodeError as exc:
            raise ValueError(f"invalid double-quoted config value: {raw!r}") from exc
    if value.startswith("'") and value.endswith("'"):
        return value[1:-1].replace("''", "'")
    return value


def load_project_config() -> dict[str, dict[str, str]]:
    if not PROJECT_CONFIG.exists():
        raise FileNotFoundError(f"project config not found: {PROJECT_CONFIG}")

    sections: dict[str, dict[str, str]] = {}
    current: str | None = None
    for line_number, raw in enumerate(
        PROJECT_CONFIG.read_text(encoding="utf-8-sig").splitlines(), start=1
    ):
        stripped = raw.strip()
        if not stripped or stripped.startswith("#"):
            continue
        if not raw[:1].isspace():
            if not stripped.endswith(":"):
                raise ValueError(f"unsupported top-level YAML at line {line_number}: {raw!r}")
            current = stripped[:-1].strip()
            sections.setdefault(current, {})
            continue
        if current is None or ":" not in stripped:
            raise ValueError(f"unsupported YAML line at line {line_number}: {raw!r}")
        key, value = stripped.split(":", 1)
        sections[current][key.strip()] = _parse_config_value(value)
    return sections


def dump_project_config(config: dict[str, dict[str, str]]) -> str:
    lines = []
    for section, items in config.items():
        lines.append(f"{section}:")
        for key, value in items.items():
            text = str(value)
            if key in NUMERIC_CONFIG_KEYS and re.fullmatch(r"-?\d+(?:\.\d+)?", text):
                rendered = text
            else:
                rendered = json.dumps(text, ensure_ascii=False)
            lines.append(f"  {key}: {rendered}")
        lines.append("")
    return "\n".join(lines).rstrip() + "\n"


def db_settings() -> dict:
    db = load_project_config()["database"]
    return {
        "host": db["dbHost"],
        "port": db["dbPort"],
        "user": db["dbUser"],
        "password": db["dbPassword"],
        "name": db["dbName"],
    }


def _mysql_env() -> dict:
    env = os.environ.copy()
    env["MYSQL_PWD"] = db_settings()["password"]
    return env


def _run(cmd, *, input_bytes=None, cwd=None, timeout=None, check=True):
    kwargs = {}
    if os.name == "nt":
        kwargs["creationflags"] = 0x08000000  # CREATE_NO_WINDOW
    proc = subprocess.run(
        cmd,
        input=input_bytes,
        cwd=str(cwd) if cwd else None,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        timeout=timeout,
        env=_mysql_env() if cmd and cmd[0] == "docker" else None,
        **kwargs,
    )
    stdout = proc.stdout.decode("utf-8", errors="replace") if isinstance(proc.stdout, bytes) else proc.stdout
    stderr = proc.stderr.decode("utf-8", errors="replace") if isinstance(proc.stderr, bytes) else proc.stderr
    if check and proc.returncode != 0:
        raise RuntimeError(f"command failed ({proc.returncode}): {' '.join(map(str, cmd))}\n{stderr}\n{stdout}")
    return proc.returncode, stdout, stderr


def docker_ok() -> bool:
    code, _, _ = _run(["docker", "ps", "--format", "{{.Names}}"], check=False)
    return code == 0


def mysql_query(sql: str, db: str = TEST_DB) -> str:
    cmd = [
        "docker", "exec", "-e", "MYSQL_PWD", MYSQL_CONTAINER,
        "mysql", "-uroot", "-N", "-B", "--default-character-set=utf8mb4",
        "-e", sql, db,
    ]
    _, out, _ = _run(cmd)
    return out.strip()


def mysql_scalar(sql: str, db: str = TEST_DB) -> str:
    out = mysql_query(sql, db)
    if not out:
        return ""
    return out.splitlines()[0].split("\t")[0]


def mysql_exec(sql: str, db: str = TEST_DB) -> str:
    cmd = [
        "docker", "exec", "-e", "MYSQL_PWD", MYSQL_CONTAINER,
        "mysql", "-uroot", "-N", "-B", "--default-character-set=utf8mb4",
        "-e", sql, db,
    ]
    _, out, _ = _run(cmd)
    return out


def mysql_apply_file(path: Path, db: str = TEST_DB) -> None:
    cmd = [
        "docker", "exec", "-i", "-e", "MYSQL_PWD", MYSQL_CONTAINER,
        "mysql", "-uroot", "--default-character-set=utf8mb4", db,
    ]
    _run(cmd, input_bytes=Path(path).read_bytes())


def clone_test_db() -> None:
    dbs = mysql_scalar(
        "SELECT SCHEMA_NAME FROM INFORMATION_SCHEMA.SCHEMATA WHERE SCHEMA_NAME='pod2'",
        db="mysql",
    )
    if not dbs:
        raise RuntimeError("source database pod2 not found")
    shell = (
        f"mysql -uroot --default-character-set=utf8mb4 -e "
        f"\"DROP DATABASE IF EXISTS {TEST_DB}; "
        f"CREATE DATABASE {TEST_DB} CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;\" && "
        f"mysqldump -uroot --default-character-set=utf8mb4 --single-transaction --routines --triggers --skip-comments {SOURCE_DB} | "
        f"mysql -uroot --default-character-set=utf8mb4 {TEST_DB}"
    )
    _run(
        ["docker", "exec", "-e", "MYSQL_PWD", MYSQL_CONTAINER, "sh", "-c", shell],
        timeout=180,
    )


def test_db_dsn() -> str:
    settings = db_settings()
    return (
        f"{settings['user']}:{settings['password']}@tcp({settings['host']}:{settings['port']})/"
        f"{TEST_DB}?charset=utf8mb4&parseTime=true&loc=Local&writeTimeout=60s&readTimeout=60s"
    )


def migrate_test_db() -> None:
    """Run pod2's own GORM AutoMigrate against the cloned test database."""
    env = os.environ.copy()
    env["POD2_TEST_DSN"] = test_db_dsn()
    kwargs = {}
    if os.name == "nt":
        kwargs["creationflags"] = 0x08000000  # CREATE_NO_WINDOW
    proc = subprocess.run(
        ["go", "run", "./regression/harness/migrate"],
        cwd=str(PROJECT_ROOT),
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        env=env,
        timeout=300,
        **kwargs,
    )
    out = proc.stdout.decode("utf-8", errors="replace")
    if proc.returncode != 0:
        raise RuntimeError(f"test database migration failed ({proc.returncode}):\n{out}")


def _test_redis_ready() -> bool:
    try:
        code, out, _ = _run(["docker", "ps", "--format", "{{.Names}}"], check=False, timeout=20)
    except subprocess.TimeoutExpired:
        return False
    if code != 0 or TEST_REDIS_CONTAINER not in out.splitlines():
        return False
    try:
        code, out, _ = _run(
            ["docker", "exec", TEST_REDIS_CONTAINER, "redis-cli", "ping"],
            check=False, timeout=10,
        )
    except subprocess.TimeoutExpired:
        return False
    return code == 0 and "PONG" in out


def ensure_test_redis() -> None:
    if _test_redis_ready():
        return
    try:
        _run(["docker", "rm", "-f", TEST_REDIS_CONTAINER], check=False, timeout=30)
    except subprocess.TimeoutExpired:
        pass
    _run(
        [
            "docker", "run", "-d", "--rm", "--name", TEST_REDIS_CONTAINER,
            "-p", f"127.0.0.1:{TEST_REDIS_PORT}:6379", TEST_REDIS_IMAGE,
        ],
        timeout=120,
    )
    deadline = time.time() + 15
    while time.time() < deadline:
        try:
            code, out, _ = _run(
                ["docker", "exec", TEST_REDIS_CONTAINER, "redis-cli", "ping"],
                check=False, timeout=10,
            )
            if code == 0 and "PONG" in out:
                return
        except subprocess.TimeoutExpired:
            pass
        time.sleep(0.2)
    raise RuntimeError("test redis container did not become ready")


def stop_test_redis() -> None:
    try:
        _run(["docker", "rm", "-f", TEST_REDIS_CONTAINER], check=False, timeout=30)
    except subprocess.TimeoutExpired:
        pass


def flush_test_redis() -> None:
    _run(["docker", "exec", TEST_REDIS_CONTAINER, "redis-cli", "FLUSHALL"], check=False)


def http_request_json(url: str, payload=None, method: str | None = None, timeout: float = 10.0, headers: dict | None = None):
    data = None
    hdrs = {"Accept": "application/json"}
    if payload is not None:
        if isinstance(payload, (dict, list)):
            data = json.dumps(payload, ensure_ascii=False).encode("utf-8")
            hdrs["Content-Type"] = "application/json"
        elif isinstance(payload, bytes):
            data = payload
        else:
            data = str(payload).encode("utf-8")
    if headers:
        hdrs.update(headers)
    req = urllib.request.Request(url, data=data, headers=hdrs, method=method or ("POST" if data is not None else "GET"))
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            raw = resp.read()
            text = raw.decode("utf-8", errors="replace")
            try:
                return resp.status, json.loads(text) if text else {}
            except json.JSONDecodeError:
                return resp.status, text
    except urllib.error.HTTPError as exc:
        raw = exc.read()
        text = raw.decode("utf-8", errors="replace")
        try:
            body = json.loads(text) if text else {}
        except json.JSONDecodeError:
            body = text
        return exc.code, body


def _login_result_ok(status: int, body) -> bool:
    return status == 200 and isinstance(body, dict) and str(body.get("code")) == "0"


def _login_admin(password: str):
    return http_request_json(
        POD2_BASE + "/api/v1/webUI/auth/login",
        {"username": TEST_ADMIN_USERNAME, "password": password},
    )


def authenticate_test_admin() -> str:
    global _AUTH_TOKEN
    _AUTH_TOKEN = None
    last = None
    for password in (TEST_ADMIN_INITIAL_PASSWORD, TEST_ADMIN_PASSWORD):
        status, body = _login_admin(password)
        last = (status, body)
        if not _login_result_ok(status, body):
            continue
        data = body.get("data") or {}
        token = str(data.get("token") or "")
        if not token:
            raise RuntimeError("test admin login response did not include a token")
        if data.get("mustChangePassword"):
            if password == TEST_ADMIN_PASSWORD:
                raise RuntimeError("test admin still requires a password change")
            status, change_body = http_request_json(
                POD2_BASE + "/api/v1/webUI/auth/changePassword",
                {"oldPassword": password, "newPassword": TEST_ADMIN_PASSWORD},
                headers={"Authorization": f"Bearer {token}"},
            )
            if not _login_result_ok(status, change_body):
                raise RuntimeError(
                    f"test admin password change failed: HTTP {status}, body={change_body!r}"
                )
            status, body = _login_admin(TEST_ADMIN_PASSWORD)
            if not _login_result_ok(status, body):
                raise RuntimeError(f"test admin relogin failed: HTTP {status}, body={body!r}")
            data = body.get("data") or {}
            if data.get("mustChangePassword"):
                raise RuntimeError("test admin still requires a password change after changing it")
            token = str(data.get("token") or "")
            if not token:
                raise RuntimeError("test admin relogin response did not include a token")
        _AUTH_TOKEN = token
        return token
    if last is None:
        raise RuntimeError("test admin authentication was not attempted")
    status, body = last
    raise RuntimeError(f"test admin login failed: HTTP {status}, body={body!r}")


def auth_token() -> str:
    if not _AUTH_TOKEN:
        raise RuntimeError("test admin is not authenticated")
    return _AUTH_TOKEN


def auth_headers() -> dict[str, str]:
    return {"Authorization": f"Bearer {auth_token()}"}


def wait_until(predicate, *, timeout: float = 30.0, interval: float = 0.25, description: str = "condition"):
    deadline = time.time() + timeout
    last = None
    while time.time() < deadline:
        try:
            last = predicate()
            if last:
                return last
        except Exception as exc:  # noqa: BLE001
            last = exc
        time.sleep(interval)
    raise TimeoutError(f"timed out waiting for {description}; last={last!r}")


def port_open(host: str, port: int, timeout: float = 0.5) -> bool:
    try:
        with socket.create_connection((host, port), timeout=timeout):
            return True
    except OSError:
        return False


def wait_port(host: str, port: int, timeout: float = 20.0, description: str | None = None) -> None:
    wait_until(
        lambda: port_open(host, port),
        timeout=timeout,
        interval=0.2,
        description=description or f"{host}:{port}",
    )


def find_apifox_cli() -> str:
    candidates = []
    if os.environ.get("APIFOX_CLI"):
        candidates.append(os.environ["APIFOX_CLI"])
    for name in ("apifox.cmd", "apifox"):
        found = shutil.which(name)
        if found:
            candidates.append(found)
    appdata = os.environ.get("APPDATA")
    if appdata:
        candidates.append(str(Path(appdata) / "npm" / "apifox.cmd"))
    for item in candidates:
        if item and Path(item).exists():
            return item
    raise RuntimeError("Apifox CLI not found; install with: npm install -g apifox-cli")


def load_apifox_ids() -> dict:
    if IDS_FILE.exists():
        return json.loads(IDS_FILE.read_text(encoding="utf-8"))
    return {}


def write_apifox_db_config(path: Path) -> Path:
    settings = db_settings()
    conn_id = int(load_apifox_ids().get("dbConnectionId", APIFOX_DB_CONNECTION))
    payload = {
        str(conn_id): {
            "configs": {
                "default": {
                    "host": settings["host"],
                    "port": str(settings["port"]),
                    "username": settings["user"],
                    "password": settings["password"],
                    "database": TEST_DB,
                }
            },
            "id": conn_id,
            "name": "pod2_regression MySQL",
            "type": "mysql",
            "projectId": APIFOX_PROJECT,
            "description": "",
        }
    }
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(payload, ensure_ascii=False, indent=2), encoding="utf-8")
    return path


def run_apifox(args: list[str], *, timeout: float | None = None):
    cli = find_apifox_cli()
    kwargs = {}
    if os.name == "nt":
        kwargs["creationflags"] = 0x08000000  # CREATE_NO_WINDOW
    proc = subprocess.run(
        [cli] + args,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        timeout=timeout,
        **kwargs,
    )
    out = proc.stdout.decode("utf-8", errors="replace")
    return proc.returncode, out
