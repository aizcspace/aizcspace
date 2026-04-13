#!/usr/bin/env python3
"""
gaas_boot.py — GAAS Platform Agent Bootstrap with Circuit Breaker + Stuck Detection

Adapted from OpenHarness for GAAS Platform.

Functions:
1. Ensure .claude/memory/ structure exists
2. Verify heartbeat.md and create from template if missing
3. Read heartbeat and output status summary
4. Circuit Breaker: auto-block after N consecutive failures
5. Stuck Detection: detect and flag tasks stuck in 'running' state
6. Cache-Aware prompt separation guidance

Usage:
    python3 scripts/gaas_boot.py [--max-failures 3]
    python3 scripts/gaas_boot.py --init
"""

import argparse
import sys
from datetime import datetime
from pathlib import Path
import re


MEMORY_DIR = ".claude/memory"
HEARTBEAT = ".claude/memory/heartbeat.md"
DEFAULT_MAX_CONSECUTIVE_FAILURES = 3


def init_memory():
    """Initialize memory workspace from template."""
    workspace = Path.cwd()
    memory_dir = workspace / MEMORY_DIR
    memory_dir.mkdir(parents=True, exist_ok=True)
    (memory_dir / "knowledge").mkdir(exist_ok=True)
    (memory_dir / "logs").mkdir(exist_ok=True)

    hb_path = memory_dir / "heartbeat.md"
    if not hb_path.exists():
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        content = f"""# Memory Heartbeat

> GAAS Platform memory pointer index. Keep this file < 2KB.

## Status

| Field | Value |
|-------|-------|
| Current Status | `idle` |
| Current Step | `init` |
| Last Execution Time | `{timestamp}` |
| Consecutive Failures | `0` |
| Total Executions | `0` |
| Circuit Breaker | `off` |
| Compaction Failures | `0` |
| Stuck Detection | `clear` |
| Blocking Reason | `None` |

## Knowledge Index

| Topic | Path | Last Updated |
|-------|------|--------------|
"""
        hb_path.write_text(content, encoding="utf-8")
        print(f"[BOOT] Created heartbeat: {hb_path}")
    else:
        print(f"[BOOT] heartbeat.md already exists, skipping creation.")

    print("[BOOT] Memory workspace initialized.")
    print(f"  L1: {hb_path}")
    print(f"  L2: {memory_dir / 'knowledge'}")
    print(f"  L3: {memory_dir / 'logs'}")


def read_heartbeat() -> dict:
    """Read heartbeat.md and parse current status."""
    hb_path = Path.cwd() / HEARTBEAT
    if not hb_path.exists():
        return {"status": "no_heartbeat", "message": "heartbeat.md does not exist"}

    content = hb_path.read_text(encoding="utf-8")

    def extract(field):
        m = re.search(rf"\| {re.escape(field)} \| `(.+?)`", content)
        return m.group(1) if m else "unknown"

    return {
        "status": extract("Current Status"),
        "current_step": extract("Current Step"),
        "last_execution": extract("Last Execution Time"),
        "consecutive_failures": int(extract("Consecutive Failures")) if extract("Consecutive Failures").isdigit() else 0,
        "total_executions": int(extract("Total Executions")) if extract("Total Executions").isdigit() else 0,
        "circuit_breaker": extract("Circuit Breaker"),
        "compaction_failures": int(extract("Compaction Failures")) if extract("Compaction Failures").isdigit() else 0,
        "stuck_detection": extract("Stuck Detection"),
        "blocking_reason": extract("Blocking Reason"),
    }


def update_heartbeat_field(field_name: str, new_value: str):
    """Directly update a field in heartbeat.md."""
    hb_path = Path.cwd() / HEARTBEAT
    if not hb_path.exists():
        return
    content = hb_path.read_text(encoding="utf-8")
    pattern = rf"(\| {re.escape(field_name)} \| )`[^`]*`"
    replacement = rf"\1`{new_value}`"
    content = re.sub(pattern, replacement, content)
    hb_path.write_text(content, encoding="utf-8")


