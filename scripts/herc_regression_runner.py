#!/usr/bin/env python3
"""
herc_regression_runner.py — GAAS Platform Regression Test Runner

Inspired by HERC (Harness Engineering Regression Copilot).

Features:
- Changed-filtered test execution (only tests related to changed files)
- Failure-first sorting (run historically flaky tests first)
- Three profiles: quick, standard, deep
- Test result recording for future failure-priority sorting

Usage:
    python3 scripts/herc_regression_runner.py --profile quick
    python3 scripts/herc_regression_runner.py --profile standard --changed
    python3 scripts/herc_regression_runner.py --profile deep
"""

import argparse
import json
import os
import subprocess
import sys
from collections import defaultdict
from datetime import datetime
from pathlib import Path


REGISTRY_FILE = ".claude/memory/herc-test-registry.json"


def load_registry():
    path = Path(REGISTRY_FILE)
    if path.exists():
        return json.loads(path.read_text(encoding="utf-8"))
    return {"tests": {}, "runs": []}


def save_registry(registry):
    Path(REGISTRY_FILE).parent.mkdir(parents=True, exist_ok=True)
    Path(REGISTRY_FILE).write_text(json.dumps(registry, indent=2), encoding="utf-8")


def get_changed_files(base_branch="main"):
    """Get list of files changed compared to base branch."""
    try:
        result = subprocess.run(
            ["git", "diff", f"{base_branch}...HEAD", "--name-only"],
            capture_output=True, text=True, check=True,
        )
        return [line.strip() for line in result.stdout.splitlines() if line.strip()]
    except subprocess.CalledProcessError:
        return []


def discover_go_tests(project_root: Path) -> list[dict]:
    """Discover Go tests in backend."""
    tests = []
    backend = project_root / "backend"
    if not backend.exists():
        return tests
    for go_mod_dir in [backend] + [d for d in backend.iterdir() if d.is_dir()]:
        if (go_mod_dir / "go.mod").exists():
            for root, _, files in os.walk(go_mod_dir):
                for f in files:
                    if f.endswith("_test.go"):
                        full = Path(root) / f
                        pkg = full.parent.relative_to(go_mod_dir)
                        tests.append({
                            "id": str(full.relative_to(project_root)),
                            "type": "go",
                            "path": str(full.relative_to(project_root)),
                            "package": str(pkg),
                            "command": ["go", "test", "./" + str(pkg).replace("\\", "/")],
                            "cwd": str(go_mod_dir),
                        })
    return tests


def discover_frontend_tests(project_root: Path) -> list[dict]:
    """Discover frontend tests (Vitest / Playwright)."""
    tests = []
    frontend = project_root / "frontend"
    if not frontend.exists():
        return tests
    if (frontend / "package.json").exists():
        tests.append({
            "id": "frontend/vitest",
            "type": "vitest",
            "path": "frontend/",
            "command": ["npm", "run", "test", "--", "--run"],
            "cwd": str(frontend),
        })
        tests.append({
            "id": "frontend/lint",
            "type": "lint",
            "path": "frontend/",
            "command": ["npm", "run", "lint"],
            "cwd": str(frontend),
        })
    return tests


def compute_failure_probability(registry, test_id: str) -> float:
    """Compute failure probability from registry history."""
    history = registry["tests"].get(test_id, {"runs": 0, "fails": 0})
    runs = history.get("runs", 0)
    fails = history.get("fails", 0)
    if runs == 0:
        return 0.5  # unknown = medium risk
    # Wilson score lower bound for conservative estimate
    p = fails / runs
    return p


def filter_tests_by_changed_files(tests, changed_files):
    """Keep only tests related to changed files."""
    if not changed_files:
        return tests
    related = []
    for t in tests:
        tid = t["id"]
        # simple heuristic: if any changed file shares directory prefix with test
        for cf in changed_files:
            # normalize path separators
            cf_norm = cf.replace("\\", "/")
            tid_norm = tid.replace("\\", "/")
            if cf_norm.startswith(t["path"].replace("\\", "/").rstrip("/") + "/"):
                related.append(t)
                break
            if tid_norm.startswith(cf_norm.rstrip("/") + "/"):
                related.append(t)
                break
    return related


