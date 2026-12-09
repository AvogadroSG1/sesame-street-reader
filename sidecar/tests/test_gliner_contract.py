"""Executable contract for ssr-81h: offline-pinned GLiNER setup and Sidecar entity extraction.

Runs the real internal/sidecar/tunits.py subprocess over stdin/stdout JSON lines.
"""

import json
import ast
import os
import re
import runpy
import subprocess
import sys
from pathlib import Path

TUNITS = Path(__file__).resolve().parents[2] / "internal" / "sidecar" / "tunits.py"
PREFETCH = Path(__file__).resolve().parents[1] / "prefetch_gliner.py"
EXPECTED_MODEL = "urchade/gliner_medium-v2.1"
EXPECTED_REVISION = "40ec419335d09393f298636f471328b722c6da9e"


PIN_NAMES = {"MODEL", "GLINER_MODEL", "GLINER_REVISION", "DEBERTA_MODEL", "DEBERTA_REVISION"}


def test_prefetch_serializes_snapshot_downloads_on_windows(monkeypatch, tmp_path):
    import huggingface_hub
    import truststore

    downloads = []
    monkeypatch.setenv("SESAME_MODEL_CACHE", str(tmp_path))
    # Restore HF_HOME and the aliases that the prefetch entry point changes.
    monkeypatch.setenv("HF_HOME", str(tmp_path / "original"))
    monkeypatch.delenv("HF_HUB_CACHE", raising=False)
    monkeypatch.delenv("HUGGINGFACE_HUB_CACHE", raising=False)
    monkeypatch.setattr(truststore, "inject_into_ssl", lambda: None)
    monkeypatch.setattr(huggingface_hub, "snapshot_download", lambda **options: downloads.append(options))

    runpy.run_path(str(PREFETCH), run_name="__main__")

    assert len(downloads) == 2
    for options in downloads:
        assert options["cache_dir"] == str(tmp_path / "hub")
        if sys.platform == "win32":
            assert options["max_workers"] == 1
        else:
            assert "max_workers" not in options


def model_pins(source):
    """Return the module-level string constants in PIN_NAMES, by value, without importing the module."""
    pins = {}
    for node in ast.parse(source).body:
        if not isinstance(node, ast.Assign) or len(node.targets) != 1:
            continue
        target = node.targets[0]
        if isinstance(target, ast.Name) and target.id in PIN_NAMES:
            pins[target.id] = ast.literal_eval(node.value)
    return pins


def start_sidecar(extra_env=None):
    env = os.environ.copy()
    env["HF_HUB_OFFLINE"] = "1"
    env["TRANSFORMERS_OFFLINE"] = "1"
    if extra_env:
        env.update(extra_env)
    proc = subprocess.Popen(
        [sys.executable, str(TUNITS)],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        env=env,
    )
    ready_line = proc.stdout.readline()
    assert ready_line, f"sidecar exited before ready; stderr={proc.stderr.read()!r}"
    return proc, json.loads(ready_line)


def stop_sidecar(proc):
    if proc.stdin:
        proc.stdin.close()
    proc.wait(timeout=30)


def test_gliner_loads_offline_from_pinned_revision_and_extracts_entities():
    proc, ready = start_sidecar()
    try:
        assert ready.get("ready") is True
        caps = ready["capabilities"]
        assert caps["spacy"]["available"] is True
        assert caps["gliner"]["available"] is True, f"expected cached offline GLiNER, got {caps['gliner']!r}"
        assert caps["gliner"]["model"] == EXPECTED_MODEL
        assert caps["gliner"]["revision"] == EXPECTED_REVISION

        sentence = "The Knowledge Layer sends alerts to Slack and Kubernetes."
        req = {"id": 1, "sentences": [sentence]}
        proc.stdin.write(json.dumps(req) + "\n")
        proc.stdin.flush()
        reply = json.loads(proc.stdout.readline())
        assert reply["id"] == 1
        assert "error" not in reply

        res = reply["results"][0]
        assert isinstance(res.get("entities"), list)
        assert len(res["entities"]) >= 1
        for ent in res["entities"]:
            assert isinstance(ent["text"], str) and ent["text"]
            assert isinstance(ent["normalized"], str) and ent["normalized"]
            assert isinstance(ent["start"], int) and isinstance(ent["end"], int)
            assert 0 <= ent["start"] < ent["end"] <= len(sentence)
            assert isinstance(ent["score"], (int, float))

        nsubj = res.get("nsubj_span")
        assert isinstance(nsubj, dict), f"expected nsubj_span dict, got {nsubj!r}"
        assert 0 <= nsubj["start"] < nsubj["end"] <= len(sentence)
    finally:
        stop_sidecar(proc)


def test_gliner_absent_degrades_cleanly_while_serving_spacy_metrics(tmp_path):
    empty_cache = tmp_path / "empty_hf_cache"
    empty_cache.mkdir()
    proc, ready = start_sidecar(
        {
            "SESAME_MODEL_CACHE": "",
            "HF_HOME": str(empty_cache),
            "HF_HUB_CACHE": str(empty_cache),
            "HUGGINGFACE_HUB_CACHE": str(empty_cache),
        }
    )
    try:
        assert ready.get("ready") is True
        caps = ready["capabilities"]
        assert caps["spacy"]["available"] is True
        assert caps["gliner"]["available"] is False
        assert isinstance(caps["gliner"].get("reason"), str) and caps["gliner"]["reason"].strip()

        sentence = "Validate input, persist events, and emit alerts."
        req = {"id": 1, "sentences": [sentence]}
        proc.stdin.write(json.dumps(req) + "\n")
        proc.stdin.flush()
        reply = json.loads(proc.stdout.readline())
        assert reply["id"] == 1
        assert "error" not in reply

        res = reply["results"][0]
        assert res["fragment"] is False
        assert res["action_units"] == 3
        assert len(res["inline_enumerations"]) == 1
    finally:
        stop_sidecar(proc)




