"""Offline, read-only release gate for the complete ResearchOS deployment.

This deliberately checks the *whole* product, not just whether the Go backend
image builds. It prints no environment values, repository URLs, or secrets.
"""

from __future__ import annotations

import argparse
import json
from pathlib import Path
import re
import subprocess


ROOT = Path(__file__).resolve().parents[1]


def _git_ok(*args: str, root: Path) -> bool:
    result = subprocess.run(
        ["git", *args], cwd=root, stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL, check=False,
    )
    return result.returncode == 0


def audit(root: Path) -> list[dict[str, str]]:
    findings: list[dict[str, str]] = []

    def block(code: str, detail: str) -> None:
        findings.append({"code": code, "detail": detail})

    if not _git_ok("remote", "get-url", "origin", root=root):
        block("source_remote_missing", "No origin remote is configured for source deployment.")
    if not _git_ok("ls-files", "--error-unmatch", "render.yaml", root=root):
        block("source_untracked", "The deployment manifest is not in a tracked commit.")

    manifest = (root / "render.yaml").read_text(encoding="utf-8") if (root / "render.yaml").is_file() else ""
    service_types = re.findall(r"^\s*-\s*type:\s*(\w+)", manifest, re.MULTILINE)
    bundled = "Dockerfile.render" in manifest and (root / "Dockerfile.render").is_file() and (root / "scripts" / "render_start.py").is_file()
    if len(service_types) < 3 and not bundled:
        block("service_topology_incomplete", "The manifest lacks separate web, backend, and private graph services.")
    if bundled and not re.search(r"^\s*disk:\s*$", manifest, re.MULTILINE):
        block("graph_ephemeral", "The bundled Relate graph is rebuilt after restart but has no persistent Render disk or restore drill.")
    if re.search(r"^\s*plan:\s*free\s*$", manifest, re.MULTILINE):
        block("scheduler_not_always_on", "A Free Render web instance can sleep; the in-process hourly scheduler is not guaranteed.")
    if not re.search(r"^\s*-\s*key:\s*INDEX_ENABLED\s*$", manifest, re.MULTILINE):
        block("indexing_unconfigured", "The deployment has no explicit PDF indexing configuration.")
    elif re.search(r"-\s*key:\s*INDEX_ENABLED\s*\n\s*value:\s*[\"']?false", manifest):
        block("indexing_disabled", "PDF indexing is disabled; no isolated VM worker is deployed.")
    if re.search(r"-\s*key:\s*ARCHIVE_ENABLED\s*\n\s*value:\s*[\"']?false", manifest):
        block("archive_disabled", "The hosted preview will not archive new PDF bytes until Drive secrets are configured and archiving is enabled.")

    web_proxy = (root / "web" / "proxy.ts").read_text(encoding="utf-8") if (root / "web" / "proxy.ts").is_file() else ""
    if "local workbench" in web_proxy and "127\\.0\\.0\\.1" in web_proxy:
        block("public_web_denied", "The frontend proxy rejects non-loopback hosts.")
    web_package = (root / "web" / "package.json").read_text(encoding="utf-8") if (root / "web" / "package.json").is_file() else ""
    if "next start --hostname 127.0.0.1" in web_package:
        block("web_loopback_bind", "The Next.js production start command binds only to loopback.")

    graph_route = (root / "web" / "app" / "api" / "interaction" / "route.ts")
    graph_text = graph_route.read_text(encoding="utf-8") if graph_route.is_file() else ""
    if 'graphURL !== "http://127.0.0.1:8090"' in graph_text and not bundled:
        block("graph_local_only", "Chat can reach only a loopback graph service; a hosted private graph path is absent.")

    mongo_reads = (root / "internal" / "discoverymongo" / "read.go")
    reads_text = mongo_reads.read_text(encoding="utf-8") if mongo_reads.is_file() else ""
    if "review_queue_not_migrated" in reads_text or "timeline_not_migrated" in reads_text:
        block("api_cutover_incomplete", "At least one Mongo discovery endpoint still returns a migration-unavailable response.")

    return findings


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--json", action="store_true", help="emit machine-readable results")
    args = parser.parse_args()
    findings = audit(ROOT)
    report = {"ready": not findings, "blockers": findings}
    if args.json:
        print(json.dumps(report, indent=2))
    else:
        print("Production release gate:", "PASS" if report["ready"] else "BLOCKED")
        for item in findings:
            print(f"- {item['code']}: {item['detail']}")
    return 0 if report["ready"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
