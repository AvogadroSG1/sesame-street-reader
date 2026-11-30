"""Unit tests for Diagrammable Prose Density Control-Flow (CF) extraction in tunits.py."""

import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "internal" / "sidecar"))
import tunits  # noqa: E402


@pytest.fixture(scope="module")
def nlp():
    return tunits.load_pipeline()


def cf_of(nlp, sentence, immutable_spans=(), code_spans=None):
    res = tunits.analyse(
        nlp(sentence),
        immutable_spans=immutable_spans,
        code_spans=code_spans,
    )
    assert "control_flow" in res
    return res["control_flow"]


def test_bdd_hand_derived_sentences(nlp):
    assert cf_of(
        nlp,
        "If the request fails, retry up to three times; otherwise, redirect to login.",
    ) == {
        "cond_clauses": 1,
        "when_clauses": 0,
        "max_cond_depth": 1,
        "else_branches": 1,
        "retry_loops": 1,
        "parallel_ops": 0,
    }
    assert cf_of(
        nlp,
        "When orders arrive, dispatch jobs in parallel.",
    ) == {
        "cond_clauses": 0,
        "when_clauses": 1,
        "max_cond_depth": 1,
        "else_branches": 0,
        "retry_loops": 0,
        "parallel_ops": 1,
    }

def test_nested_conditional_and_compound_boolean_guard(nlp):
    cf = cf_of(
        nlp,
        "If the access token is expired and the session is still active, refresh it unless the revocation flag is set, in which case return 401 and clear the cookie.",
    )
    assert cf["cond_clauses"] == 2
    assert cf["max_cond_depth"] == 2
    assert cf["else_branches"] == 1
    assert cf["retry_loops"] == 0
    assert cf["parallel_ops"] == 0


def test_retry_backoff_until_and_otherwise(nlp):
    cf = cf_of(
        nlp,
        "If the refresh request fails with a 5xx error, retry up to 3 times with exponential backoff until a response succeeds; otherwise, redirect the browser to login.",
    )
    assert cf["cond_clauses"] == 1
    assert cf["max_cond_depth"] == 1
    assert cf["else_branches"] == 1
    assert cf["retry_loops"] == 1
    assert cf["parallel_ops"] == 0

def test_repeat_until_and_poll_until_do_not_double_count(nlp):
    cf_repeat = cf_of(nlp, "Repeat until the queue drains.")
    assert cf_repeat["retry_loops"] == 1
    cf_poll = cf_of(nlp, "Poll until the job completes.")
    assert cf_poll["retry_loops"] == 1


def test_parallel_fork_join_and_fan_out(nlp):
    cf = cf_of(
        nlp,
        "When an order event arrives, the dispatcher fans out delivery jobs in parallel to both sinks.",
    )
    assert cf["cond_clauses"] == 0
    assert cf["when_clauses"] == 1
    assert cf["parallel_ops"] == 2
    assert cf_of(nlp, "Run both validations concurrently and await all results.")["parallel_ops"] == 2

def test_fallback_cues_and_else_indefinite_exclusion(nlp):
    assert cf_of(nlp, "If Redis times out, fall back to Postgres.")["else_branches"] == 1
    assert cf_of(nlp, "If no region is configured, default to us-east-1.")["else_branches"] == 1
    assert cf_of(nlp, "Nothing else changes during startup.")["else_branches"] == 0


def test_excludes_interrogative_complements(nlp):
    for sentence in (
        "Operators should check if the cache contains warm entries before shifting traffic.",
        "The startup probe verifies whether TLS certificates are readable and asks if the primary database responds.",
        "We know when orders arrive.",
    ):
        cf = cf_of(nlp, sentence)
        assert cf["cond_clauses"] == 0, (sentence, cf)
        assert cf["max_cond_depth"] == 0, (sentence, cf)


def test_excludes_second_person_hedging_and_elliptical_hedges(nlp):
    for sentence in (
        "If you want to learn more, read ADR 0002.",
        "If you prefer, run the binary directly.",
        "If you need help, open an issue.",
        "You can pass custom vocabulary files if needed, and enable verbose logging if helpful during debugging.",
    ):
        cf = cf_of(nlp, sentence)
        assert cf["cond_clauses"] == 0, (sentence, cf)
        assert cf["max_cond_depth"] == 0, (sentence, cf)


def test_excludes_flat_stateless_attribute_rules(nlp):
    for sentence in (
        "If tier is Free, limit is 100.",
        "If tier is Pro, limit is 1000.",
        "If the plan is Free, the rate limit is 100 requests per minute and retention is 7 days.",
    ):
        cf = cf_of(nlp, sentence)
        assert cf == {
            "cond_clauses": 0,
            "when_clauses": 0,
            "max_cond_depth": 0,
            "else_branches": 0,
            "retry_loops": 0,
            "parallel_ops": 0,
        }, (sentence, cf)

def test_excludes_config_nouns_and_temporal_until(nlp):
    assert cf_of(nlp, "Max retries: 3.")["retry_loops"] == 0
    assert cf_of(nlp, "Initial backoff: 100ms.")["retry_loops"] == 0
    assert cf_of(nlp, "Support continues until 2027.")["retry_loops"] == 0
    assert cf_of(nlp, "Postgres provides concurrent writes.")["parallel_ops"] == 0


