"""Unit tests for Diagrammable Prose Density Directed Entity Interactions (EI)
and GLiNER label preservation in the Python Sidecar (ssr-b8o.5)."""

from pathlib import Path
import sys

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "internal" / "sidecar"))

import tunits  # noqa: E402


@pytest.fixture(scope="module")
def nlp():
    return tunits.load_pipeline()


def ei_of(nlp, sentence, immutable_spans=()):
    res = tunits.analyse(nlp(sentence), immutable_spans=immutable_spans)
    assert "entity_interactions" in res
    return res["entity_interactions"]


def slice_span(sentence, span):
    if span is None:
        return None
    return sentence[span["start"] : span["end"]]


def test_format_gliner_entities_preserves_label(nlp):
    sentence = "The User sends credentials to Web App."
    doc = nlp(sentence)
    raw = [
        {"text": "User", "label": "actor", "start": 4, "end": 8, "score": 0.91},
        {"text": "Web App", "label": "software system", "start": 30, "end": 37, "score": 0.88},
    ]
    formatted = tunits._format_gliner_entities(doc, raw)
    assert formatted == [
        {
            "text": "User",
            "normalized": "user",
            "label": "actor",
            "start": 4,
            "end": 8,
            "score": 0.91,
        },
        {
            "text": "Web App",
            "normalized": "web app",
            "label": "software system",
            "start": 30,
            "end": 37,
            "score": 0.88,
        },
    ]


def test_extracts_basic_send_and_forward_interactions(nlp):
    s1 = "Web Client sends the payload to API Gateway."
    ei1 = ei_of(nlp, s1)
    assert len(ei1) == 1
    assert ei1[0]["predicate"] == "send"
    assert ei1[0]["subject_pronoun"] is False
    assert slice_span(s1, ei1[0]["subject_span"]) == "Web Client"
    assert [slice_span(s1, sp) for sp in ei1[0]["object_spans"]] == ["the payload"]
    assert [slice_span(s1, sp) for sp in ei1[0]["recipient_spans"]] == ["API Gateway"]

    s2 = "API Gateway forwards the request to Auth Service."
    ei2 = ei_of(nlp, s2)
    assert len(ei2) == 1
    assert ei2[0]["predicate"] == "forward"
    assert slice_span(s2, ei2[0]["subject_span"]) == "API Gateway"
    assert [slice_span(s2, sp) for sp in ei2[0]["recipient_spans"]] == ["Auth Service"]


def test_bare_entity_listing_with_use_and_copula_emits_zero_interactions(nlp):
    for sentence in [
        "Our stack uses Web Client, API Gateway, and Auth Service.",
        "Our platform uses Go, Postgres, Redis, Kafka, Kubernetes, and OpenTelemetry.",
        "The system is API Gateway and Auth Service.",
    ]:
        assert ei_of(nlp, sentence) == [], sentence


def test_walks_conj_verbs_and_relcl_antecedent_for_shared_subject(nlp):
    s1 = "Edge Proxy sits in front of API Gateway and routes external traffic to Auth Service, Billing Service, and Search Service."
    ei1 = ei_of(nlp, s1)
    assert len(ei1) == 1
    assert ei1[0]["predicate"] == "route"
    assert slice_span(s1, ei1[0]["subject_span"]) == "Edge Proxy"
    recipients = [slice_span(s1, sp) for sp in ei1[0]["recipient_spans"]]
    assert recipients == ["Auth Service", "Billing Service", "Search Service"]

    s2 = "API Gateway dispatches the order to Billing Service, which calls Payment Provider and publishes a confirmation event to Kafka."
    ei2 = ei_of(nlp, s2)
    by_pred = {item["predicate"]: item for item in ei2}
    assert set(by_pred) == {"dispatch", "call", "publish"}
    assert slice_span(s2, by_pred["dispatch"]["subject_span"]) == "API Gateway"
    assert [slice_span(s2, sp) for sp in by_pred["dispatch"]["recipient_spans"]] == ["Billing Service"]
    assert slice_span(s2, by_pred["call"]["subject_span"]) == "Billing Service"
    assert [slice_span(s2, sp) for sp in by_pred["call"]["object_spans"]] == ["Payment Provider"]
    assert slice_span(s2, by_pred["publish"]["subject_span"]) == "Billing Service"
    assert [slice_span(s2, sp) for sp in by_pred["publish"]["recipient_spans"]] == ["Kafka"]


def test_pronoun_subject_flag_and_expletive_exclusion(nlp):
    s1 = "It forwards the request to Auth Service."
    ei1 = ei_of(nlp, s1)
    assert len(ei1) == 1
    assert ei1[0]["predicate"] == "forward"
    assert ei1[0]["subject_span"] is None
    assert ei1[0]["subject_pronoun"] is True
    assert [slice_span(s1, sp) for sp in ei1[0]["recipient_spans"]] == ["Auth Service"]

    s2 = "They publish events to Kafka."
    ei2 = ei_of(nlp, s2)
    assert len(ei2) == 1
    assert ei2[0]["subject_span"] is None
    assert ei2[0]["subject_pronoun"] is True

    # Expletive "it" must not produce a pronoun subject interaction.
    s3 = "It is important to note that Kafka exists."
    assert ei_of(nlp, s3) == []