def supported_python_minors(requires_python):
    """Return the 3.x minors a ">=3.A,<3.B" requires-python admits."""
    match = re.fullmatch(r">=3\.(\d+),<3\.(\d+)", requires_python.replace(" ", ""))
    assert match, f"unexpected requires-python {requires_python!r}; update this parser"
    return range(int(match.group(1)), int(match.group(2)))


def missing_macos13_wheels(wheel_urls, minors):
    """Return the (interpreter, architecture) pairs with no wheel that installs on macOS 13."""
    missing = []
    for minor in minors:
        for arch in ("arm64", "x86_64"):
            tag = re.compile(rf"-cp3{minor}-cp3{minor}-macosx_(\d+)_\d+_(?:{arch}|universal2)\.whl$")
            found = (tag.search(url) for url in wheel_urls)
            if not any(m and int(m.group(1)) <= 13 for m in found):
                missing.append((f"cp3{minor}", arch))
    return missing


def test_uv_lock_includes_macos13_onnxruntime_wheels():
    import tomllib

    sidecar = Path(__file__).resolve().parents[1]
    project = tomllib.loads((sidecar / "pyproject.toml").read_text(encoding="utf-8"))
    minors = supported_python_minors(project["project"]["requires-python"])
    assert len(minors) > 0
    lock = tomllib.loads((sidecar / "uv.lock").read_text(encoding="utf-8"))
    ort_packages = [p for p in lock.get("package", []) if p.get("name") == "onnxruntime"]
    assert ort_packages, "onnxruntime not found in sidecar/uv.lock"
    wheels = [w["url"] for p in ort_packages for w in p.get("wheels", [])]
    # One wheel per supported interpreter and architecture: a wheel for another
    # interpreter does not make the locked install work on this one.
    missing = missing_macos13_wheels(wheels, minors)
    assert not missing, f"uv.lock has no macOS 13 onnxruntime wheel for {missing}"


def test_sesame_model_cache_overrides_ambient_hf_cache(tmp_path):
    empty_cache = tmp_path / "empty_sesame_cache"
    empty_cache.mkdir()
    proc, ready = start_sidecar({"SESAME_MODEL_CACHE": str(empty_cache)})
    try:
        assert ready.get("ready") is True
        gliner_cap = ready["capabilities"]["gliner"]
        assert gliner_cap["available"] is False, (
            "expected SESAME_MODEL_CACHE pointing to empty dir to override ambient HF cache"
        )
    finally:
        stop_sidecar(proc)

    # Stage the two pinned snapshots from whichever local cache is active into
    # a test-owned <root>/hub directory, then verify SESAME_MODEL_CACHE loads
    # from it even when ambient HF_* vars point at an empty directory.
    from huggingface_hub import snapshot_download

    effective_cache_dir = None
    if sesame_env := os.environ.get("SESAME_MODEL_CACHE", "").strip():
        effective_cache_dir = os.path.join(os.path.expanduser(sesame_env), "hub")
    gliner_snap = Path(
        snapshot_download(
            repo_id=EXPECTED_MODEL,
            revision=EXPECTED_REVISION,
            local_files_only=True,
            cache_dir=effective_cache_dir,
        )
    )
    deberta_snap = Path(
        snapshot_download(
            repo_id="microsoft/deberta-v3-base",
            revision="8ccc9b6f36199bec6961081d44eb72fb3f7353f3",
            local_files_only=True,
            cache_dir=effective_cache_dir,
        )
    )
    staged_root = tmp_path / "staged_sesame_cache"
    staged_hub = staged_root / "hub"
    staged_hub.mkdir(parents=True)
    for snap in (gliner_snap, deberta_snap):
        repo_dir = snap.resolve().parents[1]
        # Windows needs to know a symlink targets a directory; POSIX ignores the flag.
        (staged_hub / repo_dir.name).symlink_to(repo_dir, target_is_directory=True)

    proc2, ready2 = start_sidecar(
        {
            "SESAME_MODEL_CACHE": str(staged_root),
            "HF_HOME": str(empty_cache),
            "HF_HUB_CACHE": str(empty_cache),
            "HUGGINGFACE_HUB_CACHE": str(empty_cache),
        }
    )
    try:
        assert ready2.get("ready") is True
        assert ready2["capabilities"]["gliner"]["available"] is True, (
            f"expected SESAME_MODEL_CACHE={staged_root!r} to load offline GLiNER: {ready2}"
        )
    finally:
        stop_sidecar(proc2)


def test_notice_documents_sidecar_model_licences():
    notice = (Path(__file__).resolve().parents[2] / "NOTICE").read_text(encoding="utf-8")
    # Read the pins from the sidecar source so a bumped pin fails here until NOTICE follows.
    pins = model_pins(TUNITS.read_text(encoding="utf-8"))
    assert set(pins) == PIN_NAMES, f"could not read every model pin from tunits.py: {pins}"
    for name, value in pins.items():
        assert value in notice, f"NOTICE does not mention {name} = {value}"
    assert "Apache" in notice
    assert "3.8.0" in notice
