"""ssr-rx6.4: diff cogload output and summarise timings across hosts.

Usage: compare_measure.py <baseline-dir> <name>=<dir> [<name>=<dir> ...]

Each dir holds json/, table/, timings.json (from TestResearchMeasureSidecar)
and optionally cli.json. The baseline is macOS. Writes Markdown to stdout.
"""

import json
import math
import os
import sys


def load(path):
    with open(path, encoding="utf-8") as f:
        return json.load(f)


def normalise(node):
    """Replace host config paths with their file name; built-in paths stay."""
    if isinstance(node, dict):
        out = {}
        for key, value in node.items():
            if key == "path" and isinstance(value, str) and not value.startswith("built-in/"):
                value = "<config>/" + value.replace("\\", "/").rsplit("/", 1)[-1]
            out[key] = normalise(value)
        return out
    if isinstance(node, list):
        return [normalise(v) for v in node]
    return node


def leaf_diffs(a, b, path=""):
    if isinstance(a, dict) and isinstance(b, dict):
        for key in sorted(set(a) | set(b)):
            if key not in a or key not in b:
                yield (f"{path}.{key}", a.get(key, "<missing>"), b.get(key, "<missing>"))
            else:
                yield from leaf_diffs(a[key], b[key], f"{path}.{key}")
    elif isinstance(a, list) and isinstance(b, list):
        if len(a) != len(b):
            yield (f"{path}[len]", len(a), len(b))
        for i, (x, y) in enumerate(zip(a, b)):
            yield from leaf_diffs(x, y, f"{path}[{i}]")
    elif a != b:
        yield (path, a, b)


def metric_of(path):
    parts = [p for p in path.replace("[", ".[").split(".") if p and not p.startswith("[")]
    return ".".join(parts[:2]) if parts else path


def pct(values, q):
    if not values:
        return float("nan")
    ordered = sorted(values)
    return ordered[max(0, math.ceil(q * len(ordered)) - 1)]


def fmt(x):
    return "n/a" if x is None or (isinstance(x, float) and math.isnan(x)) else f"{x:.2f}"


def compare(base, other):
    names = sorted(os.listdir(os.path.join(base, "json")))
    extra = sorted(set(os.listdir(os.path.join(other, "json"))) - set(names))
    identical, differing, by_metric, examples, max_abs = 0, [], {}, [], 0.0
    for name in names:
        theirs = os.path.join(other, "json", name)
        if not os.path.exists(theirs):
            differing.append((name, "missing"))
            continue
        a = normalise(load(os.path.join(base, "json", name)))
        b = normalise(load(theirs))
        diffs = list(leaf_diffs(a, b))
        if not diffs:
            identical += 1
            continue
        differing.append((name, len(diffs)))
        for path, x, y in diffs:
            key = metric_of(path)
            by_metric[key] = by_metric.get(key, 0) + 1
            if isinstance(x, (int, float)) and isinstance(y, (int, float)) and not isinstance(x, bool):
                max_abs = max(max_abs, abs(x - y))
            if len(examples) < 25:
                examples.append((name, path, x, y))
    tables_raw, tables_eol_only, tables_diff = 0, [], []
    for name in sorted(os.listdir(os.path.join(base, "table"))):
        theirs = os.path.join(other, "table", name)
        with open(os.path.join(base, "table", name), "rb") as f:
            mine = f.read()
        data = open(theirs, "rb").read() if os.path.exists(theirs) else None
        if data == mine:
            tables_raw += 1
        elif data is not None and data.replace(b"\r\n", b"\n") == mine:
            tables_eol_only.append(name)
        else:
            tables_diff.append(name)
    return {
        "docs": len(names), "extra": extra, "identical": identical, "differing": differing, "by_metric": by_metric,
        "examples": examples, "max_abs": max_abs, "tables_raw": tables_raw, "tables_eol_only": tables_eol_only,
        "tables_diff": tables_diff,
    }


def timing_row(label, t):
    cold = t.get("cold_start_seconds") or []
    docs = t.get("docs") or []
    secs = [d["seconds"] for d in docs]
    kb = sum(d["bytes"] for d in docs) / 1024
    total = t.get("total_docs_seconds", 0.0)
    return (
        f"| {label} | {t['goos']}/{t['goarch']} ({t['cpus']} CPU) | {len(cold)} | {fmt(pct(cold, 0.5))} | {fmt(pct(cold, 0.9))} "
        f"| {fmt(min(cold) if cold else None)} | {fmt(max(cold) if cold else None)} | {len(docs)} | {fmt(pct(secs, 0.5))} "
        f"| {fmt(pct(secs, 0.9))} | {fmt(total)} | {fmt(total / kb if kb else None)} |"
    )


def main():
    base = sys.argv[1]
    others = [arg.split("=", 1) for arg in sys.argv[2:]]
    hosts = [("macos (baseline)", base)] + [(name, path) for name, path in others]
    print("# ssr-rx6.4 Windows Sidecar measurement\n")
    print("## Timings (seconds)\n")
    print("| run | host | cold n | cold p50 | cold p90 | cold min | cold max | docs | doc p50 | doc p90 | docs total | s per KB |")
    print("|---|---|---|---|---|---|---|---|---|---|---|---|")
    for label, path in hosts:
        print(timing_row(label, load(os.path.join(path, "timings.json"))))
    print()
    for label, path in hosts:
        cli = os.path.join(path, "cli.json")
        if os.path.exists(cli):
            print(f"- CLI `{label}`: `{json.dumps(load(cli))}`")
    print()
    for label, path in hosts:
        t = load(os.path.join(path, "timings.json"))
        slow = sorted(t["docs"], key=lambda d: -d["seconds"])[:5]
        print(f"- Slowest docs `{label}`: " + ", ".join(f"{d['name']} {d['bytes'] // 1024} KB {d['seconds']:.1f}s" for d in slow))
        print(f"- Capabilities `{label}`: `{json.dumps(t.get('capabilities'))}`")
    print("\n## Output parity against macOS\n")
    for label, path in hosts[1:]:
        r = compare(base, path)
        print(f"### {label}\n")
        print(f"- JSON identical (config paths normalised): **{r['identical']} / {r['docs']}**")
        print(f"- Tables byte-identical: **{r['tables_raw']} / {r['docs']}**")
        if r["tables_eol_only"]:
            print(f"- Tables equal only after CRLF→LF: {len(r['tables_eol_only'])}: " + ", ".join(r["tables_eol_only"][:40]))
        if r["extra"]:
            print("- Docs only this host produced: " + ", ".join(r["extra"][:40]))
        print(f"- Max absolute numeric difference: {r['max_abs']}")
        if r["by_metric"]:
            print("- Differing leaves by metric: " + ", ".join(f"`{k}` {v}" for k, v in sorted(r["by_metric"].items(), key=lambda kv: -kv[1])))
        if r["differing"]:
            print("- Differing docs: " + ", ".join(f"{n} ({c})" for n, c in r["differing"][:40]))
        for name, p, x, y in r["examples"]:
            print(f"  - `{name}` `{p}`: mac `{json.dumps(x)[:120]}` vs `{json.dumps(y)[:120]}`")
        if r["tables_diff"]:
            print("- Differing tables: " + ", ".join(r["tables_diff"][:40]))
        print()


if __name__ == "__main__":
    main()