def test_actor_system_sentences_extract_expected_frames(nlp):
    s1 = "The User sends credentials to Web App."
    ei1 = ei_of(nlp, s1)
    assert len(ei1) == 1
    assert ei1[0]["predicate"] == "send"
    assert "User" in slice_span(s1, ei1[0]["subject_span"])
    assert [slice_span(s1, sp) for sp in ei1[0]["recipient_spans"]] == ["Web App"]

    s2 = "Web App notifies the User."
    ei2 = ei_of(nlp, s2)
    assert len(ei2) == 1
    assert ei2[0]["predicate"] == "notify"
    assert slice_span(s2, ei2[0]["subject_span"]) == "Web App"
    assert [slice_span(s2, sp) for sp in ei2[0]["object_spans"]] == ["the User"]

    s3 = "The User calls Web App again."
    ei3 = ei_of(nlp, s3)
    assert len(ei3) == 1
    assert ei3[0]["predicate"] == "call"
    assert "User" in slice_span(s3, ei3[0]["subject_span"])
    assert [slice_span(s3, sp) for sp in ei3[0]["object_spans"]] == ["Web App"]


def test_empty_and_fragment_emit_empty_interactions(nlp):
    assert ei_of(nlp, "") == []
    assert ei_of(nlp, "Redis") == []


def test_excludes_extraposed_dummy_it_subjects(nlp):
    for sentence in [
        "It was decided to notify Billing Service.",
        "It is recommended to call Auth Service.",
        "It is important to notify Billing Service.",
    ]:
        assert ei_of(nlp, sentence) == [], sentence


def test_coordinated_subjects_share_predicate_group(nlp):
    s = "Both the User and the Web App notified Auth Service."
    ei = ei_of(nlp, s)
    assert len(ei) == 2
    assert ei[0]["predicate"] == "notify"
    assert ei[1]["predicate"] == "notify"
    assert ei[0].get("predicate_group", 0) > 0
    assert ei[0]["predicate_group"] == ei[1]["predicate_group"]


def test_preserves_passive_by_agent_across_coordinated_verbs(nlp):
    s = "The message was sent to Auth Service by API Gateway and forwarded to Billing Service."
    ei = ei_of(nlp, s)
    by_pred = {item["predicate"]: item for item in ei}
    assert set(by_pred) == {"send", "forward"}
    assert slice_span(s, by_pred["send"]["subject_span"]) == "API Gateway"
    assert [slice_span(s, sp) for sp in by_pred["send"]["recipient_spans"]] == ["Auth Service"]
    assert slice_span(s, by_pred["forward"]["subject_span"]) == "API Gateway"
    assert [slice_span(s, sp) for sp in by_pred["forward"]["recipient_spans"]] == ["Billing Service"]


def test_object_attached_for_modifier_is_not_promoted_to_recipient(nlp):
    s = "API Gateway sends a request for Billing Service to Auth Service."
    ei = ei_of(nlp, s)
    assert len(ei) == 1
    assert ei[0]["predicate"] == "send"
    assert slice_span(s, ei[0]["subject_span"]) == "API Gateway"
    assert [slice_span(s, sp) for sp in ei[0]["recipient_spans"]] == ["Auth Service"]


def test_excludes_predicative_oprd_extraposed_dummy_it(nlp):
    s = "It seems advisable to notify Billing Service."
    assert ei_of(nlp, s) == []


def test_inherits_shared_passive_patient_across_conj(nlp):
    s = "Auth Service was called by API Gateway and was notified by Billing Service."
    ei = ei_of(nlp, s)
    by_pred = {item["predicate"]: item for item in ei}
    assert set(by_pred) == {"call", "notify"}
    assert slice_span(s, by_pred["call"]["subject_span"]) == "API Gateway"
    assert [slice_span(s, sp) for sp in by_pred["call"]["object_spans"]] == ["Auth Service"]
    assert slice_span(s, by_pred["notify"]["subject_span"]) == "Billing Service"
    assert [slice_span(s, sp) for sp in by_pred["notify"]["object_spans"]] == ["Auth Service"]


def test_shares_trailing_passive_by_agent_across_coordination(nlp):
    s = "The notification was sent to Auth Service and forwarded to Billing Service by API Gateway."
    ei = ei_of(nlp, s)
    by_pred = {item["predicate"]: item for item in ei}
    assert set(by_pred) == {"send", "forward"}
    assert slice_span(s, by_pred["send"]["subject_span"]) == "API Gateway"
    assert [slice_span(s, sp) for sp in by_pred["send"]["recipient_spans"]] == ["Auth Service"]
    assert slice_span(s, by_pred["forward"]["subject_span"]) == "API Gateway"
    assert [slice_span(s, sp) for sp in by_pred["forward"]["recipient_spans"]] == ["Billing Service"]


def test_passive_patient_controls_xcomp_infinitive_subject(nlp):
    s = "Auth Service was told by API Gateway to call Billing Service."
    ei = ei_of(nlp, s)
    assert len(ei) == 1
    assert ei[0]["predicate"] == "call"
    assert slice_span(s, ei[0]["subject_span"]) == "Auth Service"
    assert [slice_span(s, sp) for sp in ei[0]["object_spans"]] == ["Billing Service"]


def test_inherited_passive_patient_controls_xcomp_infinitive(nlp):
    s = "Auth Service was called by API Gateway and was told by Billing Service to notify Search Service."
    ei = ei_of(nlp, s)
    by_pred = {item["predicate"]: item for item in ei}
    assert "notify" in by_pred
    assert slice_span(s, by_pred["notify"]["subject_span"]) == "Auth Service"
    assert [slice_span(s, sp) for sp in by_pred["notify"]["object_spans"]] == ["Search Service"]


def test_separate_auxiliary_passive_conjunct_does_not_leak_trailing_agent(nlp):
    s = "The notification was sent to Auth Service long before API Gateway existed and was later forwarded to Billing Service by API Gateway."
    ei = ei_of(nlp, s)
    by_pred = {item["predicate"]: item for item in ei}
    assert slice_span(s, by_pred["send"]["subject_span"]) != "API Gateway"
    assert slice_span(s, by_pred["forward"]["subject_span"]) == "API Gateway"
