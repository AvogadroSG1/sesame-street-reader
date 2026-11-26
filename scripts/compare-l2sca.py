#!/usr/bin/env python3
"""Compare this tool's Mean T-Unit Length and Clauses per T-Unit with NeoSCA.

Run through mise (`mise run compare:l2sca`; `mise run compare:l2sca -- --write` saves the
report) or directly with the reference environment's interpreter:

    .tools/l2sca/.venv/bin/python scripts/compare-l2sca.py [--write]

NeoSCA is the reference. `mise run setup:l2sca` installs it into .tools/l2sca/.venv. This
script runs NeoSCA as a separate process and never imports it. Nothing here ships in the
binary, and nothing is written into the repository unless --write is given. With --write the
whole report file is replaced, its header included; the header is generated here too.

For each sample in testdata/l2sca/ the script builds the Go command once into a temporary
directory, runs `cogload --json` on the sample with the project sidecar, and runs NeoSCA on
the same file. NeoSCA gets the text unchanged, as a .txt copy, and --newline-break two makes
blank lines sentence breaks, which the samples already end with a full stop.

The comparison is valid only on fragment-free text, so the run stops when this tool reports
any excluded fragments for a sample, and when either metric is unavailable.
"""

import argparse
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SAMPLES = ROOT / "testdata" / "l2sca"
REPORT = ROOT / "docs" / "plans" / "l2sca-comparison.md"
REFERENCE_PYTHON = ROOT / ".tools" / "l2sca" / ".venv" / "bin" / "python"
REFERENCE_ENV = ROOT / ".tools" / "l2sca" / "env.sh"
DEFAULT_SIDECAR_PYTHON = ROOT / "sidecar" / ".venv" / "bin" / "python"
REFERENCE_VARIABLES = ("JAVA_HOME", "STANFORD_PARSER_HOME", "STANFORD_TREGEX_HOME")


class Stop(Exception):
    """A condition that stops the comparison, with a message for the user."""


def reference_environment():
    """Return the environment NeoSCA needs: Java and the Stanford jars, from .tools/l2sca/env.sh."""
    if not REFERENCE_PYTHON.exists():
        raise Stop(f"the reference tool is missing ({REFERENCE_PYTHON} does not exist). Run: mise run setup:l2sca")
    if not REFERENCE_ENV.exists():
        raise Stop(f"{REFERENCE_ENV} is missing. Run: mise run setup:l2sca")
    env = dict(os.environ)
    for line in REFERENCE_ENV.read_text(encoding="utf-8").splitlines():
        words = shlex.split(line)
        if words and words[0] == "export":
            for word in words[1:]:
                name, _, value = word.partition("=")
                env[name] = value
    for name in REFERENCE_VARIABLES:
        value = env.get(name, "")
        if not value or not Path(value).exists():
            raise Stop(f"{name} does not point at an existing path ({value!r}). Run: mise run setup:l2sca")
    return env


def neosca_version(env):
    result = subprocess.run(
        [str(REFERENCE_PYTHON), "-m", "neosca", "--version"],
        capture_output=True, text=True, env=env, cwd=ROOT,
    )
    if result.returncode != 0:
        raise Stop("NeoSCA does not run:\n" + (result.stderr or result.stdout).strip())
    return result.stdout.strip() or "unknown"


def java_version_line(env):
    """The `version "..."` line that `java -version` prints (its first lines may be JVM notices)."""
    java = Path(env["JAVA_HOME"]) / "bin" / "java"
    result = subprocess.run([str(java), "-version"], capture_output=True, text=True, env=env)
    for line in (result.stderr + result.stdout).splitlines():
        if 'version "' in line:
            return line.strip()
    raise Stop(f"could not read the version from {java} -version")


def jar_names(home, pattern, exclude=None):
    names = sorted(p.name for p in Path(home).glob(pattern))
    if exclude:
        names = [name for name in names if not re.search(exclude, name)]
    if not names:
        raise Stop(f"no jar matching {pattern} in {home}")
    return names


