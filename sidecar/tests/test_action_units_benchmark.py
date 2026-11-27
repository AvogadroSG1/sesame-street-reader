"""Contract test for the checked-in 40-sentence Action Unit benchmark."""

import importlib.util
import json
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
SCRIPT = ROOT / "internal" / "sidecar" / "tunits.py"
BENCHMARK_PATH = ROOT / "testdata" / "action_units_benchmark.json"

try:
    import en_core_web_trf  # noqa: F401

    HAVE_MODEL = True
except ImportError:
    HAVE_MODEL = False

needs_model = pytest.mark.skipif(not HAVE_MODEL, reason="en_core_web_trf is not installed")


@pytest.fixture(scope="module")
def tunits_and_nlp():
    spec = importlib.util.spec_from_file_location("tunits", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module, module.load_pipeline()


@needs_model
def test_action_units_benchmark_exists_and_meets_accuracy_floor(tunits_and_nlp):
    tunits, nlp = tunits_and_nlp
    assert BENCHMARK_PATH.is_file(), f"missing benchmark fixture: {BENCHMARK_PATH}"
    data = json.loads(BENCHMARK_PATH.read_text(encoding="utf-8"))
    cases = data["cases"]
    assert len(cases) == 40, f"expected 40 benchmark sentences, got {len(cases)}"
    assert len({entry["id"] for entry in cases}) == 40, "benchmark case IDs must be unique"
    assert len({entry["sentence"] for entry in cases}) == 40, (
        "benchmark must contain 40 distinct sentences"
    )

    known_limit_ids = {entry["id"] for entry in cases if entry.get("known_limit", False)}
    assert known_limit_ids == {"au-04", "au-39", "au-40"}, (
        f"unexpected known_limit set: {sorted(known_limit_ids)}"
    )

    exact_matches = 0
    unexpected_mismatches = []
    for entry in cases:
        sentence = entry["sentence"]
        expected = entry["expected"]
        known_limit = entry.get("known_limit", False)
        actual = tunits.count_action_units(nlp(sentence))
        if actual == expected:
            exact_matches += 1
        elif known_limit:
            observed_limit = entry["observed_limit"]
            if actual != observed_limit:
                unexpected_mismatches.append(
                    (entry["id"], sentence, f"{expected} or {observed_limit}", actual)
                )
        else:
            unexpected_mismatches.append((entry["id"], sentence, expected, actual))

    assert not unexpected_mismatches, (
        f"unexpected Action Unit mismatches: {unexpected_mismatches}"
    )
    assert exact_matches >= 37, (
        f"benchmark accuracy {exact_matches}/{len(cases)} fell below 37/40 floor"
    )
