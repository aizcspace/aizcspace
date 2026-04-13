#!/usr/bin/env python3
"""
gaas_memory.py — GAAS Platform Three-Layer Self-Healing Memory Manager

Adapted from OpenHarness three-layer memory architecture for GAAS Platform.

Layer 1: .claude/memory/heartbeat.md  — Compact pointer index (< 2KB target)
Layer 2: .claude/memory/knowledge/*.md — Topic files (loaded on demand)
Layer 3: .claude/memory/logs/execution_stream.log — Append-only raw log

Usage:
    # Append to execution stream (Layer 3)
    python3 scripts/gaas_memory.py stream --step "Miner v2 API Design" --event "Added withdraw route"

    # Create or update a knowledge topic (Layer 2) and register pointer (Layer 1)
    python3 scripts/gaas_memory.py learn --topic "miner_v2_api" --insight "Withdraw uses POST /api/v1/miners/:id/withdraw with async processing"

    # Search execution stream by keyword (Layer 3 grep)
    python3 scripts/gaas_memory.py search --query "withdraw"

    # List all registered knowledge topics
    python3 scripts/gaas_memory.py topics

    # Validate memory integrity across all layers
    python3 scripts/gaas_memory.py check
"""

import argparse
import re
import sys
from datetime import datetime
from pathlib import Path


STREAM_LOG = ".claude/memory/logs/execution_stream.log"
KNOWLEDGE_DIR = ".claude/memory/knowledge"
HEARTBEAT = ".claude/memory/heartbeat.md"
MAX_TOPIC_FILE_LINES = 500
MAX_HEARTBEAT_SIZE_KB = 2


def now_str() -> str:
    return datetime.now().strftime("%Y-%m-%d %H:%M:%S")


def _workspace() -> Path:
    """Assume running from project root."""
    return Path.cwd()


# ─────────────────────────────────────────────
# Layer 3: Execution Stream (append-only log)
# ─────────────────────────────────────────────

def append_stream(step: str, event: str, level: str = "INFO"):
    """Append a structured entry to the execution stream log."""
    workspace = _workspace()
    log_path = workspace / STREAM_LOG
    log_path.parent.mkdir(parents=True, exist_ok=True)

    entry = f"[{now_str()}] [{level}] [Step: {step}] {event}\n"
    with open(log_path, "a", encoding="utf-8") as f:
        f.write(entry)

    print(f"[MEMORY-L3] {entry.strip()}")


def search_stream(query: str, max_results: int = 20):
    """Search the execution stream log by keyword (grep-like)."""
    workspace = _workspace()
    log_path = workspace / STREAM_LOG

    if not log_path.exists():
        print("[MEMORY-L3] No execution stream log found.")
        return []

    results = []
    with open(log_path, "r", encoding="utf-8") as f:
        for line_num, line in enumerate(f, 1):
            if query.lower() in line.lower():
                results.append((line_num, line.strip()))
                if len(results) >= max_results:
                    break

    if results:
        print(f"[MEMORY-L3] Found {len(results)} matches for '{query}':")
        for num, line in results:
            print(f"  L{num}: {line}")
    else:
        print(f"[MEMORY-L3] No matches for '{query}'.")

    return results


# ─────────────────────────────────────────────
# Layer 2: Knowledge Topic Files
# ─────────────────────────────────────────────

def _topic_path(topic: str) -> Path:
    """Get the path for a topic file."""
    slug = topic.strip().lower().replace(" ", "_").replace("-", "_")
    return _workspace() / KNOWLEDGE_DIR / f"{slug}.md"


def learn_topic(topic: str, insight: str):
    """Create or append to a knowledge topic file, and update Layer 1 pointer."""
    workspace = _workspace()
    knowledge_dir = workspace / KNOWLEDGE_DIR
    knowledge_dir.mkdir(parents=True, exist_ok=True)

    topic_file = _topic_path(topic)
    slug = topic_file.stem

    if topic_file.exists():
        content = topic_file.read_text(encoding="utf-8")
        line_count = content.count("\n")
        if line_count >= MAX_TOPIC_FILE_LINES:
            print(f"[MEMORY-L2] WARNING: Topic '{slug}' has {line_count} lines (max {MAX_TOPIC_FILE_LINES}). Consider splitting.")

        with open(topic_file, "a", encoding="utf-8") as f:
            f.write(f"\n## Entry — {now_str()}\n\n{insight}\n")
        print(f"[MEMORY-L2] Updated topic: {slug}")
    else:
        content = f"# {topic.replace('_', ' ').title()}\n\n"
        content += f"> Auto-created by gaas_memory.py on {now_str()}\n\n"
        content += f"## Entry — {now_str()}\n\n{insight}\n"
        topic_file.write_text(content, encoding="utf-8")
        print(f"[MEMORY-L2] Created new topic: {slug}")

    _update_knowledge_index(slug, f"{KNOWLEDGE_DIR}/{slug}.md")


