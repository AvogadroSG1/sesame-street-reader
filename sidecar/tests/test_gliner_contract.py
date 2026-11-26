"""Executable contract for ssr-81h: offline-pinned GLiNER setup and Sidecar entity extraction.

Runs the real internal/sidecar/tunits.py subprocess over stdin/stdout JSON lines.
"""

import json
import os
import subprocess
import sys
from pathlib import Path

TUNITS = Path(__file__).resolve().parents[2] / "internal" / "sidecar" / "tunits.py"
EXPECTED_MODEL = "urchade/gliner_medium-v2.1"
EXPECTED_REVISION = "40ec419335d09393f298636f471328b722c6da9e"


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


def test_nns_only_lemmatization_preserves_proper_nouns():
    sys.path.insert(0, str(TUNITS.parent))
    import tunits  # noqa: E402

    nlp = tunits.load_pipeline()
    assert hasattr(tunits, "normalize_entity_span"), "tunits.normalize_entity_span must exist"

    s1 = "The routers forward requests."
    doc1 = nlp(s1)
    assert tunits.normalize_entity_span(doc1, 0, len("The routers")) == "router"

    s2 = "Teams, Kubernetes, Redis, and Jenkins run here."
    doc2 = nlp(s2)
    for proper in ("Teams", "Kubernetes", "Redis", "Jenkins"):
        start = s2.index(proper)
        assert tunits.normalize_entity_span(doc2, start, start + len(proper)) == proper.lower()
