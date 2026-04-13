#!/usr/bin/env python3
"""
generate_skill_from_git.py — ECC Tools inspired skill generator for GAAS Platform

Analyzes git history to extract recurring code patterns and generates
standard SKILL.md files for the GAAS skill system.

Usage:
    python3 scripts/generate_skill_from_git.py --min-occurrences 3 --output-dir .claude/skills/auto
    python3 scripts/generate_skill_from_git.py --since "2 weeks ago" --domain backend
"""

import argparse
import os
import re
import subprocess
import sys
from collections import Counter
from datetime import datetime
from pathlib import Path


def run_git_log(since: str | None, path_filter: str | None) -> list[str]:
    """Fetch commit messages from git log."""
    cmd = ["git", "log", "--pretty=format:%s"]
    if since:
        cmd.extend(["--since", since])
    if path_filter:
        cmd.extend(["--", path_filter])
    try:
        result = subprocess.run(cmd, capture_output=True, text=True, check=True)
        return [line.strip() for line in result.stdout.splitlines() if line.strip()]
    except subprocess.CalledProcessError as e:
        print(f"[ERROR] git log failed: {e}")
        return []


def run_git_diff_stats(since: str | None, path_filter: str | None) -> list[str]:
    """Fetch frequently changed file paths from git history."""
    cmd = ["git", "log", "--name-only", "--pretty=format:"]
    if since:
        cmd.extend(["--since", since])
    if path_filter:
        cmd.extend(["--", path_filter])
    try:
        result = subprocess.run(cmd, capture_output=True, text=True, check=True)
        files = [line.strip() for line in result.stdout.splitlines() if line.strip()]
        return files
    except subprocess.CalledProcessError as e:
        print(f"[ERROR] git diff stats failed: {e}")
        return []


def extract_patterns(messages: list[str]) -> dict[str, int]:
    """Extract recurring keywords / patterns from commit messages."""
    patterns = Counter()

    # Common prefixes
    prefix_re = re.compile(r"^(feat|fix|refactor|perf|test|docs|chore|ci)(\([^)]+\))?:")
    for msg in messages:
        m = prefix_re.match(msg)
        if m:
            scope = m.group(2) or "(general)"
            patterns[f"type:{m.group(1)} scope:{scope}"] += 1

    # Action verbs
    verbs = ["add", "update", "remove", "fix", "refactor", "implement", "optimize", "introduce"]
    for msg in messages:
        lower = msg.lower()
        for v in verbs:
            if lower.startswith(v):
                # capture next 2-3 words as pattern
                words = lower.split()
                if len(words) >= 3:
                    key = f"action:{v} target:{' '.join(words[1:3])}"
                    patterns[key] += 1

    # Specific scope mentions
    scope_keywords = [
        "miner", "wallet", "dex", "billing", "auth", "workflow",
        "market", "aizc", "console", "agent", "evolution", "gep"
    ]
    for msg in messages:
        lower = msg.lower()
        for kw in scope_keywords:
            if kw in lower:
                patterns[f"domain:{kw}"] += 1

    return dict(patterns)


def generate_skill_md(domain: str, patterns: dict[str, int], file_hotspots: list[str], min_occurrences: int) -> str:
    """Generate a SKILL.md content block."""
    timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
    skill_name = f"{domain}-auto-patterns"
    description = f"Auto-generated skill from git history for {domain} domain ({timestamp})"

    lines = [
        "---",
        f"name: {skill_name}",
        f"description: {description}",
        "trigger:",
        f'  - "{domain}"',
        "---",
        "",
        f"# {domain.title()} Domain — Recurring Patterns",
        "",
        "> This skill was automatically generated from project git history.",
        f"> Generated at: {timestamp}",
        "",
        "## Common Commit Patterns",
        "",
    ]

    filtered = {k: v for k, v in patterns.items() if v >= min_occurrences}
    sorted_patterns = sorted(filtered.items(), key=lambda x: x[1], reverse=True)

    if sorted_patterns:
        for pattern, count in sorted_patterns[:15]:
            lines.append(f"- **{pattern}** — observed {count} times")
    else:
        lines.append("_No recurring patterns met the threshold._")

    lines.extend([
        "",
        "## File Hotspots",
        "",
        "The following files are changed most frequently in this domain:",
        "",
    ])

    counter = Counter(file_hotspots)
    for f, c in counter.most_common(10):
        lines.append(f"- `{f}` — {c} changes")

    lines.extend([
        "",
        "## Learned Guidelines",
        "",
        "Based on the observed patterns:",
        "",
        "1. Follow conventional commit prefixes (`feat`, `fix`, `refactor`, `perf`).",
        f"2. When modifying **{domain}** domain code, ensure related tests are updated.",
        "3. Check file hotspots above for coupling; changes there often require broader review.",
        "4. Prefer small, focused commits that map to a single pattern.",
        "",
        "## Verification",
        "",
        "- [ ] New code follows the dominant patterns observed in this domain.",
        "- [ ] Frequently changed files have corresponding regression tests.",
    ])

    return "\n".join(lines)


def main():
    parser = argparse.ArgumentParser(description="Generate SKILL.md from git history")
    parser.add_argument("--domain", required=True, help="Domain name (e.g., backend, frontend, contracts)")
    parser.add_argument("--since", default="4 weeks ago", help="Git --since filter")
    parser.add_argument("--path-filter", help="Git path filter (e.g., backend/)")
    parser.add_argument("--min-occurrences", type=int, default=3, help="Minimum occurrences to include pattern")
    parser.add_argument("--output-dir", default=".claude/skills/auto", help="Output directory for generated skill")
    args = parser.parse_args()

    path_filter = args.path_filter or args.domain

    print(f"[SKILL-GEN] Analyzing git history for domain: {args.domain}")
    print(f"[SKILL-GEN] Path filter: {path_filter}")
    print(f"[SKILL-GEN] Since: {args.since}")

    messages = run_git_log(args.since, path_filter)
    files = run_git_diff_stats(args.since, path_filter)

    print(f"[SKILL-GEN] Found {len(messages)} commits, {len(files)} changed files")

    patterns = extract_patterns(messages)
    skill_md = generate_skill_md(args.domain, patterns, files, args.min_occurrences)

    output_dir = Path(args.output_dir)
    output_dir.mkdir(parents=True, exist_ok=True)
    output_path = output_dir / f"{args.domain}-auto-patterns.md"
    output_path.write_text(skill_md, encoding="utf-8")

    print(f"[SKILL-GEN] Generated skill: {output_path}")

    # Summary
    filtered = {k: v for k, v in patterns.items() if v >= args.min_occurrences}
    print(f"[SKILL-GEN] Patterns extracted: {len(filtered)}")
    if filtered:
        top = sorted(filtered.items(), key=lambda x: x[1], reverse=True)[0]
        print(f"[SKILL-GEN] Top pattern: {top[0]} ({top[1]} times)")


if __name__ == "__main__":
    main()
