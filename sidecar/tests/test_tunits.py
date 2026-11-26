"""Tests for the clause and T-unit rules in internal/sidecar/tunits.py.

The rules run on en_core_web_trf, so the tests are skipped only when that model
cannot be imported. The script is loaded by path because it is embedded in the Go
binary and is not an installed package.
"""

import importlib.util
import io
import json
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
SCRIPT = ROOT / "internal" / "sidecar" / "tunits.py"

try:
    import en_core_web_trf  # noqa: F401

    HAVE_MODEL = True
except ImportError:
    HAVE_MODEL = False

needs_model = pytest.mark.skipif(not HAVE_MODEL, reason="en_core_web_trf is not installed")


def load_script():
    spec = importlib.util.spec_from_file_location("tunits", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


@pytest.fixture(scope="module")
def tunits():
    return load_script()


@pytest.fixture(scope="module")
def nlp(tunits):
    return tunits.load_pipeline()


# The check list for the clause and T-unit rules: each Sentence with its expected
# T-unit clause counts, or None for a fragment.
CHECKS = [
    ("We tested the build and shipped it.", [1]),
    ("We tested the build, and the team shipped it.", [1, 1]),
    ("The cache was cold; latency doubled.", [1, 1]),
    ("Three retries, then failover", None),
    ("Run the tests before you merge.", [2]),
    ("We cache results because the database is slow.", [2]),
    ("The service that handles payments failed when the queue filled.", [3]),
    ("To reduce latency, we cache results.", [1]),
    ("The deploy failed, but the rollback worked, so nobody noticed.", [1, 1, 1]),
    ("If the queue fills, the service drops requests, and the client retries.", [2, 1]),
    ("We believe that the cache will help.", [2]),
    ("Engineers who write tests ship faster.", [2]),
    ("The service calls CODE when the queue fills.", [2]),
    ("The build was shipped after the tests had passed.", [2]),
    ("Redis", None),
    ("It works!", [1]),
    ("The team said the deploy was safe.", [2]),
    ("Check the logs and restart the service.", [1]),
]


# Cases for the joining and subordination rules. A clause before its head is a
# T-unit of its own only when a conjunction or a semicolon joins them.
RULE_CASES = [
    ('"It works," she said.', [2]),
    ("The cache is stale, we think.", [2]),
    ("The cache was cold; latency doubled.", [1, 1]),
    ("The deploy failed, but the rollback worked, so nobody noticed.", [1, 1, 1]),
    ("Because the disk was full.", None),
]


@needs_model
@pytest.mark.parametrize("sentence,expected", CHECKS + RULE_CASES, ids=[s for s, _ in CHECKS + RULE_CASES])
def test_clause_and_t_unit_counts(tunits, nlp, sentence, expected):
    result = tunits.parse(nlp, [sentence])[0]
    if expected is None:
        assert result["fragment"] is True
        assert result["t_units"] == []
        return
    assert result["fragment"] is False
    assert [t["clauses"] for t in result["t_units"]] == expected


@needs_model
@pytest.mark.parametrize("sentence", [s for s, _ in CHECKS + RULE_CASES])
def test_t_unit_spans_do_not_overlap(tunits, nlp, sentence):
    result = tunits.parse(nlp, [sentence])[0]
    spans = sorted((t["start"], t["end"]) for t in result["t_units"])
    for (_, end), (next_start, _) in zip(spans, spans[1:]):
        assert end <= next_start, f"overlapping spans {spans}"
    for start, end in spans:
        assert 0 <= start < end <= len(sentence)


@needs_model
def test_t_unit_offsets_slice_the_sentence(tunits, nlp):
    sentence = "We tested the build, and the team shipped it."
    result = tunits.parse(nlp, [sentence])[0]
    spans = [sentence[t["start"] : t["end"]] for t in result["t_units"]]
    assert spans == ["We tested the build, and", "the team shipped it."]


@needs_model
def test_one_result_per_sentence_in_order(tunits, nlp):
    sentences = ["It works!", "Redis", "Run the tests before you merge."]
    results = tunits.parse(nlp, sentences)
    assert len(results) == 3
    assert [r["fragment"] for r in results] == [False, True, False]


def run_protocol(tunits, nlp, lines):
    """Feeds request lines to the script's serve loop and returns the reply objects."""
    stdin = io.BytesIO("".join(line + "\n" for line in lines).encode("utf-8"))
    stdout = io.BytesIO()
    tunits.serve(stdin, stdout, nlp)
    return [json.loads(line) for line in stdout.getvalue().decode("utf-8").splitlines()]


@needs_model
def test_protocol_answers_each_request_and_survives_bad_input(tunits, nlp):
    replies = run_protocol(
        tunits,
        nlp,
        [
            '{"id": 1, "sentences": ["It works!"]}',
            "{not json",
            '{"id": 2, "sentences": [1]}',
            '{"id": 3, "sentences": ["Run the tests before you merge."]}',
        ]
    )
    assert [r["id"] for r in replies] == [1, None, None, 3]
    assert replies[0]["results"][0]["t_units"][0]["clauses"] == 1
    assert "error" in replies[1]
    assert "error" in replies[2]
    assert replies[3]["results"][0]["t_units"][0]["clauses"] == 2


@needs_model
def test_empty_batch_returns_no_results(tunits, nlp):
    replies = run_protocol(tunits, nlp, ['{"id": 7, "sentences": []}'])
    assert replies == [{"id": 7, "results": []}]
