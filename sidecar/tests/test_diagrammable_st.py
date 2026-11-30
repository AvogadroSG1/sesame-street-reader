"""Unit tests for Diagrammable Prose Density State-Transitions (ST) extraction in tunits.py."""

import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "internal" / "sidecar"))
import tunits  # noqa: E402


@pytest.fixture(scope="module")
def nlp():
    return tunits.load_pipeline()


def st_of(nlp, sentence, immutable_spans=(), code_spans=None):
    res = tunits.analyse(
        nlp(sentence),
        immutable_spans=immutable_spans,
        code_spans=code_spans,
    )
    assert "state_transitions" in res
    return res["state_transitions"]


def span_text(sentence, span):
    return sentence[span["start"] : span["end"]]


def code_spans_for_placeholders(sentence):
    spans = []
    pos = 0
    while True:
        idx = sentence.find("CODE", pos)
        if idx < 0:
            break
        spans.append({"start": idx, "end": idx + 4})
        pos = idx + 4
    return spans


def test_from_to_code_spans_and_verbs(nlp):
    s1 = "The breaker transitions from CODE to CODE."
    st1 = st_of(nlp, s1, code_spans=code_spans_for_placeholders(s1))
    assert st1 == {
        "from_to": [{"from": {"start": 29, "end": 33}, "to": {"start": 37, "end": 41}}],
        "to_state": [],
        "ears_while": [],
        "lifecycle_ops": [],
    }

    s2 = "After cooldown, it moves from CODE to CODE."
    st2 = st_of(nlp, s2, code_spans=code_spans_for_placeholders(s2))
    assert len(st2["from_to"]) == 1
    assert span_text(s2, st2["from_to"][0]["from"]) == "CODE"
    assert span_text(s2, st2["from_to"][0]["to"]) == "CODE"
    assert st2["to_state"] == []
    assert st2["lifecycle_ops"] == []

    s3 = "After probing, it returns from CODE to CODE."
    st3 = st_of(nlp, s3, code_spans=code_spans_for_placeholders(s3))
    assert len(st3["from_to"]) == 1
    assert st3["to_state"] == []


def test_from_to_attached_to_dobj_and_chained_verbs(nlp):
    sentence = (
        "If metrics stay healthy, the controller promotes the release from CODE to CODE "
        "and then advances it from CODE to CODE."
    )
    st = st_of(nlp, sentence, code_spans=code_spans_for_placeholders(sentence))
    assert len(st["from_to"]) == 2
    assert st["to_state"] == []
    assert st["lifecycle_ops"] == []


def test_from_to_uppercase_hyphenated_and_state_noun_wrappers(nlp):
    s1 = "Traffic shifts from US-EAST to EU-WEST."
    st1 = st_of(nlp, s1, code_spans=[])
    assert len(st1["from_to"]) == 1
    assert span_text(s1, st1["from_to"][0]["from"]) == "US-EAST"
    assert span_text(s1, st1["from_to"][0]["to"]) == "EU-WEST"

    s2 = "The circuit transitions from the CLOSED state to the OPEN state."
    st2 = st_of(nlp, s2, code_spans=[])
    assert len(st2["from_to"]) == 1
    assert span_text(s2, st2["from_to"][0]["from"]) == "CLOSED"
    assert span_text(s2, st2["from_to"][0]["to"]) == "OPEN"

    s3 = "The breaker transitions from idle to active."
    st3 = st_of(nlp, s3, code_spans=[])
    assert len(st3["from_to"]) == 1
    assert span_text(s3, st3["from_to"][0]["from"]) == "idle"
    assert span_text(s3, st3["from_to"][0]["to"]) == "active"


def test_excludes_numeric_and_non_state_verb_from_to(nlp):
    for sentence in (
        "Latency dropped from 10ms to 200ms while replicas scaled from 3 to 5 instances.",
        "Median latency dropped from 200ms to 50ms after enabling connection pooling.",
        "The cluster scales from 2 to 16 nodes and handles from 500 to 4,000 requests per second.",
        "Retention moves from 7 days to 30 days.",
        "The timeout changes from 10ms to 200ms.",
        "Prices moved from $10 to $20.",
        "The service transitions from v1.0 to v2.0.",
        "It moves from two to five minutes.",
        "API Gateway triggered a retry storm from Edge Proxy to Auth Service.",
    ):
        st = st_of(nlp, sentence, code_spans=[])
        assert st == {
            "from_to": [],
            "to_state": [],
            "ears_while": [],
            "lifecycle_ops": [],
        }, (sentence, st)


