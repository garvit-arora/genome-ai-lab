"""Supervise the three trusted processes in a single Free Render web service.

No research code or untrusted PDF is executed here. Relate is rebuilt from
authoritative Mongo metadata/spans after every cold start.
"""

from __future__ import annotations

import os
import signal
import subprocess
import sys
import time
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
CHILDREN: list[subprocess.Popen] = []
STOPPING = False


def stop(_signum=None, _frame=None) -> None:
    global STOPPING
    STOPPING = True
    for process in reversed(CHILDREN):
        if process.poll() is None:
            process.terminate()


def start(command: list[str], *, cwd: Path = ROOT, env: dict[str, str]) -> subprocess.Popen:
    process = subprocess.Popen(command, cwd=cwd, env=env)
    CHILDREN.append(process)
    return process


def main() -> int:
    required = (
        "MONGODB_URI", "RESEARCH_TENANT_ID", "BACKEND_READ_TOKEN",
        "GRAPH_WRITE_TOKEN", "LAB_SESSION_SECRET",
    )
    if any(not os.environ.get(key) for key in required):
        print("Render service configuration incomplete", flush=True)
        return 2
    port = os.environ.get("PORT", "10000")
    if not port.isascii() or not port.isdecimal() or not 1 <= int(port) <= 65535:
        print("invalid Render port", flush=True)
        return 2
    env = os.environ.copy()
    env.update({
        "BACKEND_ADDR": "127.0.0.1:18084",
        "RESEARCH_API_ORIGIN": "http://127.0.0.1:18084",
        "RESEARCH_API_TOKEN": os.environ["BACKEND_READ_TOKEN"],
        "GRAPH_URL": "http://127.0.0.1:8090",
        "RELATE_PATH": str(ROOT / ".local" / "graph.rl"),
        "NODE_ENV": "production",
    })
    signal.signal(signal.SIGTERM, stop)
    signal.signal(signal.SIGINT, stop)
    backend = start([str(ROOT / "research-backend")], env=env)
    web = start(["node", "node_modules/next/dist/bin/next", "start",
                 "--hostname", "0.0.0.0", "--port", port], cwd=ROOT / "web", env=env)
    graph: subprocess.Popen | None = None
    next_rebuild = time.monotonic()
    exit_status = 0
    while not STOPPING:
        if backend.poll() is not None or web.poll() is not None:
            print("core service exited", flush=True)
            exit_status = 1
            stop()
            break
        if graph is not None and graph.poll() is not None:
            print("private graph service exited; rebuild scheduled", flush=True)
            graph = None
            next_rebuild = time.monotonic() + 30
        if graph is None and time.monotonic() >= next_rebuild:
            rebuild = start(
                [sys.executable, "-m", "scientific.graph_service.rebuild"],
                env=env,
            )
            while rebuild.poll() is None and not STOPPING:
                if backend.poll() is not None or web.poll() is not None:
                    exit_status = 1
                    stop()
                    break
                time.sleep(1)
            if STOPPING:
                break
            if rebuild.returncode == 0:
                graph = start([sys.executable, "-m", "uvicorn", "scientific.graph_service.app:app",
                               "--host", "127.0.0.1", "--port", "8090"], env=env)
            else:
                next_rebuild = time.monotonic() + 60
        time.sleep(1)
    stop()
    for process in reversed(CHILDREN):
        try:
            process.wait(timeout=10)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()
    return exit_status


if __name__ == "__main__":
    raise SystemExit(main())
