#!/usr/bin/env python3
"""Summarize python-skills usage telemetry to surface overused and never-used Topic Guides."""

from __future__ import annotations

import argparse
import collections
import json
import os
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CATEGORIES = [
    "style-structure",
    "core-language",
    "testing-performance",
    "reliability-operations",
    "config-packaging",
]
FUNNEL_EVENTS = [
    "hook_nudged",
    "router_loaded",
    "index_read",
    "baseline_read",
    "guide_read",
    "reference_read",
]


def default_log_path() -> Path:
    base = os.environ.get("PYTHON_SKILLS_LOG_DIR")
    log_dir = Path(base).expanduser() if base else (Path.home() / ".local" / "state" / "python-skills")
    return log_dir / "usage.jsonl"


def discover_all_guides(root: Path) -> list[str]:
    guides: list[str] = []
    for cat in CATEGORIES:
        cat_dir = root / cat
        if not cat_dir.is_dir():
            continue
        for guide in sorted(cat_dir.glob("*/guide.md")):
            guides.append(guide.relative_to(root).as_posix())
    return guides


def main() -> int:
    parser = argparse.ArgumentParser(description="Report python-skills usage funnel, top guides, and 0-read guides.")
    parser.add_argument("--log", type=Path, default=default_log_path(), help="Path to usage.jsonl")
    parser.add_argument("--top", type=int, default=15, help="Max rows in top-used tables")
    args = parser.parse_args()

    all_guides = discover_all_guides(ROOT)
    if not args.log.is_file():
        print(f"No usage log found at {args.log}")
        print(f"Bundle contains {len(all_guides)} Topic Guides (all currently at 0 reads).")
        return 0

    funnel_raw: collections.Counter[str] = collections.Counter()
    funnel_sessions: dict[str, set[str]] = collections.defaultdict(set)
    guide_raw: collections.Counter[str] = collections.Counter()
    guide_sessions: dict[str, set[str]] = collections.defaultdict(set)
    ref_raw: collections.Counter[str] = collections.Counter()
    ref_sessions: dict[str, set[str]] = collections.defaultdict(set)
    total_events = 0

    with args.log.open("r", encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            try:
                rec = json.loads(line)
            except json.JSONDecodeError:
                continue
            event = str(rec.get("event") or "")
            target = str(rec.get("target") or "")
            sid = str(rec.get("session_id") or "unknown")
            total_events += 1
            funnel_raw[event] += 1
            funnel_sessions[event].add(sid)
            if event == "guide_read" and target:
                guide_raw[target] += 1
                guide_sessions[target].add(sid)
            elif event == "reference_read" and target:
                ref_raw[target] += 1
                ref_sessions[target].add(sid)

    print(f"python-skills Usage Report ({args.log}, {total_events} total events)\n")

    print("## Funnel")
    print(f"{'Event':<18} {'Unique Sessions':>15} {'Raw Events':>12}")
    print("-" * 47)
    for ev in FUNNEL_EVENTS:
        print(f"{ev:<18} {len(funnel_sessions[ev]):>15} {funnel_raw[ev]:>12}")

    print("\n## Most-Used Topic Guides (ranked by unique sessions)")
    ranked_guides = sorted(
        guide_raw.keys(),
        key=lambda t: (-len(guide_sessions[t]), -guide_raw[t], t),
    )
    if ranked_guides:
        print(f"{'Topic Guide':<58} {'Sessions':>8} {'Raw':>6}")
        print("-" * 74)
        for t in ranked_guides[: args.top]:
            print(f"{t:<58} {len(guide_sessions[t]):>8} {guide_raw[t]:>6}")
    else:
        print("  (none yet)")

    print("\n## Most-Used Deep References (ranked by unique sessions)")
    if ref_raw:
        ranked_refs = sorted(
            ref_raw.keys(),
            key=lambda t: (-len(ref_sessions[t]), -ref_raw[t], t),
        )
        print(f"{'Reference':<64} {'Sessions':>8} {'Raw':>6}")
        print("-" * 80)
        for t in ranked_refs[: args.top]:
            print(f"{t:<64} {len(ref_sessions[t]):>8} {ref_raw[t]:>6}")
    else:
        print("  (none yet)")

    unused = [g for g in all_guides if guide_raw[g] == 0]
    print(f"\n## Never-Used Topic Guides ({len(unused)}/{len(all_guides)})")
    for g in unused:
        print(f"  - {g}")

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