def sidecar_python():
    """The project sidecar, found through SESAME_SIDECAR_PYTHON or the default venv path."""
    configured = os.environ.get("SESAME_SIDECAR_PYTHON")
    path = Path(configured) if configured else DEFAULT_SIDECAR_PYTHON
    if not path.exists():
        raise Stop(f"the sidecar is missing ({path} does not exist). Run: mise run setup")
    return path


def sidecar_versions(sidecar):
    """The spaCy and en_core_web_trf versions the sidecar imports, read from its environment."""
    code = (
        "import importlib.metadata as m; "
        "print(m.version('spacy')); print(m.version('en-core-web-trf'))"
    )
    result = subprocess.run([str(sidecar), "-c", code], capture_output=True, text=True, cwd=ROOT)
    lines = result.stdout.split()
    if result.returncode != 0 or len(lines) != 2:
        raise Stop("could not read the spaCy and model versions from the sidecar:\n" + result.stderr.strip())
    return lines[0], lines[1]


def build_command(directory):
    go = shutil.which("go")
    if go is None:
        raise Stop("go is not on PATH. Install Go (mise install) and rerun.")
    binary = Path(directory) / "sesame-street-reader"
    result = subprocess.run(
        [go, "build", "-o", str(binary), "."], cwd=ROOT, capture_output=True, text=True,
    )
    if result.returncode != 0:
        raise Stop("go build failed:\n" + result.stderr.strip())
    return binary


def measure_this_tool(binary, sample, sidecar):
    env = dict(os.environ, SESAME_SIDECAR_PYTHON=str(sidecar))
    result = subprocess.run(
        [str(binary), "cogload", "--json", str(sample)],
        capture_output=True, text=True, env=env, cwd=ROOT,
    )
    if result.returncode != 0:
        raise Stop(f"cogload failed on {sample.name}:\n" + (result.stderr or result.stdout).strip())
    doc = json.loads(result.stdout)["document"]

    for key, label in (("mean_t_unit_length", "Mean T-Unit Length"), ("clauses_per_t_unit", "Clauses per T-Unit")):
        metric = doc.get(key)
        if metric is None:
            raise Stop(f"{sample.name}: the output has no {key}")
        if metric.get("status") != "ok" or metric.get("value") is None:
            raise Stop(f"{sample.name}: {label} is unavailable: {metric.get('reason', 'no reason given')}")

    fragments = doc.get("fragments_excluded")
    if fragments is None:
        raise Stop(f"{sample.name}: the output has no fragments_excluded count")
    if fragments != 0:
        raise Stop(
            f"{sample.name}: this tool excluded {fragments} fragment(s) from its T-unit count. "
            "The comparison is valid only on fragment-free text, so this sample is not usable."
        )
    t_units = doc.get("t_units")
    clauses = doc.get("clauses")
    if not t_units or clauses is None:
        raise Stop(f"{sample.name}: the output has no T-unit or clause counts")

    return {
        "mlt": float(doc["mean_t_unit_length"]["value"]),
        "c_t": float(doc["clauses_per_t_unit"]["value"]),
        "t_units": t_units,
        "clauses": clauses,
        "words": doc["words"],
        "sentences": doc["sentences"],
        "fragments": fragments,
    }


def measure_neosca(env, sample, directory):
    # NeoSCA accepts only .txt, .docx and .odt files, and it prints its usage text and writes
    # nothing for any other extension. The sample is copied byte for byte to a .txt file.
    text_copy = Path(directory) / (sample.stem + ".txt")
    shutil.copyfile(sample, text_copy)
    out = Path(directory) / (sample.stem + ".neosca.json")
    result = subprocess.run(
        [
            str(REFERENCE_PYTHON), "-m", "neosca", str(text_copy),
            "--ftype", "txt", "--newline-break", "two", "--output-format", "json",
            "-o", str(out), "--yes", "--quiet",
        ],
        capture_output=True, text=True, env=env, cwd=directory,
    )
    if result.returncode != 0 or not out.exists():
        raise Stop(f"NeoSCA failed on {sample.name}:\n" + (result.stderr or result.stdout).strip())
    rows = json.loads(out.read_text(encoding="utf-8"))
    if not rows:
        raise Stop(f"NeoSCA wrote no rows for {sample.name}")
    row = rows[0]
    return {
        "mlt": float(row["MLT"]),
        "c_t": float(row["C/T"]),
        "t_units": int(row["T"]),
        "clauses": int(row["C"]),
        "words": int(row["W"]),
        "sentences": int(row["S"]),
    }


