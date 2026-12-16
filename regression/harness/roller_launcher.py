#!/usr/bin/env python3
"""Start the real roller_pi Flask application on the test port.

The original roller_pi hard-codes port 8080 and starts its Device thread only in
the __main__ block. This launcher imports the same main module (so all routes and
the real Device polling logic are used), then runs it on the test port.
"""
from __future__ import annotations

import argparse
import os
import sys


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--dir", required=True, help="staged roller_pi directory")
    parser.add_argument("--port", type=int, required=True)
    parser.add_argument("--host", default="127.0.0.1", help="loopback IP to bind the Flask app")
    args = parser.parse_args()

    roller_dir = os.path.abspath(args.dir)
    os.chdir(roller_dir)
    sys.path.insert(0, roller_dir)

    import main as roller_main  # type: ignore  # noqa: PLC0415

    roller_main.ROLLER.daemon = True
    roller_main.ROLLER.start()
    roller_main.app.register_blueprint(roller_main.is_roller_alive_blueprint)
    roller_main.app.run(
        host=args.host,
        port=args.port,
        debug=False,
        use_reloader=False,
        threaded=True,
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