def test_empty_sentence_returns_zero_control_flow(nlp):
    assert cf_of(nlp, "") == {
        "cond_clauses": 0,
        "when_clauses": 0,
        "max_cond_depth": 0,
        "else_branches": 0,
        "retry_loops": 0,
        "parallel_ops": 0,
    }

def test_excludes_negated_interrogatives_from_if_not_fallback(nlp):
    cf = cf_of(nlp, "Check if not all tests passed, then ask if not all reports arrived.")
    assert cf == {
        "cond_clauses": 0,
        "when_clauses": 0,
        "max_cond_depth": 0,
        "else_branches": 0,
        "retry_loops": 0,
        "parallel_ops": 0,
    }
    elliptical = cf_of(nlp, "If the cache misses, query Postgres; if not, return the cached value.")
    assert elliptical["cond_clauses"] == 1
    assert elliptical["else_branches"] == 1


def test_excludes_fallback_markers_on_stateless_attribute_quota_rules(nlp):
    cf = cf_of(
        nlp,
        "If tier is Free, the limit is 100; else if tier is Pro, the limit is 1000; otherwise, the limit is 10000.",
    )
    assert cf == {
        "cond_clauses": 0,
        "when_clauses": 0,
        "max_cond_depth": 0,
        "else_branches": 0,
        "retry_loops": 0,
        "parallel_ops": 0,
    }

def test_join_requires_parallel_or_sync_context(nlp):
    assert cf_of(nlp, "Join the workspace, then join the mailing list.")["parallel_ops"] == 0
    assert cf_of(nlp, "Join the team before onboarding.")["parallel_ops"] == 0
    assert cf_of(nlp, "Fork two workers and join their results.")["parallel_ops"] == 2
    assert cf_of(nlp, "Join all worker threads before returning.")["parallel_ops"] == 1


def test_preserves_imperative_copular_consequence(nlp):
    cf = cf_of(nlp, "If the primary is down, be on standby; otherwise, deploy as planned.")
    assert cf["cond_clauses"] == 1
    assert cf["max_cond_depth"] == 1
    assert cf["else_branches"] == 1


def test_pr_review_loop_collapsing_bare_until_and_otherwise_defaults(nlp):
    # Single loop with retry + backoff + until collapses to 1 retry_loops unit.
    cf_loop = cf_of(nlp, "The client retries with exponential backoff until the server responds.")
    assert cf_loop["retry_loops"] == 1
    # Bare until without iterative verb does not count as a loop.
    assert cf_of(nlp, "Do not merge until CI passes.")["retry_loops"] == 0
    assert cf_of(nlp, "Keep the branch open until the reviewer approves.")["retry_loops"] == 0
    # Spec §3.2 noise example: flag option rule + otherwise defaults to scalar -> 0.
    cf_flag = cf_of(nlp, "If you pass CODE, the output is JSON; otherwise it defaults to text.", code_spans=[{"start": 12, "end": 16}])
    assert cf_flag["cond_clauses"] == 0
    assert cf_flag["else_branches"] == 0
    # Operational otherwise + fall back to in one clause counts once, not twice.
    cf_fb = cf_of(nlp, "If Redis times out, return stale data; otherwise fall back to Postgres.")
    assert cf_fb["else_branches"] == 1
    # Sequential temporal when emits when_clauses (not cond_clauses).
    cf_when = cf_of(nlp, "When the build finishes, the artifacts are uploaded.")
    assert cf_when["cond_clauses"] == 0
    assert cf_when["when_clauses"] == 1

def test_excludes_elided_quota_otherwise_value(nlp):
    cf = cf_of(nlp, "If tier is Free, limit is 100; otherwise 1000.")
    assert cf["else_branches"] == 0


def test_excludes_membership_join_even_with_unrelated_parallel_clause(nlp):
    cf = cf_of(nlp, "The stages run concurrently, but users must join the mailing list first.")
    assert cf["parallel_ops"] == 1  # only 'concurrently', not 'join the mailing list'
    cf2 = cf_of(nlp, "Join the existing support thread and retry the upload.")
    assert cf2["parallel_ops"] == 0
    assert cf2["retry_loops"] == 1


def test_preserves_explicit_subject_directive_copula_and_real_fallback_branch(nlp):
    cf = cf_of(nlp, "If the primary is down, everybody be on standby; otherwise, deploy.")
    assert cf["cond_clauses"] == 1
    assert cf["else_branches"] == 1
    cf2 = cf_of(nlp, "If Redis is down, the fallback is Postgres; otherwise serve stale data.")
    assert cf2["else_branches"] == 1
    cf3 = cf_of(nlp, "If Redis is down, status is degraded; otherwise page on-call.")
    assert cf3["else_branches"] == 1


def test_excludes_numeric_config_defaults_from_default_to_fallback(nlp):
    assert cf_of(nlp, "The timeout defaults to 30 seconds.")["else_branches"] == 0
    assert cf_of(nlp, "The page size defaults to 100 rows.")["else_branches"] == 0
    assert cf_of(nlp, "Default to the local cache when offline.")["else_branches"] == 1