def test_to_state_uppercase_code_span_and_infinitive_open(nlp):
    s1 = "The node transitions into HALF_OPEN."
    st1 = st_of(nlp, s1, code_spans=[])
    assert len(st1["to_state"]) == 1
    assert span_text(s1, st1["to_state"][0]["to"]) == "HALF_OPEN"
    assert st1["lifecycle_ops"] == []

    s2 = "Otherwise it returns to CODE."
    st2 = st_of(nlp, s2, code_spans=code_spans_for_placeholders(s2))
    assert len(st2["to_state"]) == 1
    assert span_text(s2, st2["to_state"][0]["to"]) == "CODE"

    s3 = "On timeout, the gateway trips the circuit to OPEN."
    st3 = st_of(nlp, s3, code_spans=[])
    assert len(st3["to_state"]) == 1
    assert span_text(s3, st3["to_state"][0]["to"]) == "OPEN"
    assert st3["lifecycle_ops"] == []

    s4 = "The breaker resets to CLOSED."
    st4 = st_of(nlp, s4, code_spans=[])
    assert len(st4["to_state"]) == 1
    assert span_text(s4, st4["to_state"][0]["to"]) == "CLOSED"
    assert st4["lifecycle_ops"] == []


def test_to_state_excludes_fall_back_and_transitive_return(nlp):
    s1 = "If Redis times out, fall back to CODE."
    st1 = st_of(nlp, s1, code_spans=code_spans_for_placeholders(s1))
    assert st1["to_state"] == []

    s2 = "Auth Service returns signed claims to API."
    st2 = st_of(nlp, s2, code_spans=[])
    assert st2["to_state"] == []


def test_ears_while_state_guards_and_temporal_exclusions(nlp):
    s1 = "While the release is in CODE, the controller promotes from CODE to CODE."
    st1 = st_of(nlp, s1, code_spans=code_spans_for_placeholders(s1))
    assert len(st1["ears_while"]) == 1
    assert st1["ears_while"][0] == {"state": {"start": 24, "end": 28}}
    assert len(st1["from_to"]) == 1
    assert st1["lifecycle_ops"] == []

    s2 = "While in CODE, reject incoming traffic."
    st2 = st_of(nlp, s2, code_spans=code_spans_for_placeholders(s2))
    assert len(st2["ears_while"]) == 1
    assert span_text(s2, st2["ears_while"][0]["state"]) == "CODE"

    s3 = "While the circuit is OPEN, callers fail fast."
    st3 = st_of(nlp, s3, code_spans=[])
    assert len(st3["ears_while"]) == 1
    assert span_text(s3, st3["ears_while"][0]["state"]) == "OPEN"

    s4 = "While the service runs in DEGRADED mode, disable writes."
    st4 = st_of(nlp, s4, code_spans=[])
    assert len(st4["ears_while"]) == 1
    assert span_text(s4, st4["ears_while"][0]["state"]) == "DEGRADED"

    for non_ears in (
        "While Python provides faster prototyping, Go compiles fast.",
        "Latency dropped from 10ms to 200ms while replicas scaled from 3 to 5 instances.",
        "While cross-cloud egress stays low, regional brokers handle traffic.",
    ):
        st = st_of(nlp, non_ears, code_spans=[])
        assert st["ears_while"] == [], (non_ears, st)


