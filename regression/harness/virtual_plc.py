from __future__ import annotations

import logging
import socket
import socketserver
import struct
import threading
import time

from common import PLC_PORT

log = logging.getLogger("virtual_plc")

REGISTER_COUNT = 400

# Holding-register addresses used by roller_pi (const/const.py).
W_MIDWARE_VERSION = 60
W_ALIVE_COUNT = 61
W_WARNING_CODE1 = 62
W_ALARM_CODE1 = 64
W_MANUAL_OPERATION = 70
W_AUTO_ONLINE = 71

R_DEVICE_VERSION = 80
R_ALIVE_COUNT = 81
R_USABLE_STATUS = 82
R_WARNING_CODE1 = 84
R_WARNING_CODE2 = 85
R_ALARM_CODE1 = 86
R_ALARM_CODE2 = 87
R_DEVICE_RESET = 89
R_MANUAL_OPERATION = 90
R_AUTO_ONLINE = 91

W_UPPER_OPERATION_DIRECTION = 100
W_LOWER_OPERATION_DIRECTION = 150
W_UPPER_LOAD_TYPE = 101
W_LOWER_LOAD_TYPE = 151
W_UPPER_NEXT_STATION = 102
W_LOWER_NEXT_STATION = 152
W_UPPER_TASK_TRIGGER = 103
W_LOWER_TASK_TRIGGER = 153
W_UPPER_AGV_ARRIVED = 104
W_LOWER_AGV_ARRIVED = 154
W_UPPER_TASK_RESULT = 105
W_LOWER_TASK_RESULT = 155
W_UPPER_MCS_TASK_CANCEL = 107
W_LOWER_MCS_TASK_CANCEL = 157
W_UPPER_TASK_STATUS = 109
W_LOWER_TASK_STATUS = 159

W_UPPER_MATERIAL_TYPE = 110
W_LOWER_MATERIAL_TYPE = 160
W_UPPER_NEXT_STATION_TYPE = 111
W_LOWER_NEXT_STATION_TYPE = 161
W_UPPER_TASK_CODE_START = 140
W_LOWER_TASK_CODE_START = 190

R_UPPER_PRODUCT_STATUS = 200
R_LOWER_PRODUCT_STATUS = 250
R_UPPER_PRODUCT_STATUS_MANUAL_CONFIRM = 204
R_LOWER_PRODUCT_STATUS_MANUAL_CONFIRM = 254
R_UPPER_NEXT_STATION_MANUAL_CONFIRM = 205
R_LOWER_NEXT_STATION_MANUAL_CONFIRM = 255
R_UPPER_TASK_STATUS = 206
R_LOWER_TASK_STATUS = 256
R_UPPER_TASK_TRIGGER = 207
R_LOWER_TASK_TRIGGER = 257
R_UPPER_TASK_RESULT = 209
R_LOWER_TASK_RESULT = 259
R_UPPER_MCS_TASK_CANCEL = 211
R_LOWER_MCS_TASK_CANCEL = 261

FLOOR_ADDRS = {
    # floor 1 = lower, floor 2 = upper
    1: {
        "load_type": W_LOWER_LOAD_TYPE,
        "trigger": W_LOWER_TASK_TRIGGER,
        "agv_arrived": W_LOWER_AGV_ARRIVED,
        "mcs_cancel": W_LOWER_MCS_TASK_CANCEL,
        "material_type": W_LOWER_MATERIAL_TYPE,
        "next_station_type": W_LOWER_NEXT_STATION_TYPE,
        "product": R_LOWER_PRODUCT_STATUS,
        "product_confirm": R_LOWER_PRODUCT_STATUS_MANUAL_CONFIRM,
        "next_confirm": R_LOWER_NEXT_STATION_MANUAL_CONFIRM,
        "task_status": R_LOWER_TASK_STATUS,
        "task_result": R_LOWER_TASK_RESULT,
        "mcs_cancel_reply": R_LOWER_MCS_TASK_CANCEL,
    },
    2: {
        "load_type": W_UPPER_LOAD_TYPE,
        "trigger": W_UPPER_TASK_TRIGGER,
        "agv_arrived": W_UPPER_AGV_ARRIVED,
        "mcs_cancel": W_UPPER_MCS_TASK_CANCEL,
        "material_type": W_UPPER_MATERIAL_TYPE,
        "next_station_type": W_UPPER_NEXT_STATION_TYPE,
        "product": R_UPPER_PRODUCT_STATUS,
        "product_confirm": R_UPPER_PRODUCT_STATUS_MANUAL_CONFIRM,
        "next_confirm": R_UPPER_NEXT_STATION_MANUAL_CONFIRM,
        "task_status": R_UPPER_TASK_STATUS,
        "task_result": R_UPPER_TASK_RESULT,
        "mcs_cancel_reply": R_UPPER_MCS_TASK_CANCEL,
    },
}