# The agreed tolerance: each metric on each sample must be within this many
# percent of the reference. Chosen by the project owner on 2026-11-26.
TOLERANCE_PERCENT = 6.0


def gap_percent(ours, reference):
    if reference == 0:
        return None
    return (ours - reference) / reference * 100


def gap(ours, reference):
    percent = gap_percent(ours, reference)
    if percent is None:
        return "n/a"
    return f"{percent:+.1f}%"


def outside_tolerance(rows):
    """Return (sample, metric, gap) for every value beyond the tolerance."""
    failures = []
    for name, ours, reference in rows:
        for key, label in (("mlt", "Mean T-Unit Length"), ("c_t", "Clauses per T-Unit")):
            percent = gap_percent(ours[key], reference[key])
            if percent is None or abs(percent) > TOLERANCE_PERCENT:
                failures.append((name, label, gap(ours[key], reference[key])))
    return failures


def verdict(rows):
    failures = outside_tolerance(rows)
    lines = ["## Tolerance", ""]
    if not failures:
        lines.append(f"Every value is within the {TOLERANCE_PERCENT:g}% tolerance.")
    else:
        lines.append(f"Outside the {TOLERANCE_PERCENT:g}% tolerance:")
        lines.append("")
        lines.extend(f"- {name}: {label} {value}" for name, label, value in failures)
    lines.append("")
    return "\n".join(lines)


def signed(ours, reference):
    return f"{ours - reference:+.2f}"


def header(version, java_line, parser_jars, tregex_jars, spacy, model):
    lines = [
        "# L2SCA comparison",
        "",
        f"Date: {date.today().isoformat()}",
        "",
        "Reference: NeoSCA, not the original Java L2SCA. NeoSCA is a fork of Xiaofei Lu's "
        "L2 Syntactic Complexity Analyzer (L2SCA) that runs the Stanford Parser and Stanford "
        "Tregex patterns on Java. The original L2SCA was not used: its download was not "
        "reachable from the environment where this report was made.",
        "",
        "Versions:",
        "",
        f"- NeoSCA: {version}",
        f"- Java: `{java_line}`",
        f"- Stanford Parser jars: {', '.join(parser_jars)}",
        f"- Stanford Tregex jar: {', '.join(tregex_jars)}",
        f"- spaCy (this tool's sidecar): {spacy}",
        f"- spaCy model (this tool's sidecar): en_core_web_trf {model}",
        "- Stanza: not used by NeoSCA and not installed",
        "",
        "The measured binary is built from the working tree when this report is generated, not "
        "from a commit.",
        "",
        f"Tolerance: each metric on each sample must be within {TOLERANCE_PERCENT:g}% of NeoSCA. "
        "The comparison exits with an error when any value falls outside it.",
        "",
    ]
    return "\n".join(lines)


def summary_table(rows):
    lines = [
        "## Summary",
        "",
        "Gap is (this tool minus NeoSCA) divided by NeoSCA. NeoSCA's values are as it prints them.",
        "",
        "| Sample | MLT: this tool | MLT: NeoSCA | MLT: difference | MLT: gap "
        "| C/T: this tool | C/T: NeoSCA | C/T: difference | C/T: gap "
        "| T-units: this tool / NeoSCA | Clauses: this tool / NeoSCA |",
        "|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|",
    ]
    for name, ours, reference in rows:
        lines.append(
            f"| {name} | {ours['mlt']:.2f} | {reference['mlt']:.2f} | {signed(ours['mlt'], reference['mlt'])} "
            f"| {gap(ours['mlt'], reference['mlt'])} | {ours['c_t']:.2f} | {reference['c_t']:.2f} "
            f"| {signed(ours['c_t'], reference['c_t'])} | {gap(ours['c_t'], reference['c_t'])} "
            f"| {ours['t_units']} / {reference['t_units']} | {ours['clauses']} / {reference['clauses']} |"
        )
    lines.append("")
    return "\n".join(lines)


