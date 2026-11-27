"""Executable protocol contract for ssr-s1i: per-model capabilities and Immutable Term spans.

Runs the real embedded internal/sidecar/tunits.py subprocess over stdin/stdout JSON lines.
"""

import json
import subprocess
import sys
from pathlib import Path

import pytest

TUNITS = Path(__file__).resolve().parents[2] / "internal" / "sidecar" / "tunits.py"


def start_sidecar():
    proc = subprocess.Popen(
        [sys.executable, str(TUNITS)],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    ready_line = proc.stdout.readline()
    assert ready_line, f"sidecar exited before ready; stderr={proc.stderr.read()!r}"
    return proc, json.loads(ready_line)


def stop_sidecar(proc):
    if proc.stdin:
        proc.stdin.close()
    proc.wait(timeout=15)


def test_ready_handshake_reports_spacy_and_gliner_capabilities():
    proc, ready = start_sidecar()
    try:
        assert ready.get("ready") is True
        assert ready.get("model") == "en_core_web_trf"

        caps = ready.get("capabilities")
        assert isinstance(caps, dict), f"expected capabilities dict in ready handshake, got {ready!r}"

        spacy_cap = caps.get("spacy")
        assert isinstance(spacy_cap, dict)
        assert spacy_cap.get("available") is True
        assert spacy_cap.get("model") == "en_core_web_trf"

        gliner_cap = caps.get("gliner")
        assert isinstance(gliner_cap, dict)
        assert isinstance(gliner_cap.get("available"), bool)
        if not gliner_cap["available"]:
            assert isinstance(gliner_cap.get("reason"), str) and gliner_cap["reason"].strip()
    finally:
        stop_sidecar(proc)


def test_immutable_spans_retokenize_without_shifting_character_offsets():
    sentence = "We manage ingress and egress daily."
    start = sentence.index("ingress and egress")
    end = start + len("ingress and egress")

    proc, ready = start_sidecar()
    try:
        assert ready.get("ready") is True
        req = {
            "id": 1,
            "sentences": [sentence],
            "immutable_spans": [[{"start": start, "end": end}]],
        }
        proc.stdin.write(json.dumps(req) + "\n")
        proc.stdin.flush()
        reply = json.loads(proc.stdout.readline())
        assert reply.get("id") == 1
        assert "error" not in reply, f"unexpected error: {reply!r}"

        results = reply["results"]
        assert len(results) == 1
        res = results[0]
        assert res["fragment"] is False
        assert len(res["t_units"]) == 1
        assert res["t_units"][0]["clauses"] == 1
        assert res["t_units"][0]["start"] == 0
        assert res["t_units"][0]["end"] == len(sentence)
    finally:
        stop_sidecar(proc)
def test_normalize_immutable_spans_guards_multiword_term_without_mutating_doc():
    sys.path.insert(0, str(TUNITS.parent))
    import tunits  # noqa: E402

    nlp = tunits.load_pipeline()
    sentence = "We manage ingress and egress daily."
    start = sentence.index("ingress and egress")
    end = start + len("ingress and egress")

    doc = nlp(sentence)
    before_tokens = [(tok.text, tok.idx) for tok in doc]
    assert hasattr(tunits, "normalize_immutable_spans"), "tunits.normalize_immutable_spans must exist"
    guarded = tunits.normalize_immutable_spans(doc, [{"start": start, "end": end}])

    assert guarded == [(start, end)]
    # Unmodified parse: tokens and character offsets are untouched.
    assert [(tok.text, tok.idx) for tok in doc] == before_tokens


def test_code_spans_mask_prevents_adjacent_code_entity_leak():
    sentence = "The CODEGateway service forwards traffic to Slack."
    code_start = sentence.index("CODE")
    code_end = code_start + len("CODE")

    proc, ready = start_sidecar()
    try:
        assert ready.get("ready") is True
        if not ready.get("capabilities", {}).get("gliner", {}).get("available"):
            pytest.skip("GLiNER model is not cached locally")
        req = {
            "id": 1,
            "sentences": [sentence],
            "immutable_spans": [[]],
            "code_spans": [[{"start": code_start, "end": code_end}]],
        }
        proc.stdin.write(json.dumps(req) + "\n")
        proc.stdin.flush()
        resp = json.loads(proc.stdout.readline())
        assert "error" not in resp, resp
        entities = resp["results"][0]["entities"]
        assert all(
            e["end"] <= code_start or e["start"] >= code_end for e in entities
        ), f"leaked entity overlapping CODE span: {entities}"
        assert any(e["normalized"] == "slack" for e in entities), entities
    finally:
        stop_sidecar(proc)