def list_topics():
    """List all knowledge topic files."""
    workspace = _workspace()
    knowledge_dir = workspace / KNOWLEDGE_DIR
    if not knowledge_dir.exists():
        print("[MEMORY-L2] No knowledge directory found.")
        return []

    topics = sorted(knowledge_dir.glob("*.md"))
    topics = [t for t in topics if t.name != "README.md"]

    if topics:
        print(f"[MEMORY-L2] {len(topics)} topic(s) registered:")
        for t in topics:
            size = t.stat().st_size
            lines = t.read_text(encoding="utf-8").count("\n")
            print(f"  - {t.stem} ({size} bytes, {lines} lines)")
    else:
        print("[MEMORY-L2] No topic files found.")

    return [t.stem for t in topics]


# ─────────────────────────────────────────────
# Layer 1: Heartbeat Pointer Index
# ─────────────────────────────────────────────

def _ensure_heartbeat():
    hb_path = _workspace() / HEARTBEAT
    if hb_path.exists():
        return
    hb_path.parent.mkdir(parents=True, exist_ok=True)
    content = f"""# Memory Heartbeat

> GAAS Platform memory pointer index. Keep this file < 2KB.

## Status

| Field | Value |
|-------|-------|
| Current Status | `idle` |
| Current Step | `init` |
| Last Execution Time | `{now_str()}` |
| Consecutive Failures | `0` |

## Knowledge Index

| Topic | Path | Last Updated |
|-------|------|--------------|
"""
    hb_path.write_text(content, encoding="utf-8")
    print(f"[MEMORY-L1] Created heartbeat: {hb_path}")


def _update_knowledge_index(topic_slug: str, rel_path: str):
    """Add or update a pointer row in heartbeat.md's Knowledge Index table."""
    _ensure_heartbeat()
    hb_path = _workspace() / HEARTBEAT
    content = hb_path.read_text(encoding="utf-8")
    timestamp = now_str()

    pattern = rf"\| {re.escape(topic_slug)} \| `[^`]*` \| `[^`]*` \|"
    if re.search(pattern, content):
        content = re.sub(
            pattern,
            f"| {topic_slug} | `{rel_path}` | `{timestamp}` |",
            content,
        )
        print(f"[MEMORY-L1] Updated pointer: {topic_slug} -> {rel_path}")
    else:
        example_row = "| _example_ |"
        new_row = f"| {topic_slug} | `{rel_path}` | `{timestamp}` |"
        if example_row in content:
            content = content.replace(
                example_row,
                f"{new_row}\n{example_row}",
            )
        else:
            idx_match = re.search(
                r"(## Knowledge Index.*?\|[-| ]+\|\n)((?:\|.*\|\n)*)",
                content,
                re.DOTALL,
            )
            if idx_match:
                insert_pos = idx_match.end()
                content = content[:insert_pos] + f"{new_row}\n" + content[insert_pos:]
        print(f"[MEMORY-L1] Registered new pointer: {topic_slug} -> {rel_path}")

    hb_path.write_text(content, encoding="utf-8")

    size_kb = len(content.encode("utf-8")) / 1024
    if size_kb > MAX_HEARTBEAT_SIZE_KB:
        print(f"[MEMORY-L1] WARNING: heartbeat.md is {size_kb:.1f}KB (target: <{MAX_HEARTBEAT_SIZE_KB}KB). Consider pruning.")


def update_heartbeat_field(field_name: str, new_value: str):
    """Directly update a field in heartbeat.md."""
    _ensure_heartbeat()
    hb_path = _workspace() / HEARTBEAT
    content = hb_path.read_text(encoding="utf-8")
    pattern = rf"(\| {re.escape(field_name)} \| )`[^`]*`"
    replacement = rf"\1`{new_value}`"
    content = re.sub(pattern, replacement, content)
    hb_path.write_text(content, encoding="utf-8")
    print(f"[MEMORY-L1] Updated {field_name} -> {new_value}")