class VirtualPLC:
    """Small Modbus/TCP PLC model focused on the registers roller_pi polls.

    The PLC logic is deliberately simple but keeps the two directions separate:
    roller_pi writes task parameters / trigger / AGV-arrived into write registers,
    and this PLC writes read-status registers to signal what the physical roller
    would report back.
    """

    def __init__(self, host: str = "127.0.0.1", port: int = PLC_PORT):
        self.host = host
        self.port = port
        self._lock = threading.RLock()
        self._regs = [0] * REGISTER_COUNT
        self._pending = {1: False, 2: False}
        self._completed = {1: False, 2: False}
        self._scheduled: dict[int, float] = {}
        self._manual_scheduled: list[tuple[float, int]] = []
        self._stop = threading.Event()
        self._tick_thread: threading.Thread | None = None
        self._server: _ModbusServer | None = None
        self._server_thread: threading.Thread | None = None
        self.auto_complete = True
        self.completion_delay = 0.5
        self._alive_tick = 0.0
        self.reset()

    # ------------------------------------------------------------------ lifecycle
    def start(self) -> None:
        if self._server is not None:
            return
        self._stop.clear()
        self._server = _ModbusServer((self.host, self.port), self)
        self._server_thread = threading.Thread(target=self._server.serve_forever, name="plc-modbus", daemon=True)
        self._server_thread.start()
        self._tick_thread = threading.Thread(target=self._tick_loop, name="plc-tick", daemon=True)
        self._tick_thread.start()
        log.info("virtual PLC listening on %s:%s", self.host, self.port)

    def stop(self) -> None:
        self._stop.set()
        if self._server is not None:
            self._server.shutdown()
            self._server.server_close()
            self._server = None
        if self._server_thread is not None:
            self._server_thread.join(timeout=2)
            self._server_thread = None
        if self._tick_thread is not None:
            self._tick_thread.join(timeout=2)
            self._tick_thread = None

    # ------------------------------------------------------------------ registers
    def reset(self) -> None:
        with self._lock:
            self._regs = [0] * REGISTER_COUNT
            self._pending = {1: False, 2: False}
            self._completed = {1: False, 2: False}
            self._scheduled.clear()
            self._manual_scheduled.clear()
            self._alive_tick = 0.0
            self._regs[R_DEVICE_VERSION] = 1
            self._regs[R_ALIVE_COUNT] = 1
            self._regs[R_USABLE_STATUS] = 1
            self._regs[R_UPPER_PRODUCT_STATUS] = 2
            self._regs[R_LOWER_PRODUCT_STATUS] = 2
            self._regs[R_UPPER_TASK_STATUS] = 0
            self._regs[R_LOWER_TASK_STATUS] = 0
            for addr in (R_WARNING_CODE1, R_WARNING_CODE2, R_ALARM_CODE1, R_ALARM_CODE2,
                         W_WARNING_CODE1, W_ALARM_CODE1):
                self._regs[addr] = 0

    def read_regs(self, start: int, quantity: int) -> list[int]:
        with self._lock:
            if start < 0 or quantity < 1 or start + quantity > REGISTER_COUNT:
                raise ValueError("register range out of bounds")
            return [self._regs[start + offset] & 0xFFFF for offset in range(quantity)]

    def read_reg(self, addr: int) -> int:
        with self._lock:
            return self._regs[addr] & 0xFFFF

    def write_reg_from_control(self, addr: int, value: int) -> None:
        with self._lock:
            self._regs[addr] = int(value) & 0xFFFF

    def _write_from_master(self, addr: int, value: int) -> None:
        with self._lock:
            self._regs[addr] = int(value) & 0xFFFF
            self._handle_master_write_locked(addr, value)

    def _handle_master_write_locked(self, addr: int, value: int) -> None:
        value = int(value) & 0xFFFF
        for floor, addrs in FLOOR_ADDRS.items():
            if addr == addrs["trigger"] and value:
                # A fresh trigger starts a new task. Repeated trigger writes while
                # the same task is pending must not restart it.
                if not self._pending[floor] and floor not in self._scheduled:
                    self._pending[floor] = True
                    self._completed[floor] = False
                    if self._regs[addrs["task_status"]] == 7:
                        # Make the next 1 -> 7 transition visible to roller_pi.
                        self._regs[addrs["task_status"]] = 1
                        self._regs[addrs["task_result"]] = 0
                    log.info("PLC floor %s task triggered (loadType=%s)", floor, self._regs[addrs["load_type"]])
                return
            if addr == addrs["agv_arrived"] and value:
                if self._pending[floor] and floor not in self._scheduled and not self._completed[floor]:
                    if self.auto_complete:
                        due = time.monotonic() + self.completion_delay
                        self._scheduled[floor] = due
                        log.info("PLC floor %s AGV arrived, completion due in %.2fs", floor, self.completion_delay)
                    else:
                        log.info("PLC floor %s AGV arrived (auto completion disabled)", floor)
                return
            if addr == addrs["mcs_cancel"] and value:
                self._regs[addrs["mcs_cancel_reply"]] = 1
                return

    # ------------------------------------------------------------------ control API helpers
    def set_product(self, floor: int, present: bool) -> None:
        floor = int(floor)
        with self._lock:
            self._regs[FLOOR_ADDRS[floor]["product"]] = 1 if present else 2

    def clear_products(self) -> None:
        """Simulate the operator removing all material from the roller."""
        with self._lock:
            self._regs[R_UPPER_PRODUCT_STATUS] = 2
            self._regs[R_LOWER_PRODUCT_STATUS] = 2

    def manual_next_station(self, floor: int, next_station_type: int, material_type: int) -> None:
        floor = int(floor)
        if floor not in FLOOR_ADDRS:
            raise ValueError("floor must be 1 or 2")
        with self._lock:
            addrs = FLOOR_ADDRS[floor]
            # An operator only chooses the next station for material present on a floor.
            self._regs[addrs["product"]] = 1
            self._regs[addrs["material_type"]] = int(material_type) & 0xFFFF
            self._regs[addrs["next_confirm"]] = int(next_station_type) & 0xFFFF
            if self._regs[addrs["product_confirm"]] == 1:
                # Force a 0 -> 1 edge so roller_pi sends taskNextStationChange again.
                self._regs[addrs["product_confirm"]] = 0
                self._manual_scheduled.append((time.monotonic() + 0.7, addrs["product_confirm"]))
            else:
                self._regs[addrs["product_confirm"]] = 1

    def set_alarm(self, kind: str, value: int) -> None:
        mapping = {
            "readWarningCode1": R_WARNING_CODE1,
            "readWarningCode2": R_WARNING_CODE2,
            "readAlarmCode1": R_ALARM_CODE1,
            "readAlarmCode2": R_ALARM_CODE2,
            "writeWarningCode1": W_WARNING_CODE1,
            "writeAlarmCode1": W_ALARM_CODE1,
        }
        if kind not in mapping:
            raise ValueError(f"unknown alarm register: {kind}")
        with self._lock:
            self._regs[mapping[kind]] = int(value) & 0xFFFF

    def set_auto_online(self, value: int) -> None:
        with self._lock:
            self._regs[R_AUTO_ONLINE] = int(value) & 0xFFFF

    def force_complete(self, floor: int) -> None:
        with self._lock:
            if self._pending[int(floor)]:
                self._scheduled.pop(int(floor), None)
                self._complete_floor_locked(int(floor))

    def snapshot(self) -> dict:
        with self._lock:
            return {
                "pending": dict(self._pending),
                "completed": dict(self._completed),
                "scheduled": dict(self._scheduled),
                "registers": {str(addr): self._regs[addr] for addr in sorted(set(
                    [W_UPPER_LOAD_TYPE, W_LOWER_LOAD_TYPE, W_UPPER_TASK_TRIGGER, W_LOWER_TASK_TRIGGER,
                     W_UPPER_AGV_ARRIVED, W_LOWER_AGV_ARRIVED, R_UPPER_PRODUCT_STATUS, R_LOWER_PRODUCT_STATUS,
                     R_UPPER_TASK_STATUS, R_LOWER_TASK_STATUS, R_UPPER_TASK_RESULT, R_LOWER_TASK_RESULT,
                     R_ALIVE_COUNT, R_USABLE_STATUS, R_UPPER_PRODUCT_STATUS_MANUAL_CONFIRM,
                     R_LOWER_PRODUCT_STATUS_MANUAL_CONFIRM, R_UPPER_NEXT_STATION_MANUAL_CONFIRM,
                     R_LOWER_NEXT_STATION_MANUAL_CONFIRM, R_WARNING_CODE1, R_ALARM_CODE1]
                ))},
            }

    # ------------------------------------------------------------------ internal logic
    def _complete_floor_locked(self, floor: int) -> None:
        addrs = FLOOR_ADDRS[floor]
        load_type = self._regs[addrs["load_type"]]
        # loadType=1 means material rolls onto the roller, 2 means it leaves.
        product = 2 if load_type == 2 else 1
        self._regs[addrs["product"]] = product
        self._regs[addrs["task_status"]] = 7
        self._regs[addrs["task_result"]] = 1
        self._pending[floor] = False
        self._completed[floor] = True
        self._scheduled.pop(floor, None)
        log.info("PLC floor %s completed (loadType=%s productStatus=%s taskStatus=7)", floor, load_type, product)

    def _tick_loop(self) -> None:
        while not self._stop.wait(0.05):
            now = time.monotonic()
            with self._lock:
                if now - self._alive_tick >= 1.0:
                    self._alive_tick = now
                    self._regs[R_ALIVE_COUNT] = (self._regs[R_ALIVE_COUNT] % 60000) + 1
                for floor, due in list(self._scheduled.items()):
                    if due <= now:
                        self._scheduled.pop(floor, None)
                        self._complete_floor_locked(floor)
                remaining = []
                for due, addr in self._manual_scheduled:
                    if due <= now:
                        self._regs[addr] = 1
                    else:
                        remaining.append((due, addr))
                self._manual_scheduled = remaining


