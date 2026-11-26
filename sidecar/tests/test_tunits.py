"""Tests for the clause and T-unit rules in internal/sidecar/tunits.py.

The rules run on en_core_web_trf, so the tests are skipped only when that model
cannot be imported. The script is loaded by path because it is embedded in the Go
binary and is not an installed package.
"""

import importlib.util
import io
import json
import threading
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
    ("Don't restart the service.", [1]),
    ("Do not delete the logs.", [1]),
    ("Please do not merge yet.", [1]),
    ("To restart the service.", None),
    # A modal in that position is not do-support, so it is not an imperative.
    ("Must restart the service.", None),
    # Only "do" supports an imperative. "Did" and "does" leave a fragment.
    ("Did restart the service.", None),
    ("Did not restart.", None),
    ("Does not restart the service.", None),
]


# Cases for the joining and subordination rules. A clause before its head is a
# T-unit of its own only when a conjunction or a semicolon joins them.
RULE_CASES = [
    ('"It works," she said.', [2]),
    ("The cache is stale, we think.", [2]),
    ("The cache was cold; latency doubled.", [1, 1]),
    ("The deploy failed, but the rollback worked, so nobody noticed.", [1, 1, 1]),
    ("Because the disk was full.", None),
    # The subordinate clause is a root with a mark child, so it is not a head. Its
    # clause has no T-unit head above it and is not counted.
    ("Because the truck broke down on Fifth St. We sent a replacement.", [1]),
    # Two roots that each give a T-unit.
    ("The build passed. We shipped it.", [1, 1]),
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


def run_with_limit(fn, seconds):
    """Runs fn in a daemon thread and returns its result. The test fails, rather
    than hangs, when fn has not finished within seconds."""
    outcome = {}

    def target():
        try:
            outcome["value"] = fn()
        except BaseException as err:  # re-raised in the test's thread below
            outcome["error"] = err

    thread = threading.Thread(target=target, daemon=True)
    thread.start()
    thread.join(seconds)
    if thread.is_alive():
        pytest.fail(f"the analysis did not finish within {seconds} seconds")
    if "error" in outcome:
        raise outcome["error"]
    return outcome["value"]


@needs_model
def test_subordinate_root_beside_a_main_clause_returns_and_is_one_t_unit(tunits, nlp):
    # spaCy finds two roots here. The first is "broke", a finite clause with a mark
    # child, which is not a head. The walk up from its clause used to loop forever.
    sentence = "Because the truck broke down on Fifth St. We sent a replacement."
    doc = nlp(sentence)
    result = run_with_limit(lambda: tunits.analyse(doc), seconds=5)
    assert result["fragment"] is False
    assert [t["clauses"] for t in result["t_units"]] == [1]
    t_unit = result["t_units"][0]
    assert sentence[t_unit["start"] : t_unit["end"]] == "We sent a replacement."


@needs_model
def test_sentence_with_two_valid_roots_gives_two_t_units(tunits, nlp):
    sentence = "The build passed. We shipped it."
    doc = nlp(sentence)
    result = run_with_limit(lambda: tunits.analyse(doc), seconds=5)
    assert result["fragment"] is False
    spans = [sentence[t["start"] : t["end"]] for t in result["t_units"]]
    assert spans == ["The build passed.", "We shipped it."]
    assert [t["clauses"] for t in result["t_units"]] == [1, 1]


@needs_model
@pytest.mark.parametrize("sentence", [s for s, _ in CHECKS + RULE_CASES])
def test_every_analysis_finishes_quickly(tunits, nlp, sentence):
    # The parse is not timed. Only the analysis of the parsed Sentence is limited.
    doc = nlp(sentence)
    run_with_limit(lambda: tunits.analyse(doc), seconds=5)


@needs_model
def test_nearest_head_stops_at_a_root_that_is_not_a_head(tunits, nlp):
    doc = nlp("Because the truck broke down on Fifth St. We sent a replacement.")
    heads = {t.i for t in tunits.t_unit_heads(doc)}
    broke = next(t for t in doc if t.text == "broke")
    assert broke.i not in heads
    assert tunits.nearest_head(broke, heads) is None


@needs_model
def test_nearest_head_gives_up_on_a_cycle_that_reaches_no_root(tunits, nlp):
    # Tokens 0 and 1 are each other's head, and token 2 is a root that is a head.
    # No walk from token 0 reaches a root, so the walk must end with None.
    from spacy.tokens import Doc

    doc = Doc(nlp.vocab, words=["a", "b", "c"], heads=[1, 0, 2], deps=["dep"] * 3)
    assert tunits.nearest_head(doc[0], {2}) is None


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


@needs_model
def test_normalize_immutable_spans_keeps_exact_ranges_without_mutating_doc(tunits, nlp):
    sentence = "Ph.D. and Plan B. daily text"
    ph_d_start = sentence.index("Ph.D")
    plan_b_start = sentence.index("Plan B")
    daily_start = sentence.index("daily")
    doc = nlp(sentence)
    tokens_before = [(token.text, token.idx) for token in doc]

    normalized = tunits.normalize_immutable_spans(
        doc,
        [
            {"start": plan_b_start, "end": plan_b_start + len("Plan B")},
            {"start": -1, "end": 2},
            {"start": ph_d_start, "end": ph_d_start + len("Ph.D")},
            {"start": ph_d_start, "end": ph_d_start},
            {"start": daily_start, "end": len(sentence)},
            {"start": daily_start, "end": daily_start + len("daily")},
            {"start": 0, "end": len(sentence) + 1},
        ],
    )

    assert normalized == [
        (ph_d_start, ph_d_start + len("Ph.D")),
        (plan_b_start, plan_b_start + len("Plan B")),
        (daily_start, len(sentence)),
    ]
    assert [(token.text, token.idx) for token in doc] == tokens_before
    assert any(tunits.immutable_span_for_token(token, normalized) == normalized[0] for token in doc)


@needs_model
def test_parse_preserves_t_unit_analysis_with_immutable_spans(tunits, nlp):
    sentence = "We do not delete the logs."
    result = tunits.parse(nlp, [sentence], [[{"start": 3, "end": 16}]])[0]

    assert result["fragment"] is False
    assert result["t_units"] == [{"clauses": 1, "start": 0, "end": 26}]
    assert result["action_units"] == 0

def test_main_reports_unavailable_capabilities_when_pipeline_load_fails(tunits, monkeypatch):
    def fail_load():
        raise RuntimeError("spaCy model unavailable")

    stdout = io.TextIOWrapper(io.BytesIO(), encoding="utf-8")
    monkeypatch.setattr(tunits.sys, "stdout", stdout)
    monkeypatch.setattr(tunits.sys, "stderr", io.StringIO())
    monkeypatch.setattr(tunits, "load_pipeline", fail_load)

    with pytest.raises(SystemExit) as error:
        tunits.main()

    assert error.value.code == 1
    handshake = json.loads(stdout.buffer.getvalue())
    assert handshake["ready"] is False
    assert handshake["error"] == "spaCy model unavailable"
    assert handshake["capabilities"]["spacy"]["available"] is False
    assert handshake["capabilities"]["spacy"]["model"] == tunits.MODEL
    assert handshake["capabilities"]["spacy"]["reason"] == "spaCy model unavailable"
    assert handshake["capabilities"]["gliner"]["available"] is False


@needs_model
def test_protocol_rejects_malformed_immutable_spans(tunits, nlp):
    replies = run_protocol(
        tunits,
        nlp,
        [
            '{"id": 1, "sentences": ["It works."], "immutable_spans": []}',
            '{"id": 2, "sentences": ["It works."], "immutable_spans": [[{"start": "0", "end": 2}]]}',
        ],
    )
    assert [reply["id"] for reply in replies] == [None, None]
    assert all("malformed request" in reply["error"] for reply in replies)


@needs_model
def test_parse_defaults_to_empty_immutable_spans(tunits, nlp):
    sentence = "We tested the build, and the team shipped it."
    assert tunits.parse(nlp, [sentence]) == tunits.parse(nlp, [sentence], [[]])


@needs_model
def test_parse_forwards_normalized_immutable_spans_to_analyse(tunits, nlp, monkeypatch):
    seen = []
    real_analyse = tunits.analyse

    def spy_analyse(doc, immutable_spans=()):
        seen.append(list(immutable_spans))
        return real_analyse(doc, immutable_spans=immutable_spans)

    monkeypatch.setattr(tunits, "analyse", spy_analyse)
    sentences = ["We hire Ph.D.", "We need Plan B."]
    spans = [[{"start": 8, "end": 12}], [{"start": 8, "end": 14}]]
    results = tunits.parse(nlp, sentences, spans)
    assert len(results) == 2
    assert seen == [[(8, 12)], [(8, 14)]]

@needs_model
@pytest.mark.parametrize(
    "sentence, expected",
    [
        ("Restart the worker.", 1),
        ("Restart the worker and clear the cache.", 2),
        ("Validate input, persist the event, and emit a metric.", 3),
        ("The service must verify signatures.", 1),
        ("The client shall refresh the token.", 1),
        ("Retries should be bounded.", 1),
        ("The service requires clients to retry.", 2),
        ("Engineers are expected to review changes.", 1),
        ("Tokens are needed to expire.", 1),
        ("Tokens are required to expire.", 1),
        ("The router is a Go binary.", 0),
        ("There are three regions.", 0),
        ("The required field is present.", 0),
        ("The expected value is stable.", 0),
        ("The handler must be idempotent.", 1),
        ("Retries should be bounded.", 1),
        ("The service validates inputs and records failures.", 2),
        ("The service must verify signatures and emit alerts.", 2),
        ("The service attempts to restart workers.", 2),
        ("The service asks the caller to retry.", 2),
        ("Redis", 0),
    ],
    ids=[
        "imperative",
        "coordinated-imperatives",
        "three-imperatives",
        "must-modal",
        "shall-modal",
        "should-modal",
        "active-obligation-with-complement",
        "expected-obligation",
        "needed-obligation",
        "passive-required-obligation",
        "bare-copular",
        "existential",
        "required-attributive-not-obligation",
        "expected-attributive-not-obligation",
        "modal-copular-must",
        "modal-copular-should",
        "active-finite-conjunction",
        "modal-coordinated-verbs",
        "action-xcomp",
        "obligation-xcomp",
        "fragment",
    ],
)
def test_count_action_units(tunits, nlp, sentence, expected):
    doc = nlp(sentence)
    assert tunits.count_action_units(doc) == expected
    assert tunits.analyse(doc)["action_units"] == expected


@needs_model
def test_immutable_term_suppresses_actions_inside_its_span(tunits, nlp):
    sentence = "We manage build and deploy daily."
    start = sentence.index("build and deploy")
    doc = nlp(sentence)
    spans = [(start, start + len("build and deploy"))]

    assert tunits.count_action_units(doc, spans) == 1


@needs_model
def test_action_units_are_returned_for_fragments(tunits, nlp):
    result = tunits.analyse(nlp("Redis"))

    assert result == {"fragment": True, "t_units": [], "action_units": 0}


@needs_model
def test_parse_returns_action_units_with_t_unit_results(tunits, nlp):
    sentence = "Validate input and persist the event."

    result = tunits.parse(nlp, [sentence])[0]

    assert result["fragment"] is False

    assert result["action_units"] == 2


@needs_model
@pytest.mark.parametrize(
    "sentence,spans,expected",
    [
        ("The service stores logs and database credentials.", [], 1),
        ("The policy has required operators to rotate keys.", [], 2),
        ("The policy requires operators to rotate keys and verify signatures.", [], 3),
        ("The value was stored by the service.", [], 0),
        ("The Must Service is a Go binary.", [{"start": 4, "end": 16}], 0),
        ("The service logs errors and is a Go binary.", [], 1),
        ("The service must store logs and database credentials.", [], 1),
        ("The worker starts and is monitored by the supervisor.", [], 1),
        ("Operators are required to rotate keys and verify signatures.", [], 2),
        ("The handler must start and be idempotent.", [], 2),
        ("The handler must be idempotent and start on boot.", [], 2),
        ("Tokens are required to expire.", [{"start": 11, "end": 19}], 1),
    ],
)
def test_count_action_units_review_regressions(tunits, nlp, sentence, spans, expected):
    doc = nlp(sentence)
    guarded = tunits.normalize_immutable_spans(doc, spans)
    assert tunits.count_action_units(doc, guarded) == expected


@needs_model
@pytest.mark.xfail(
    strict=True,
    reason="en_core_web_trf parses noun-verb homograph 'log' as compound noun of 'failures'",
)
def test_count_action_units_documented_homograph_limit(tunits, nlp):
    doc = nlp("The service must verify signatures and log failures.")
    assert tunits.count_action_units(doc) == 2