# ─────────────────────────────────────────────
# Integrity Check
# ─────────────────────────────────────────────

def check_integrity():
    """Validate that all Layer 1 pointers have corresponding Layer 2 files."""
    workspace = _workspace()
    hb_path = workspace / HEARTBEAT
    if not hb_path.exists():
        print("[MEMORY] heartbeat.md not found.")
        return False

    content = hb_path.read_text(encoding="utf-8")
    issues = []

    pointers = re.findall(
        rf"\| (\w+) \| `({re.escape(KNOWLEDGE_DIR)}/\w+\.md)` \| `[^`]*` \|",
        content,
    )

    for topic, rel_path in pointers:
        full_path = workspace / rel_path
        if not full_path.exists():
            issues.append(f"Dangling pointer: {topic} -> {rel_path} (file missing)")

    knowledge_dir = workspace / KNOWLEDGE_DIR
    if knowledge_dir.exists():
        registered_paths = {p for _, p in pointers}
        for f in knowledge_dir.glob("*.md"):
            if f.name == "README.md":
                continue
            rel = f"{KNOWLEDGE_DIR}/{f.name}"
            if rel not in registered_paths:
                issues.append(f"Orphan topic file: {rel} (no pointer in heartbeat.md)")

    size_kb = len(content.encode("utf-8")) / 1024
    if size_kb > MAX_HEARTBEAT_SIZE_KB:
        issues.append(f"heartbeat.md is {size_kb:.1f}KB (target: <{MAX_HEARTBEAT_SIZE_KB}KB)")

    stream_path = workspace / STREAM_LOG
    if stream_path.exists():
        stream_size_mb = stream_path.stat().st_size / (1024 * 1024)
        if stream_size_mb > 10:
            issues.append(f"Execution stream is {stream_size_mb:.1f}MB — consider archiving")

    if issues:
        print(f"[MEMORY] Integrity check found {len(issues)} issue(s):")
        for issue in issues:
            print(f"  ⚠️  {issue}")
        return False
    else:
        print("[MEMORY] ✅ All memory layers are consistent.")
        return True


# ─────────────────────────────────────────────
# CLI
# ─────────────────────────────────────────────

def main():
    parser = argparse.ArgumentParser(
        description="GAAS Platform Three-Layer Memory Manager"
    )
    subparsers = parser.add_subparsers(dest="command", help="Memory operations")

    p_stream = subparsers.add_parser("stream", help="Append to execution stream (Layer 3)")
    p_stream.add_argument("--step", required=True, help="Current execution step")
    p_stream.add_argument("--event", required=True, help="Event description")
    p_stream.add_argument("--level", default="INFO", choices=["INFO", "WARN", "ERROR", "SUCCESS"],
                          help="Log level")

    p_learn = subparsers.add_parser("learn", help="Record a knowledge insight (Layer 2)")
    p_learn.add_argument("--topic", required=True, help="Topic name/slug")
    p_learn.add_argument("--insight", required=True, help="Knowledge insight text")

    p_search = subparsers.add_parser("search", help="Search execution stream (Layer 3)")
    p_search.add_argument("--query", required=True, help="Search keyword")
    p_search.add_argument("--max", type=int, default=20, help="Max results")

    subparsers.add_parser("topics", help="List all knowledge topics (Layer 2)")

    p_update = subparsers.add_parser("update-heartbeat", help="Update a heartbeat field")
    p_update.add_argument("--field", required=True, help="Field name")
    p_update.add_argument("--value", required=True, help="New value")

    subparsers.add_parser("check", help="Validate memory integrity across all layers")

    args = parser.parse_args()

    if not args.command:
        parser.print_help()
        sys.exit(1)

    if args.command == "stream":
        append_stream(args.step, args.event, args.level)
    elif args.command == "learn":
        learn_topic(args.topic, args.insight)
    elif args.command == "search":
        search_stream(args.query, args.max)
    elif args.command == "topics":
        list_topics()
    elif args.command == "update-heartbeat":
        update_heartbeat_field(args.field, args.value)
    elif args.command == "check":
        ok = check_integrity()
        sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