def test_lifecycle_ops_require_state_token_and_ignore_ui_instructions(nlp):
    s1 = "Every batch job enters CODE on submission."
    st1 = st_of(nlp, s1, code_spans=code_spans_for_placeholders(s1))
    assert len(st1["lifecycle_ops"]) == 1
    assert span_text(s1, st1["lifecycle_ops"][0]["state"]) == "CODE"

    s2 = "The worker enters DRAINING before shutdown."
    st2 = st_of(nlp, s2, code_spans=[])
    assert len(st2["lifecycle_ops"]) == 1
    assert span_text(s2, st2["lifecycle_ops"][0]["state"]) == "DRAINING"

    s3 = "The controller resets CODE and exits RECOVERY."
    st3 = st_of(nlp, s3, code_spans=code_spans_for_placeholders(s3))
    assert len(st3["lifecycle_ops"]) == 2
    assert span_text(s3, st3["lifecycle_ops"][0]["state"]) == "CODE"
    assert span_text(s3, st3["lifecycle_ops"][1]["state"]) == "RECOVERY"

    for ui_sentence in (
        "Open the login page and enter your password.",
        "If you forgot it, reset your token from the settings menu.",
        "Move the backup key into your vault and exit the wizard.",
        "If upstream latency exceeds 500ms, trip the circuit breaker.",
    ):
        st = st_of(nlp, ui_sentence, code_spans=[])
        assert st == {
            "from_to": [],
            "to_state": [],
            "ears_while": [],
            "lifecycle_ops": [],
        }, (ui_sentence, st)


def test_empty_sentence_returns_empty_state_transitions(nlp):
    assert st_of(nlp, "", code_spans=[]) == {
        "from_to": [],
        "to_state": [],
        "ears_while": [],
        "lifecycle_ops": [],
    }


def test_coordinated_from_to_pairs(nlp):
    s = "The breaker switches from CLOSED to OPEN and from OPEN to CLOSED."
    st = st_of(nlp, s, code_spans=[])
    assert len(st["from_to"]) == 2
    assert span_text(s, st["from_to"][0]["from"]) == "CLOSED"
    assert span_text(s, st["from_to"][0]["to"]) == "OPEN"
    assert span_text(s, st["from_to"][1]["from"]) == "OPEN"
    assert span_text(s, st["from_to"][1]["to"]) == "CLOSED"


def test_bare_ears_while_state_guard(nlp):
    s = "While OPEN, reject new calls."
    st = st_of(nlp, s, code_spans=[])
    assert len(st["ears_while"]) == 1
    assert span_text(s, st["ears_while"][0]["state"]) == "OPEN"


def test_unformatted_open_as_lifecycle_target(nlp):
    s = "The breaker enters OPEN."
    st = st_of(nlp, s, code_spans=[])
    assert len(st["lifecycle_ops"]) == 1
    assert span_text(s, st["lifecycle_ops"][0]["state"]) == "OPEN"


def test_lifecycle_ops_rejects_possessive_ui_objects(nlp):
    for s in ("Enter your CODE.", "Reset your CODE."):
        st = st_of(nlp, s, code_spans=code_spans_for_placeholders(s))
        assert st["lifecycle_ops"] == [], (s, st)


def test_from_to_expands_leading_code_span_modifier(nlp):
    s = "The timeout moves from CODE milliseconds to CODE seconds."
    st = st_of(nlp, s, code_spans=code_spans_for_placeholders(s))
    assert len(st["from_to"]) == 1
    assert span_text(s, st["from_to"][0]["from"]) == "CODE milliseconds"
    assert span_text(s, st["from_to"][0]["to"]) == "CODE seconds"


def test_coordinated_from_to_with_back_to(nlp):
    s = "The breaker switches from CLOSED to OPEN, and from OPEN back to CLOSED."
    st = st_of(nlp, s, code_spans=[])
    assert len(st["from_to"]) == 2
    assert span_text(s, st["from_to"][0]["from"]) == "CLOSED"
    assert span_text(s, st["from_to"][0]["to"]) == "OPEN"
    assert span_text(s, st["from_to"][1]["from"]) == "OPEN"
    assert span_text(s, st["from_to"][1]["to"]) == "CLOSED"


def test_lifecycle_ops_marks_exit_verb(nlp):
    s = "The breaker enters OPEN. It exits OPEN."
    st = st_of(nlp, s, code_spans=[])
    assert len(st["lifecycle_ops"]) == 2
    assert "exit" not in st["lifecycle_ops"][0]
    assert st["lifecycle_ops"][1].get("exit") is True


def test_excludes_spatial_determiner_moves_from_state_transitions(nlp):
    for s in [
        "Move the backup key from the drawer to the vault.",
        "Move the security card from the desk to the cabinet.",
    ]:
        st = st_of(nlp, s, code_spans=[])
        assert st == {"from_to": [], "to_state": [], "ears_while": [], "lifecycle_ops": []}
    st_state = st_of(nlp, "The breaker moves from closed to open.", code_spans=[])
    assert len(st_state["from_to"]) == 1
