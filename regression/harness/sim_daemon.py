#!/usr/bin/env python3
"""Run virtual PLC + RCS/buffer/lifter simulators in one process."""
from __future__ import annotations

import argparse
import logging
import signal
import sys
import threading
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from common import (  # noqa: E402
    AGV_PROFILES,
    ALL_BUFFER_IDS,
    ALL_LIFTER_IDS,
    PLC_PORT,
    buffer_host,
    ensure_runtime_dirs,
    lifter_host,
)
from simulators import ControlServer, DeviceSimulator, RcsSimulator  # noqa: E402
from virtual_plc import VirtualPLC  # noqa: E402


def main() -> int:
    parser = argparse.ArgumentParser(description="pod2 regression simulator daemon")
    parser.add_argument("--agv-count", type=int, default=1)
    parser.add_argument("--device-mode", choices=("minimal", "all"), default="minimal")
    parser.add_argument("--device-callback-delay", type=float, default=0.35)
    parser.add_argument("--duplicate-callback-after-finish-delay", type=float, default=0.0)
    args = parser.parse_args()
    if args.agv_count < 1:
        raise SystemExit("--agv-count must be >= 1")

    ensure_runtime_dirs()
    logging.basicConfig(
        level=logging.INFO,
        format="%(asctime)s %(levelname)s %(name)s: %(message)s",
        stream=sys.stdout,
    )
    plcs = [VirtualPLC(port=PLC_PORT + index) for index in range(args.agv_count)]
    for plc in plcs:
        plc.start()
    rcs = RcsSimulator()
    # The first PLC is the primary one used by the existing single-AGV flows.
    def clear_repair_material(agv_code: str) -> None:
        for index, profile in enumerate(AGV_PROFILES[:len(plcs)]):
            if str(profile["agv_id"]) == str(agv_code):
                plcs[index].clear_products()
                return
        if plcs:
            plcs[0].clear_products()

    rcs.set_repair_clear_callback(clear_repair_material)
    if args.device_mode == "all":
        device_sims = [
            DeviceSimulator(
                buffer_ids=(buffer_id,), lifter_ids=(), host=buffer_host(buffer_id),
                auto_complete_delay=args.device_callback_delay,
                duplicate_callback_after_finish_delay=args.duplicate_callback_after_finish_delay,
            )
            for buffer_id in ALL_BUFFER_IDS
        ]
        device_sims.extend(
            DeviceSimulator(
                buffer_ids=(), lifter_ids=(lifter_id,), host=lifter_host(lifter_id),
                auto_complete_delay=args.device_callback_delay,
                duplicate_callback_after_finish_delay=args.duplicate_callback_after_finish_delay,
            )
            for lifter_id in ALL_LIFTER_IDS
        )
    else:
        device_sims = [DeviceSimulator(
            auto_complete_delay=args.device_callback_delay,
            duplicate_callback_after_finish_delay=args.duplicate_callback_after_finish_delay,
        )]
    devices = device_sims[0]
    control = ControlServer(plcs[0], rcs, devices)
    logging.getLogger("sim_daemon").info("simulator daemon ready")

    stop = threading.Event()

    def _stop(*_args):
        stop.set()

    try:
        signal.signal(signal.SIGINT, _stop)
        signal.signal(signal.SIGTERM, _stop)
    except Exception:  # noqa: BLE001
        pass

    try:
        while not stop.wait(0.5):
            pass
    except KeyboardInterrupt:
        pass
    finally:
        for plc in plcs:
            plc.stop()
        logging.getLogger("sim_daemon").info("simulator daemon stopped")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