def check_circuit_breaker(heartbeat: dict, max_failures: int) -> bool:
    """Returns True if execution should be BLOCKED."""
    if heartbeat.get("circuit_breaker") == "tripped":
        print("\n🔴 CIRCUIT BREAKER IS TRIPPED — Execution blocked.")
        print("   The task has been automatically suspended due to repeated failures.")
        print("   To reset: manually set 'Circuit Breaker' to 'off' in heartbeat.md")
        print("   and set 'Consecutive Failures' to '0'.")
        return True

    consecutive = heartbeat.get("consecutive_failures", 0)
    if consecutive >= max_failures:
        print(f"\n🔴 CIRCUIT BREAKER TRIPPING — {consecutive} consecutive failures (threshold: {max_failures})")
        print("   Automatically blocking task to prevent runaway API costs.")
        update_heartbeat_field("Circuit Breaker", "tripped")
        update_heartbeat_field("Current Status", "blocked")
        update_heartbeat_field("Blocking Reason", f"Circuit breaker: {consecutive} consecutive failures")
        update_heartbeat_field("Stuck Detection", f"tripped at {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
        return True

    return False


def check_stuck_detection(heartbeat: dict) -> bool:
    """Detect tasks stuck in 'running' state."""
    if heartbeat.get("status") == "running":
        print("\n⚠️  STUCK DETECTION: Status is still 'running' from a previous execution.")
        print("   The last execution likely crashed or was interrupted.")
        print("   Resetting status to 'idle' and incrementing failure count.")
        return True
    return False


def boot_report(max_failures: int) -> bool:
    """Generate startup report with circuit breaker and stuck detection."""
    print("=" * 60)
    print("  GAAS Platform — Agent Bootstrap Report")
    print(f"  Time: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    print("=" * 60)

    heartbeat = read_heartbeat()
    print(f"\n💓 Status: {heartbeat.get('status', 'unknown')}")
    print(f"📍 Current Step: {heartbeat.get('current_step', 'unknown')}")
    print(f"🔄 Total Executions: {heartbeat.get('total_executions', 0)}")
    print(f"❌ Consecutive Failures: {heartbeat.get('consecutive_failures', 0)}")
    print(f"🕐 Last Execution: {heartbeat.get('last_execution', 'unknown')}")
    print(f"🔌 Circuit Breaker: {heartbeat.get('circuit_breaker', 'off')}")

    workspace = Path.cwd()
    hb_path = workspace / HEARTBEAT
    hb_size = f"{hb_path.stat().st_size / 1024:.1f}KB" if hb_path.exists() else "0KB"
    knowledge_dir = workspace / MEMORY_DIR / "knowledge"
    topic_count = max(0, len(list(knowledge_dir.glob("*.md"))) - 1) if knowledge_dir.exists() else 0
    stream_path = workspace / MEMORY_DIR / "logs" / "execution_stream.log"
    stream_size = f"{stream_path.stat().st_size / 1024:.1f}KB" if stream_path.exists() else "0KB"

    print(f"\n📊 Memory Layers:")
    print(f"  L1 (heartbeat.md):       {hb_size} (target: <2KB)")
    print(f"  L2 (knowledge topics):   {topic_count} topic(s)")
    print(f"  L3 (execution stream):   {stream_size}")

    if check_circuit_breaker(heartbeat, max_failures):
        print("\n❌ Execution BLOCKED by circuit breaker. Manual intervention required.")
        print("=" * 60)
        return False

    if check_stuck_detection(heartbeat):
        update_heartbeat_field("Current Status", "idle")
        fail_count = heartbeat.get("consecutive_failures", 0) + 1
        update_heartbeat_field("Consecutive Failures", str(fail_count))
        update_heartbeat_field("Stuck Detection", f"recovered at {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
        print(f"   Status reset to 'idle'. Consecutive failures: {fail_count}")

    if heartbeat.get("status") == "mission_complete":
        print("\n🎉 Mission completed! No further execution needed.")
        print("=" * 60)
        return False

    total = heartbeat.get("total_executions", 0) + 1
    update_heartbeat_field("Total Executions", str(total))
    update_heartbeat_field("Last Execution Time", datetime.now().strftime("%Y-%m-%d %H:%M:%S"))

    print("\n✅ Bootstrap passed. Safe to proceed.")
    print("💡 Cache-Aware Tip: Keep mission.md and eval_criteria.md at the TOP of")
    print("   your LLM prompt (static content first) to maximize prompt cache hits.")
    print("=" * 60)
    return True


def main():
    parser = argparse.ArgumentParser(description="GAAS Platform Agent Bootstrap")
    parser.add_argument("--init", action="store_true", help="Initialize memory workspace for the first time")
    parser.add_argument("--max-failures", type=int, default=DEFAULT_MAX_CONSECUTIVE_FAILURES,
                        help=f"Circuit breaker threshold (default: {DEFAULT_MAX_CONSECUTIVE_FAILURES})")
    args = parser.parse_args()

    if args.init:
        init_memory()
    else:
        ready = boot_report(args.max_failures)
        sys.exit(0 if ready else 1)


if __name__ == "__main__":
    main()