def run_test(test: dict) -> dict:
    """Execute a single test and return result."""
    print(f"\n▶ Running: {test['id']}")
    try:
        result = subprocess.run(
            test["command"],
            cwd=test.get("cwd"),
            capture_output=True,
            text=True,
            timeout=300,
        )
        passed = result.returncode == 0
        if passed:
            print(f"  ✅ PASSED")
        else:
            print(f"  ❌ FAILED (exit {result.returncode})")
            # print last few lines of stderr/stdout for context
            output = (result.stdout + "\n" + result.stderr).strip().splitlines()
            for line in output[-5:]:
                print(f"     {line}")
        return {
            "id": test["id"],
            "passed": passed,
            "returncode": result.returncode,
            "timestamp": datetime.now().isoformat(),
        }
    except subprocess.TimeoutExpired:
        print(f"  ⏱️ TIMEOUT")
        return {"id": test["id"], "passed": False, "timeout": True, "timestamp": datetime.now().isoformat()}
    except Exception as e:
        print(f"  💥 ERROR: {e}")
        return {"id": test["id"], "passed": False, "error": str(e), "timestamp": datetime.now().isoformat()}


def run_regression(profile: str, changed_only: bool, base_branch: str):
    """Main regression runner."""
    print(f"[HERC] Starting regression run — profile={profile}, changed_only={changed_only}")
    project_root = Path.cwd()
    registry = load_registry()

    tests = []
    tests.extend(discover_go_tests(project_root))
    tests.extend(discover_frontend_tests(project_root))

    print(f"[HERC] Discovered {len(tests)} test suites")

    changed_files = get_changed_files(base_branch) if changed_only else []
    if changed_only:
        print(f"[HERC] Changed files: {len(changed_files)}")
        tests = filter_tests_by_changed_files(tests, changed_files)
        print(f"[HERC] Filtered to {len(tests)} related test suites")

    # failure-first sort
    for t in tests:
        t["failure_probability"] = compute_failure_probability(registry, t["id"])
    tests.sort(key=lambda x: x["failure_probability"], reverse=True)

    # Profile-specific selection
    if profile == "quick":
        # only top 5 highest risk + changed related
        tests = tests[:5]
    elif profile == "standard":
        # top 15
        tests = tests[:15]
    # deep = all

    print(f"[HERC] Will execute {len(tests)} test suites")
    for t in tests:
        print(f"   {t['id']} (p_fail={t['failure_probability']:.2f})")

    results = []
    any_failed = False
    for t in tests:
        res = run_test(t)
        results.append(res)
        # update registry
        entry = registry["tests"].setdefault(res["id"], {"runs": 0, "fails": 0})
        entry["runs"] += 1
        if not res["passed"]:
            entry["fails"] += 1
            any_failed = True
            if profile == "quick":
                print("[HERC] quick profile: stopping on first failure")
                break

    registry["runs"].append({
        "timestamp": datetime.now().isoformat(),
        "profile": profile,
        "changed_only": changed_only,
        "results": results,
    })
    save_registry(registry)

    print(f"\n[HERC] Run complete — {sum(1 for r in results if r['passed'])}/{len(results)} passed")
    if any_failed:
        print("[HERC] ❌ Failures detected")
        sys.exit(1)
    else:
        print("[HERC] ✅ All passed")


def main():
    parser = argparse.ArgumentParser(description="GAAS HERC Regression Runner")
    parser.add_argument("--profile", default="standard", choices=["quick", "standard", "deep"],
                        help="Run profile")
    parser.add_argument("--changed", action="store_true", help="Only run tests related to changed files")
    parser.add_argument("--base-branch", default="main", help="Base branch for changed file comparison")
    args = parser.parse_args()
    run_regression(args.profile, args.changed, args.base_branch)


if __name__ == "__main__":
    main()