class _ModbusServer(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True

    def __init__(self, server_address, plc: VirtualPLC):
        self.plc = plc
        super().__init__(server_address, _ModbusHandler)


class _ModbusHandler(socketserver.BaseRequestHandler):
    def handle(self):
        sock: socket.socket = self.request
        while True:
            header = self._recv_exact(7)
            if not header:
                return
            try:
                tx, proto, length, unit = struct.unpack(">HHHB", header)
            except struct.error:
                return
            if length < 2 or length > 260:
                return
            pdu = self._recv_exact(length - 1)
            if not pdu:
                return
            try:
                resp_pdu = self._dispatch(pdu)
            except Exception:
                resp_pdu = bytes([pdu[0] | 0x80, 0x04])
            frame = struct.pack(">HHHB", tx, proto, len(resp_pdu) + 1, unit) + resp_pdu
            sock.sendall(frame)

    def _dispatch(self, pdu: bytes) -> bytes:
        fc = pdu[0]
        plc: VirtualPLC = self.server.plc
        if fc == 3:  # read holding registers
            if len(pdu) < 5:
                return bytes([fc | 0x80, 0x03])
            start, qty = struct.unpack(">HH", pdu[1:5])
            if qty < 1 or qty > 125:
                return bytes([fc | 0x80, 0x03])
            try:
                values = plc.read_regs(start, qty)
            except ValueError:
                return bytes([fc | 0x80, 0x02])
            payload = b"".join(struct.pack(">H", value & 0xFFFF) for value in values)
            return bytes([fc, len(payload)]) + payload
        if fc == 6:  # write single register
            if len(pdu) < 5:
                return bytes([fc | 0x80, 0x03])
            addr, value = struct.unpack(">HH", pdu[1:5])
            if addr >= REGISTER_COUNT:
                return bytes([fc | 0x80, 0x02])
            plc._write_from_master(addr, value)
            return pdu[:5]
        if fc == 16:  # write multiple registers
            if len(pdu) < 6:
                return bytes([fc | 0x80, 0x03])
            start, qty, byte_count = struct.unpack(">HHB", pdu[1:6])
            if qty < 1 or byte_count != qty * 2 or len(pdu) < 6 + byte_count:
                return bytes([fc | 0x80, 0x03])
            if start + qty > REGISTER_COUNT:
                return bytes([fc | 0x80, 0x02])
            values = struct.unpack(">" + "H" * qty, pdu[6:6 + byte_count])
            for offset, value in enumerate(values):
                plc._write_from_master(start + offset, value)
            return pdu[:5]
        return bytes([fc | 0x80, 0x01])

    def _recv_exact(self, size: int) -> bytes:
        data = b""
        while len(data) < size:
            try:
                chunk = self.request.recv(size - len(data))
            except OSError:
                return b""
            if not chunk:
                return b""
            data += chunk
        return data