def sample_table(name, ours, reference):
    lines = [
        f"## {name}",
        "",
        "| Measure | This tool | NeoSCA | Difference | Gap |",
        "|---|---:|---:|---:|---:|",
        f"| Mean T-Unit Length | {ours['mlt']:.2f} | {reference['mlt']:.2f} | {signed(ours['mlt'], reference['mlt'])} | {gap(ours['mlt'], reference['mlt'])} |",
        f"| Clauses per T-Unit | {ours['c_t']:.2f} | {reference['c_t']:.2f} | {signed(ours['c_t'], reference['c_t'])} | {gap(ours['c_t'], reference['c_t'])} |",
        "",
        "| Count | This tool | NeoSCA |",
        "|---|---:|---:|",
        f"| Words | {ours['words']} | {reference['words']} |",
        f"| Sentences | {ours['sentences']} | {reference['sentences']} |",
        f"| T-units | {ours['t_units']} | {reference['t_units']} |",
        f"| Clauses | {ours['clauses']} | {reference['clauses']} |",
        f"| Fragments excluded | {ours['fragments']} | not reported |",
        "",
    ]
    return "\n".join(lines)


def run_comparison():
    samples = sorted(SAMPLES.glob("*.md"))
    if not samples:
        raise Stop(f"no samples found in {SAMPLES}")
    env = reference_environment()
    version = neosca_version(env)
    java_line = java_version_line(env)
    parser_home = env["STANFORD_PARSER_HOME"]
    parser_jars = jar_names(parser_home, "stanford-parser*.jar", exclude=r"-(sources|javadoc)\.jar$")
    tregex_jars = jar_names(env["STANFORD_TREGEX_HOME"], "stanford-tregex.jar")
    sidecar = sidecar_python()
    spacy, model = sidecar_versions(sidecar)
    print(f"reference: NeoSCA {version}", file=sys.stderr)
    print(f"sidecar: {sidecar}", file=sys.stderr)

    rows = []
    with tempfile.TemporaryDirectory(prefix="l2sca-compare-") as directory:
        binary = build_command(directory)
        print(f"built {binary.name} into a temporary directory", file=sys.stderr)
        for sample in samples:
            print(f"measuring {sample.name}", file=sys.stderr)
            ours = measure_this_tool(binary, sample, sidecar)
            reference = measure_neosca(env, sample, directory)
            rows.append((sample.name, ours, reference))

    head = header(version, java_line, parser_jars, tregex_jars, spacy, model)
    sections = [verdict(rows), summary_table(rows)] + [
        sample_table(name, ours, reference) for name, ours, reference in rows
    ]
    return head + "\n" + "\n".join(sections), outside_tolerance(rows)


def main(argv=None):
    parser = argparse.ArgumentParser(description="Compare Mean T-Unit Length and Clauses per T-Unit with NeoSCA.")
    parser.add_argument(
        "--write", action="store_true",
        help=f"replace {REPORT.relative_to(ROOT)} with the report (the header is generated too)",
    )
    args = parser.parse_args(argv)
    try:
        report, failures = run_comparison()
    except Stop as error:
        print(f"compare-l2sca: error: {error}", file=sys.stderr)
        return 1
    print(report)
    if args.write:
        REPORT.parent.mkdir(parents=True, exist_ok=True)
        REPORT.write_text(report.rstrip() + "\n", encoding="utf-8")
        print(f"compare-l2sca: wrote {REPORT.relative_to(ROOT)}", file=sys.stderr)
    if failures:
        print(
            f"compare-l2sca: error: {len(failures)} value(s) outside the {TOLERANCE_PERCENT:g}% tolerance",
            file=sys.stderr,
        )
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
