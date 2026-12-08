"""Clause and T-unit parser for the Cognitive Load Metrics.

The Go command starts this file as `python -c <this file>` and talks to it over
stdin and stdout, one JSON object per line in UTF-8.

On start, once the model has loaded, it writes {"ready": true, "model": ...}.
A request is {"id": N, "sentences": [...]}. The reply is {"id": N, "results":
[...]} with one result per Sentence, in order:

    {"fragment": false, "t_units": [{"clauses": 2, "start": 0, "end": 46}]}

start and end are character offsets of the T-unit in its Sentence, end exclusive.
A request that cannot be read gets {"id": null, "error": "..."} and the process
keeps running. In stdio mode it exits when stdin closes. With --serve-unix,
clients use the same protocol over a Unix socket, and the daemon exits after
the configured idle timeout. Diagnostics go to stderr.

The rules are those of the prototype: a Clause is a finite verb or auxiliary with
a subject, or an imperative root. An imperative root is a bare verb (VB) with no
subject whose only auxiliary, if any, is "do", so "Don't restart" and
"Do not delete" are imperatives while "To restart" is not. T-unit heads are the
root and the Clauses attached to a head as conj or parataxis, or as a ccomp that
comes before its head and has no mark child.

Two further rules. A root with a mark child is a subordinate clause standing
alone, so it is not a head. A Clause with no T-unit head above it is not counted,
and a Sentence is a fragment only when none of its roots yields a T-unit head.
"""

import contextlib
import json
import math
import os
import select
import signal
import socket
import stat
import sys
import threading
import time

MODEL = "en_core_web_trf"
GLINER_MODEL = "urchade/gliner_medium-v2.1"
GLINER_REVISION = "40ec419335d09393f298636f471328b722c6da9e"
DEBERTA_MODEL = "microsoft/deberta-v3-base"
DEBERTA_REVISION = "8ccc9b6f36199bec6961081d44eb72fb3f7353f3"
GLINER_LABELS = ["software system", "architectural layer", "platform", "service", "actor"]
GLINER_THRESHOLD = 0.5
GLINER_BATCH_SIZE = 16
MAX_DAEMON_WORKERS = 32
# Keep queue wait + GLINER_TIME_BUDGET_SECONDS (90s) comfortably below Go's 120s
# DefaultRequestTimeout so queued requests fail fast instead of stalling clients.
DEFAULT_QUEUE_TIMEOUT = 25.0
QUEUE_POLL_INTERVAL = 0.05
# Total wall-clock budget for one parse() batch (spaCy + GLiNER), leaving
# comfortable headroom below Go's 120s DefaultRequestTimeout so slow GLiNER
# work degrades only Entity/Layer Churn and never times out spaCy metrics.
GLINER_TIME_BUDGET_SECONDS = 90.0
GLINER_UNAVAILABLE_REASON = "pinned GLiNER weights are unavailable; run sesame-street-reader sidecar install"


def _apply_model_cache_env(env=os.environ):
    cache_dir = env.get("SESAME_MODEL_CACHE", "").strip()
    if not cache_dir:
        return ""
    cache_dir = os.path.expanduser(cache_dir)
    env["HF_HOME"] = cache_dir
    env.pop("HF_HUB_CACHE", None)
    env.pop("HUGGINGFACE_HUB_CACHE", None)
    return cache_dir


# Pipeline components the parse does not use. The named entity recogniser is
# excluded, while the lookup lemmatizer normalizes common plural nouns.
EXCLUDED = ["ner"]

FINITE_TAGS = {"VBD", "VBP", "VBZ", "MD"}
SUBJECT_DEPS = {"nsubj", "nsubjpass", "csubj", "csubjpass", "expl"}
AUX_DEPS = {"aux", "auxpass"}
# The only auxiliary an imperative may carry is "do", as in "Don't restart" and
# "Do not delete". "Did" and "does" in that position make a fragment, not an imperative.
DO = "do"
# Coordinating conjunctions that join two clauses when a ccomp comes before its head.
CONJUNCTIONS = {"and", "but", "or", "so", "yet", "nor"}


def is_finite(token):
    return token.tag_ in FINITE_TAGS or any(
        child.dep_ in AUX_DEPS and child.tag_ in FINITE_TAGS for child in token.children
    )


def has_subject(token):
    return any(child.dep_ in SUBJECT_DEPS for child in token.children)


def is_imperative(token):
    """Reports whether token is a subjectless bare-verb root. Its auxiliaries, if
    any, must all be "do": do-support gives "Don't restart" and "Do not delete" as
    imperatives. A modal, "to", "did" or "does" in that position does not make it one."""
    return (
        token.dep_ == "ROOT"
        and token.tag_ == "VB"
        and not has_subject(token)
        and all(child.lower_ == DO for child in token.children if child.dep_ in AUX_DEPS)
    )


def is_clause(token):
    if token.pos_ not in ("VERB", "AUX") or token.dep_ in AUX_DEPS:
        return False
    return (is_finite(token) and has_subject(token)) or is_imperative(token)


def has_mark(token):
    return any(child.dep_ == "mark" for child in token.children)


def is_joined(clause, head):
    """Reports whether a clause that comes before head is joined to it by a
    coordinating conjunction or a semicolon, rather than embedded in it."""
    if any(child.dep_ == "cc" for child in clause.children):
        return True
    end = max(token.i for token in clause.subtree)
    for token in clause.doc[end + 1 : head.i]:
        if token.text == ";" or token.lower_ in CONJUNCTIONS:
            return True
    return False


def is_independent(clause, head):
    """Reports whether clause, attached to head, starts a T-unit of its own."""
    if clause.dep_ in ("conj", "parataxis"):
        return True
    if clause.dep_ == "ccomp" and clause.i < head.i:
        return not has_mark(clause) and is_joined(clause, head)
    return False


def t_unit_heads(doc):
    """Returns the T-unit heads of a parsed Sentence, in document order."""
    heads = []
    for root in (token for token in doc if token.dep_ == "ROOT"):
        # A root with a mark child is a subordinate clause standing alone: a fragment.
        if not is_clause(root) or has_mark(root):
            continue
        heads.append(root)
        stack = [root]
        while stack:
            head = stack.pop()
            for child in head.children:
                if is_clause(child) and is_independent(child, head):
                    heads.append(child)
                    stack.append(child)
    return heads


def nearest_head(token, head_ids):
    """Returns the T-unit head at or above token, or None when there is none.

    The walk ends at a root. spaCy builds a new Python object for each access to
    token.head, so a root is recognised by its index, not by identity. The walk also
    takes at most len(doc) steps, so a cycle of heads that never reaches a root ends
    the walk with None rather than looping forever.
    """
    owner = token
    for _ in range(len(token.doc)):
        if owner.i in head_ids:
            return owner
        if owner.head.i == owner.i:
            return None
        owner = owner.head
    return None




def _is_obligation_predicate(token):
    return (
        token.lower_
        in {
            "require",
            "requires",
            "required",
            "requiring",
            "expect",
            "expects",
            "expected",
            "expecting",
            "need",
            "needs",
            "needed",
            "needing",
        }
        and token.pos_ in {"VERB", "ADJ"}
        and token.dep_ != "amod"
    )


def _is_passive(token):
    return any(child.dep_ in {"auxpass", "nsubjpass"} for child in token.children)


def _is_passive_obligation(token):
    return _is_obligation_predicate(token) and _is_passive(token)


def _is_object_coordinated_verb(token, finite_heads, modal_heads):
    """Recognizes a coordinated action mis-tagged as a noun by the model."""
    if (
        token.pos_ != "NOUN"
        or token.dep_ != "conj"
        or token.head.dep_ not in {"dobj", "obj"}
        or token.head.head.i not in finite_heads
    ):
        return False
    has_object = any(child.dep_ in {"dobj", "obj"} for child in token.children)
    has_compound_verb = any(
        child.dep_ == "compound" and child.pos_ == "VERB" for child in token.children
    )
    # In the modal action pattern, spaCy can attach the intended verb as a
    # compound modifier of the noun conjunct (for example, "verify ... and log
    # failures"). Ordinary noun compounds such as "database credentials" do not
    # indicate a second action.
    return has_object or (has_compound_verb and token.head.head.i in modal_heads)



BE_FORMS = {"am", "are", "be", "been", "being", "is", "was", "were"}


def guarded_token_indices(doc, immutable_spans):
    """Returns token indices overlapping sorted, non-overlapping character spans."""
    guarded = set()
    span_index = 0
    for token in doc:
        token_start = token.idx
        token_end = token_start + len(token.text)
        while (
            span_index < len(immutable_spans)
            and immutable_spans[span_index][1] <= token_start
        ):
            span_index += 1
        if (
            span_index < len(immutable_spans)
            and token_start < immutable_spans[span_index][1]
            and immutable_spans[span_index][0] < token_end
        ):
            guarded.add(token.i)
    return guarded


def count_action_units(doc, immutable_spans=()):
    """Counts distinct imperative, obligation, and active action predicates."""
    action_tokens = set()
    guarded_indices = guarded_token_indices(doc, immutable_spans)
    imperative_roots = {
        token.i
        for token in doc
        if token.dep_ == "ROOT"
        and token.i not in guarded_indices
        and is_imperative(token)
    }
    finite_heads = set()
    modal_heads = {
        token.head.i
        for token in doc
        if token.tag_ == "MD"
        and token.lower_ in {"must", "shall", "should"}
        and token.i not in guarded_indices
    }
    for token in doc:
        if (
            token.pos_ == "VERB"
            and token.lower_ not in BE_FORMS
            and is_finite(token)
            and token.dep_ not in AUX_DEPS
            and token.i not in guarded_indices
            and not _is_passive(token)
        ):
            finite_heads.add(token.i)

    # Conjuncts inherit finiteness or imperative force from their head, except
    # copular conjuncts, which need an obligation modal to count as actions.
    inherited_heads = set()
    for token in doc:
        if (
            token.dep_ != "conj"
            or token.lower_ in BE_FORMS
            or token.i in guarded_indices
        ):
            continue
        is_verb = token.pos_ == "VERB"
        is_mistagged_verb = token.pos_ == "NOUN" and any(
            child.dep_ in {"dobj", "obj"} for child in token.children
        )
        if not (is_verb or is_mistagged_verb):
            continue
        head = token.head
        is_obligation_governed = (
            head.i in modal_heads or _is_obligation_predicate(head)
        )
        if _is_passive(token) and not is_obligation_governed:
            continue
        if head.i in finite_heads or head.i in imperative_roots or head.i in modal_heads:
            inherited_heads.add(token.i)
        elif head.i in inherited_heads:
            inherited_heads.add(token.i)

    for token in doc:
        if token.i in guarded_indices:
            continue
        if token.i in imperative_roots or token.i in inherited_heads:
            action_tokens.add(token.i)
            continue
        if token.pos_ == "VERB" and (
            token.i in finite_heads or token.i in inherited_heads
        ):
            action_tokens.add(token.i)
        elif _is_obligation_predicate(token):
            action_tokens.add(token.i)
        elif _is_object_coordinated_verb(token, finite_heads, modal_heads):
            action_tokens.add(token.i)

    # Obligation modals make otherwise descriptive copular clauses actionable.
    # Their governed predicate is the unit, not the modal auxiliary itself.
    for token in doc:
        if token.tag_ != "MD" or token.i in guarded_indices:
            continue
        if token.lower_ not in {"must", "shall", "should"}:
            continue
        head = token.head
        if head.i in guarded_indices:
            action_tokens.add(token.i)
        elif head.pos_ == "AUX" or head.lower_ in BE_FORMS:
            action_tokens.add(head.i)
        elif head.i not in action_tokens:
            action_tokens.add(head.i)
        # A coordinated copula shares the modal force of its verbal head.
        # Count the copula (or a directly coordinated predicate adjective) as
        # one unit without making an unmodalled descriptive conjunct actionable.
        for conjunct in head.children:
            if conjunct.dep_ != "conj" or conjunct.i in guarded_indices:
                continue
            if conjunct.lower_ in BE_FORMS and conjunct.pos_ in {"AUX", "VERB"}:
                action_tokens.add(conjunct.i)
            elif conjunct.pos_ == "ADJ":
                action_tokens.add(conjunct.i)

    # Count infinitival action complements, except complements of a passive
    # obligation predicate, where the predicate and complement form one unit.
    xcomp_heads = set()
    for token in doc:
        if token.dep_ != "xcomp" or token.pos_ != "VERB":
            continue
        if token.i in guarded_indices:
            continue
        # Even when the passive obligation and xcomp share one unit, retain
        # the xcomp as a coordination head for any verbal conjuncts it governs.
        xcomp_heads.add(token.i)
        if _is_passive_obligation(token.head) and token.head.i in action_tokens:
            continue
        action_tokens.add(token.i)

    # A verbal conjunct coordinated under an eligible xcomp is another action.
    inherited_xcomp_heads = set()
    for token in doc:
        if token.dep_ != "conj" or token.pos_ != "VERB" or token.i in guarded_indices:
            continue
        if token.head.i in xcomp_heads or token.head.i in inherited_xcomp_heads:
            action_tokens.add(token.i)
            inherited_xcomp_heads.add(token.i)

    return len(action_tokens)
def _parenthetical_tokens(doc):
    """Returns token indices inside paired or unfinished parentheticals."""
    inside = set()
    depth = 0
    for token in doc:
        if token.text in ("(", "[", "{"):
            depth += 1
            inside.add(token.i)
        elif token.text in (")", "]", "}"):
            if depth:
                inside.add(token.i)
                depth -= 1
        elif depth:
            inside.add(token.i)

    # Paired dashes delimit asides just like brackets do. An unpaired dash
    # remains ordinary punctuation and does not hide the rest of the sentence.
    dash_markers = []
    index = 0
    while index < len(doc):
        if index in inside:
            index += 1
            continue
        text = doc[index].text
        if text in ("—", "–", "--"):
            dash_markers.append((text, index, index))
        elif (
            text == "-"
            and index + 1 < len(doc)
            and doc[index + 1].text == "-"
            and doc[index].idx + len(text) == doc[index + 1].idx
        ):
            dash_markers.append(("--", index, index + 1))
            index += 1
        index += 1

    paired = {}
    for marker, start, end in dash_markers:
        if marker in paired:
            open_start, _ = paired.pop(marker)
            inside.update(range(open_start, end + 1))
        else:
            paired[marker] = (start, end)
    return inside


def _numeric_value(token):
    """Returns a numeric token's integer value, including ordinal suffixes."""
    if not token.like_num:
        return None
    text = token.text.replace(",", "").lower()
    for suffix in ("st", "nd", "rd", "th"):
        if text.endswith(suffix):
            text = text[: -len(suffix)]
            break
    return int(text) if text.isascii() and text.isdigit() else None


def _is_month_token(token, month_names, _weekday_names=()):
    lower = token.lower_.rstrip(".")
    if lower not in month_names:
        return False
    # Reject modal auxiliary "may" governing a verb/auxiliary; keep all other
    # syntactic roles (pobj, attr, noun, proper noun, etc.) as month candidates.
    if lower == "may" and token.dep_ == "aux" and token.head.pos_ in {"VERB", "AUX"}:
        return False
    return True


def _is_date_word(token, month_names, weekday_names):
    lower = token.lower_.rstrip(".")
    return _is_month_token(token, month_names, weekday_names) or lower in weekday_names


def _has_attached_or_adjacent(token, children, predicate):
    if token.head.i != token.i and predicate(token.head):
        return True
    for child_index in children[token.i]:
        if child_index != token.i and predicate(token.doc[child_index]):
            return True
    return any(
        index != token.i and predicate(token.doc[index])
        for index in range(max(0, token.i - 2), min(len(token.doc), token.i + 3))
    )


def _is_day_number(token, children, month_names, weekday_names):
    value = _numeric_value(token)
    if value is None or not 1 <= value <= 31:
        return False
    return _has_attached_or_adjacent(
        token,
        children,
        lambda other: _is_month_token(other, month_names, weekday_names),
    )


_YEAR_PREPOSITIONS = {"in", "since", "during", "until", "from", "by", "before", "after"}
_YEAR_NOUNS = {"year", "years"}


def _is_year_context(token, children, month_names, weekday_names):
    if _has_attached_or_adjacent(
        token,
        children,
        lambda other: _is_date_word(other, month_names, weekday_names)
        or _is_day_number(other, children, month_names, weekday_names)
        or other.lower_.rstrip(".") in _YEAR_NOUNS,
    ):
        return True
    cur = token
    while cur.dep_ == "conj" and cur.head.i != cur.i:
        cur = cur.head
    return cur.dep_ == "pobj" and cur.head.lower_ in _YEAR_PREPOSITIONS


def _is_date_token(token, children, month_names, weekday_names):
    """Recognizes date words and numeric date components without NER."""
    if _is_date_word(token, month_names, weekday_names):
        return True

    value = _numeric_value(token)
    if value is None:
        return False
    text = token.text.replace(",", "").lower()
    if len(text) == 4 and 1000 <= value <= 2999:
        # Reject numeric modifiers of units (e.g. "1200, 1600, or 2400 milliseconds").
        cur = token
        while cur.dep_ == "conj" and cur.head.i != cur.i:
            cur = cur.head
        if cur.dep_ == "nummod":
            return False
        return _is_year_context(token, children, month_names, weekday_names)
    return _is_day_number(token, children, month_names, weekday_names)

def _immutable_item_ids(doc, immutable_spans):
    """Maps each token to its Immutable Term span, or to itself, in O(N + M)."""
    item_ids = [None] * len(doc)
    span_index = 0
    for token in doc:
        start = token.idx
        end = start + len(token.text)
        while span_index < len(immutable_spans) and immutable_spans[span_index][1] <= start:
            span_index += 1
        if (
            span_index < len(immutable_spans)
            and start < immutable_spans[span_index][1]
            and immutable_spans[span_index][0] < end
        ):
            item_ids[token.i] = ("immutable", span_index)
        else:
            item_ids[token.i] = ("token", token.i)
    return item_ids


def find_inline_enumerations(doc, immutable_spans=()):
    """Finds 3+ item dependency coordination chains in a parsed Sentence."""
    if not doc:
        return []

    children = [[] for _ in doc]
    conjuncts = [[] for _ in doc]
    for token in doc:
        children[token.head.i].append(token.i)
        if token.dep_ == "conj":
            conjuncts[token.head.i].append(token.i)

    # An appositive or relative clause is not part of the surrounding enumeration.
    excluded = bytearray(len(doc))
    stack = [token.i for token in doc if token.dep_ in {"appos", "relcl"}]
    while stack:
        index = stack.pop()
        if excluded[index]:
            continue
        excluded[index] = 1
        stack.extend(children[index])

    parentheticals = _parenthetical_tokens(doc)
    item_ids = _immutable_item_ids(doc, immutable_spans)
    months = {
        "january", "february", "march", "april", "may", "june",
        "july", "august", "september", "october", "november", "december",
        "jan", "feb", "mar", "apr", "jun", "jul", "aug", "sep", "sept",
        "oct", "nov", "dec",
    }
    weekdays = {
        "monday", "tuesday", "wednesday", "thursday", "friday", "saturday",
        "sunday", "mon", "tue", "tues", "wed", "thu", "thur", "thurs",
        "fri", "sat", "sun",
    }
    date_items = bytearray(len(doc))
    for token in doc:
        date_items[token.i] = _is_date_token(token, children, months, weekdays)
    date_day_stack = []
    for token in doc:
        if not _is_month_token(token, months, weekdays):
            continue
        if token.head.i != token.i and _numeric_value(doc[token.head.i]) is not None:
            date_day_stack.append(token.head.i)
        date_day_stack.extend(
            child_index
            for child_index in children[token.i]
            if child_index != token.i and _numeric_value(doc[child_index]) is not None
        )
    seen_date_days = bytearray(len(doc))
    while date_day_stack:
        index = date_day_stack.pop()
        if seen_date_days[index]:
            continue
        seen_date_days[index] = 1
        value = _numeric_value(doc[index])
        if value is None or not 1 <= value <= 31:
            continue
        date_items[index] = 1
        date_day_stack.extend(conjuncts[index])


    # Cache both directions so each emitted chain trims punctuation and leading
    # conjunctions in O(1), even when many chains share long punctuation runs.
    prev_non_punct = [-1] * len(doc)
    previous = -1
    for token in doc:
        if not token.is_punct:
            previous = token.i
        prev_non_punct[token.i] = previous

    next_phrase_token = [len(doc)] * len(doc)
    following = len(doc)
    for token in reversed(doc):
        if not token.is_punct and token.lower_ not in CONJUNCTIONS:
            following = token.i
        next_phrase_token[token.i] = following

    enumerations = []
    eligible_conjuncts = [
        [c for c in cs if not excluded[c] and c not in parentheticals]
        for cs in conjuncts
    ]
    for head in doc:
        if (
            (head.dep_ == "conj" and len(eligible_conjuncts[head.i]) < 2)
            or excluded[head.i]
            or head.i in parentheticals
            or not eligible_conjuncts[head.i]
        ):
            continue

        chain = []
        seen = set()
        pending = [head.i]
        while pending:
            index = pending.pop()
            if index in seen or excluded[index] or index in parentheticals:
                continue
            seen.add(index)
            chain.append(index)
            # A branching conjunct begins a separate nested group. Continue
            # following single-link right-branching chains from the outer head.
            if index != head.i and len(eligible_conjuncts[index]) >= 2:
                continue
            pending.extend(eligible_conjuncts[index])

        distinct_items = {item_ids[index] for index in chain}
        if len(distinct_items) < 3 or all(date_items[index] for index in chain):
            continue

        first_item = second_item = len(doc)
        for index in chain:
            if index < first_item:
                second_item = first_item
                first_item = index
            elif index < second_item:
                second_item = index
        if doc[first_item].pos_ in ("VERB", "AUX"):
            start_token = first_item
        else:
            left_boundary = min(doc[first_item].left_edge.i, second_item - 1)
            start_token = next_phrase_token[left_boundary]
            if start_token >= second_item:
                start_token = first_item
        end_token = max(doc[index].right_edge.i for index in chain)
        end_token = prev_non_punct[end_token]
        if end_token < start_token:
            continue
        enumerations.append(
            {
                "start": doc[start_token].idx,
                "end": doc[end_token].idx + len(doc[end_token].text),
                "items": len(distinct_items),
            }
        )
    return enumerations


def root_nsubj_span(doc):
    """Returns the first independent clause's subject span, if present."""
    heads = t_unit_heads(doc)
    root = heads[0] if heads else next(
        (token for token in doc if token.head.i == token.i), None
    )
    if root is None:
        return None
    subject = next(
        (child for child in root.children if child.dep_ in {"nsubj", "nsubjpass"}),
        None,
    )
    if subject is None:
        return None
    left = subject.left_edge
    right = subject.right_edge
    return {"start": left.idx, "end": right.idx + len(right.text)}


def normalize_entity_span(doc, start, end):
    """Strips a leading determiner and lemmatizes only a lowercase plural head."""
    start = max(0, start)
    end = min(len(doc.text), end)
    if start >= end:
        return ""

    overlapping = [
        token
        for token in doc
        if token.idx < end and start < token.idx + len(token.text)
    ]
    tokens = [
        token
        for token in overlapping
        if start <= token.idx and token.idx + len(token.text) <= end
    ]
    surface_start = start
    if (
        tokens
        and tokens[0].pos_ == "DET"
        and tokens[0].text.casefold() in {"the", "a", "an"}
    ):
        surface_start = tokens[0].idx + len(tokens[0].text)
        while surface_start < end and doc.text[surface_start].isspace():
            surface_start += 1
        dropped = tokens[0].i
        tokens = tokens[1:]
        overlapping = [token for token in overlapping if token.i != dropped]
    surface = doc.text[surface_start:end]
    if not surface:
        return ""

    overlap_ids = {token.i for token in overlapping}
    contained_ids = {token.i for token in tokens}
    head = next(
        (
            token
            for token in overlapping
            if token.head.i not in overlap_ids or token.head.i == token.i
        ),
        None,
    )
    if (
        head is not None
        and head.i in contained_ids
        and head.tag_ == "NNS"
        and head.text.islower()
    ):
        head_start = head.idx
        head_end = head_start + len(head.text)
        surface = (
            doc.text[surface_start:head_start]
            + head.lemma_
            + doc.text[head_end:end]
        )
    return surface.casefold()


def _format_gliner_entities(doc, raw_entities, code_spans=None):
    code_ranges = None if code_spans is None else normalize_code_spans(doc, code_spans)
    entities = []
    for entity in raw_entities:
        start, end = int(entity["start"]), int(entity["end"])
        if start < 0 or end > len(doc.text) or start >= end:
            continue
        if code_ranges is None:
            if any(
                token.text == "CODE"
                and token.idx < end
                and start < token.idx + len(token.text)
                for token in doc
            ):
                continue
        elif any(c_start < end and start < c_end for c_start, c_end in code_ranges):
            continue
        text = str(entity["text"])
        normalized = normalize_entity_span(doc, start, end)
        if not normalized:
            continue
        entities.append(
            {
                "text": text,
                "normalized": normalized,
                "label": str(entity.get("label", "")),
                "start": start,
                "end": end,
                "score": float(entity["score"]),
            }
        )
    return entities


_COND_MARKS = {"if", "unless", "when", "whenever", "provided", "assuming"}
_COND_ADVMOD_MARKS = {"when", "whenever"}
_HEDGE_VERBS = {"want", "prefer", "like", "wish", "need"}
_HEDGE_ELLIPTICAL = {
    "needed",
    "possible",
    "applicable",
    "any",
    "helpful",
    "desired",
    "necessary",
}
_STATIVE_RULE_VERBS = {"be"}
_ELSE_INDEFINITE_PREV = {
    "something",
    "anything",
    "nothing",
    "everything",
    "someone",
    "anyone",
    "everyone",
    "nobody",
    "somebody",
    "everybody",
    "somewhere",
    "anywhere",
    "nowhere",
    "everywhere",
    "who",
    "what",
    "where",
    "one",
}
_FALL_FORMS = {"fall", "falls", "falling", "fell"}
_DEFAULT_FORMS = {"default", "defaults", "defaulting", "defaulted"}
_REPEAT_FORMS = {"repeat", "repeats", "repeating", "repeated"}
_POLL_FORMS = {"poll", "polls", "polling", "polled"}
_BACK_FORMS = {"back", "backs", "backing", "backed"}
_LOOP_FORMS = {"loop", "loops", "looping", "looped"}
_RETRY_FORMS = {"retry", "retries", "retrying", "retried"}
_ENQUEUE_FORMS = {"enqueue", "enqueues", "enqueuing", "enqueued"}
_FAN_FORMS = {"fan", "fans", "fanning", "fanned"}
_AWAIT_FORMS = {"await", "awaits", "awaiting", "awaited"}
_ELLIPTICAL_IF_NOT_PUNCT = {",", ";", ":", "—", "–", "-"}
_JOIN_PARALLEL_OBJECTS = {
    "thread",
    "worker",
    "task",
    "job",
    "branch",
    "result",
    "stream",
    "future",
    "promise",
    "goroutine",
    "coroutine",
    "pipeline",
    "path",
    "fork",
    "response",
    "output",
    "stage",
    "step",
}
_EXPLICIT_PARALLEL_WORDS = {
    "fork",
    "forks",
    "forking",
    "forked",
    "fan-out",
    "fan-in",
    "parallel",
    "concurrently",
    "simultaneously",
    "await",
    "awaits",
    "awaiting",
    "awaited",
}


def _is_stateless_copula(token, ignore_child_i=None):
    """Reports whether token heads a flat copular/stative attribute clause."""
    if token.lemma_.lower() not in _STATIVE_RULE_VERBS:
        return False
    # Bare directive copulas (e.g. "be on standby", "everybody be on standby") are procedural.
    if token.tag_ == "VB" and not any(child.dep_ in AUX_DEPS for child in token.children):
        return False
    if any(child.dep_ == "auxpass" for child in token.children):
        return False
    for child in token.children:
        if child.i == ignore_child_i:
            continue
        if child.dep_ == "conj":
            if not _is_stateless_copula(child):
                return False
        elif child.dep_ in ("advcl", "ccomp", "xcomp"):
            if child.pos_ == "VERB":
                return False
            if child.pos_ == "AUX" and not _is_stateless_copula(child):
                return False
    return True


_FLAG_OPTION_VERBS = {
    "pass",
    "set",
    "specify",
    "provide",
    "supply",
    "omit",
    "use",
    "include",
    "enable",
    "disable",
}

_STATELESS_DEFAULT_TARGETS = {
    "text",
    "json",
    "yaml",
    "toml",
    "csv",
    "xml",
    "html",
    "markdown",
    "plain",
    "true",
    "false",
    "null",
    "none",
    "on",
    "off",
    "empty",
    "zero",
    "one",
    "auto",
    "default",
    "stdout",
    "stderr",
    "info",
    "warn",
    "debug",
    "error",
}


def _is_second_person_option_clause(cond_head):
    """Reports whether cond_head is a 2nd-person CLI flag/option condition (e.g. 'if you pass --json')."""
    if cond_head.lemma_.lower() not in _FLAG_OPTION_VERBS:
        return False
    return any(
        child.dep_ in ("nsubj", "nsubjpass") and child.lower_ == "you"
        for child in cond_head.children
    )


def _is_stateless_attribute_rule(cond_head, main_head):
    """Reports whether a conditional and its consequence form a flat stateless attribute or flag-default rule."""
    if _is_stateless_copula(cond_head):
        return _is_stateless_copula(main_head, ignore_child_i=cond_head.i) or _is_elided_stateless_value(
            main_head, ignore_child_i=cond_head.i
        )
    if _is_second_person_option_clause(cond_head):
        return _is_stateless_copula(main_head, ignore_child_i=cond_head.i)
    return False


def _is_stateless_default_to(doc, default_i, ignored_indices):
    """Reports whether 'defaults to <value>' describes a stateless scalar/format/code default."""
    default_tok = doc[default_i]
    # Bare imperative ("Default to the local cache when offline.") is operational.
    if default_tok.tag_ == "VB" and not any(
        c.dep_ in ("nsubj", "nsubjpass") or c.dep_ in AUX_DEPS for c in default_tok.children
    ):
        return False
    if default_i + 1 >= len(doc) or doc[default_i + 1].lower_ != "to":
        return False
    to_tok = doc[default_i + 1]
    pobj = next((c for c in to_tok.children if c.dep_ == "pobj"), None)
    if pobj is None:
        return False
    if (
        pobj.like_num
        or pobj.pos_ == "NUM"
        or any(c.dep_ == "nummod" or c.like_num or c.pos_ == "NUM" for c in pobj.children)
    ):
        return True
    if pobj.i in ignored_indices:
        return True
    return pobj.lower_ in _STATELESS_DEFAULT_TARGETS


def _clause_verb_head(tok):
    """Returns the governing verbal/auxiliary clause head for tok."""
    cur = tok
    steps = 0
    while cur.head != cur and cur.pos_ not in ("VERB", "AUX") and steps < 16:
        cur = cur.head
        steps += 1
    return cur


_LOOP_HEAD_LEMMAS = {
    "retry",
    "repeat",
    "poll",
    "loop",
    "back",
    "enqueue",
    "re-enqueue",
}


def _loop_clause_head(tok):
    """Returns the canonical clause head for a retry/loop cue so co-occurring cues collapse to one unit."""
    head = _clause_verb_head(tok)
    if head.dep_ in ("advcl", "xcomp", "ccomp", "relcl", "acl") and head.head.lemma_.lower() in _LOOP_HEAD_LEMMAS:
        return head.head
    return head

_JOIN_MEMBERSHIP_OBJECTS = {
    "workspace",
    "team",
    "channel",
    "mailing",
    "list",
    "group",
    "org",
    "organization",
    "slack",
    "meeting",
    "call",
    "support",
    "forum",
    "community",
    "chat",
    "room",
}


def _is_elided_stateless_value(head, ignore_child_i=None):
    """Reports whether head is a verbless numeric value (e.g. '1000') whose clause children are stateless copulas."""
    if head.pos_ != "NUM" and not head.like_num:
        return False
    clause_children = [
        c for c in head.children if c.i != ignore_child_i and c.dep_ in ("advcl", "ccomp", "conj")
    ]
    if not clause_children:
        return False
    return all(_is_stateless_copula(c, ignore_child_i=ignore_child_i) for c in clause_children)


def _is_stateless_fallback_target(token, doc=None, ignored_indices=()):
    """Reports whether a fallback marker attaches to a stateless copular clause, elided numeric value, or scalar default."""
    head = token.head
    if _is_stateless_copula(head) or _is_elided_stateless_value(head):
        return True
    if doc is not None and head.lower_ in _DEFAULT_FORMS and _is_stateless_default_to(doc, head.i, ignored_indices):
        return True
    # Elided numeric quota value under a copular ancestor.
    if head.pos_ == "NUM" or head.like_num:
        cur = head.head
        while cur != cur.head:
            if _is_stateless_copula(cur):
                return True
            cur = cur.head
        if _is_stateless_copula(cur):
            return True
    return False


def _has_parallel_join_context(token, doc, ignored_indices):
    """Reports whether verbal 'join' operates on concurrency/sync targets."""
    for child in token.children:
        if child.dep_ in ("dobj", "obj", "pobj", "prep", "nsubjpass", "attr"):
            lemmas = [
                sub.lemma_.lower()
                for sub in child.subtree
                if sub.i not in ignored_indices
            ]
            if any(lem in _JOIN_MEMBERSHIP_OBJECTS for lem in lemmas):
                return False
            if any(lem in _JOIN_PARALLEL_OBJECTS for lem in lemmas):
                return True
    n = len(doc)
    for idx, other in enumerate(doc):
        if idx in ignored_indices or idx == token.i:
            continue
        if other.lower_ in _EXPLICIT_PARALLEL_WORDS:
            return True
        if _tokens_match(doc, idx, ignored_indices, (_FAN_FORMS, {"out", "in"})):
            return True
        if _tokens_match(doc, idx, ignored_indices, ("fan", "-", {"out", "in"})):
            return True
        if idx + 1 < n and _tokens_match(doc, idx, ignored_indices, ("in", "parallel")):
            return True
    return False

def _tokens_match(doc, start, ignored_indices, pattern):
    """Reports whether doc[start:start+len(pattern)] matches pattern outside ignored tokens."""
    end = start + len(pattern)
    if end > len(doc):
        return False
    for offset, expected in enumerate(pattern):
        idx = start + offset
        if idx in ignored_indices:
            return False
        lower = doc[idx].lower_
        if isinstance(expected, str):
            if lower != expected:
                return False
        elif lower not in expected:
            return False
    return True


def extract_control_flow(doc, immutable_spans=(), code_spans=None):
    """Extracts per-Sentence control-flow primitives for Diagrammable Prose Density."""
    ignored_indices = guarded_token_indices(doc, immutable_spans)
    if code_spans is not None:
        code_ranges = normalize_code_spans(doc, code_spans)
        ignored_indices |= guarded_token_indices(doc, code_ranges)
    else:
        ignored_indices |= {tok.i for tok in doc if tok.text == "CODE"}

    cond_heads = set()
    when_heads = set()
    cond_mark_indices = set()
    for tok in doc:
        if tok.i in ignored_indices:
            continue
        lower = tok.lower_
        if lower in _COND_MARKS and (
            tok.dep_ == "mark"
            or (tok.dep_ == "advmod" and lower in _COND_ADVMOD_MARKS)
        ):
            head = tok.head
            if head.dep_ != "advcl":
                continue
            subj_tokens = [
                child.lower_
                for child in head.children
                if child.dep_ in ("nsubj", "nsubjpass")
            ]
            if head.lemma_.lower() in _HEDGE_VERBS and any(
                subj in ("you", "we") for subj in subj_tokens
            ):
                continue
            if not subj_tokens and head.lower_ in _HEDGE_ELLIPTICAL:
                continue
            if lower == "if" and not subj_tokens and head.lower_ == "not":
                continue
            if _is_stateless_attribute_rule(head, head.head):
                continue
            if lower == "when":
                when_heads.add(head.i)
            else:
                cond_heads.add(head.i)
            cond_mark_indices.add(tok.i)
        elif lower in ("provided", "assuming") and tok.dep_ == "advcl" and tok.pos_ == "VERB":
            if tok.i in cond_heads or _is_passive(tok):
                continue
            ccomp = next((child for child in tok.children if child.dep_ == "ccomp"), None)
            if ccomp is None:
                continue
            if _is_stateless_attribute_rule(ccomp, tok.head):
                continue
            cond_heads.add(tok.i)
            cond_mark_indices.add(tok.i)

    all_cond_heads = cond_heads | when_heads
    cond_clauses = len(cond_heads)
    when_clauses = len(when_heads)
    max_cond_depth = 0
    for idx in all_cond_heads:
        depth = 1
        cur = doc[idx].head
        steps = 0
        while cur.i != cur.head.i and steps < len(doc):
            if cur.i in all_cond_heads:
                depth += 1
            cur = cur.head
            steps += 1
        if cur.i in all_cond_heads and cur.i != idx:
            depth += 1
        guard_bools = 0
        stack = [doc[idx]]
        while stack:
            node = stack.pop()
            for child in node.children:
                if child.i in all_cond_heads:
                    continue
                if (
                    child.i not in ignored_indices
                    and child.dep_ == "cc"
                    and child.lower_ in ("and", "or")
                    and node.pos_ in ("VERB", "AUX", "ADJ")
                    and any(sibling.dep_ == "conj" for sibling in node.children)
                ):
                    guard_bools += 1
                stack.append(child)
        max_cond_depth = max(max_cond_depth, depth + guard_bools)

    else_clause_heads = set()
    i = 0
    n = len(doc)
    while i < n:
        if i in ignored_indices:
            i += 1
            continue
        if _tokens_match(doc, i, ignored_indices, ("in", "all", "other", "cases")):
            if not _is_stateless_copula(doc[i].head):
                else_clause_heads.add(_clause_verb_head(doc[i]).i)
            i += 4
            continue
        if _tokens_match(doc, i, ignored_indices, ("in", "which", "case")):
            if not _is_stateless_copula(doc[i].head):
                else_clause_heads.add(_clause_verb_head(doc[i]).i)
            i += 3
            continue
        if _tokens_match(doc, i, ignored_indices, (_FALL_FORMS, "back", "to")):
            else_clause_heads.add(_clause_verb_head(doc[i]).i)
            i += 3
            continue
        if _tokens_match(doc, i, ignored_indices, (_DEFAULT_FORMS, "to")):
            if not _is_stateless_default_to(doc, i, ignored_indices):
                else_clause_heads.add(_clause_verb_head(doc[i]).i)
            i += 2
            continue
        if (
            i not in cond_mark_indices
            and _tokens_match(doc, i, ignored_indices, ("if", "not"))
            and doc[i].head.dep_ not in ("ccomp", "xcomp")
            and (i + 2 == n or doc[i + 2].text in _ELLIPTICAL_IF_NOT_PUNCT)
        ):
            if not _is_stateless_copula(doc[i].head.head, ignore_child_i=doc[i].head.i):
                else_clause_heads.add(_clause_verb_head(doc[i].head.head).i)
            i += 2
            continue
        lower = doc[i].lower_
        if lower == "otherwise":
            if not _is_stateless_fallback_target(doc[i], doc, ignored_indices):
                else_clause_heads.add(_clause_verb_head(doc[i]).i)
        elif lower == "else" and (i == 0 or doc[i - 1].lower_ not in _ELSE_INDEFINITE_PREV):
            if not _is_stateless_fallback_target(doc[i], doc, ignored_indices):
                else_clause_heads.add(_clause_verb_head(doc[i]).i)
        i += 1
    else_branches = len(else_clause_heads)

    retry_clause_heads = set()
    i = 0
    while i < n:
        if i in ignored_indices:
            i += 1
            continue
        if _tokens_match(doc, i, ignored_indices, ("re", "-", _ENQUEUE_FORMS)):
            retry_clause_heads.add(_loop_clause_head(doc[i + 2]).i)
            i += 3
            continue
        if _tokens_match(doc, i, ignored_indices, (_REPEAT_FORMS, "until")):
            retry_clause_heads.add(_loop_clause_head(doc[i]).i)
            i += 2
            continue
        if _tokens_match(doc, i, ignored_indices, (_POLL_FORMS, "until")):
            retry_clause_heads.add(_loop_clause_head(doc[i]).i)
            i += 2
            continue
        if _tokens_match(doc, i, ignored_indices, (_BACK_FORMS, "off")):
            retry_clause_heads.add(_loop_clause_head(doc[i]).i)
            i += 2
            continue
        if _tokens_match(doc, i, ignored_indices, (_LOOP_FORMS, "back")):
            retry_clause_heads.add(_loop_clause_head(doc[i]).i)
            i += 2
            continue
        tok = doc[i]
        lower = tok.lower_
        if lower in _RETRY_FORMS and tok.pos_ == "VERB":
            retry_clause_heads.add(_loop_clause_head(tok).i)
        elif lower.startswith("re-enqueu"):
            retry_clause_heads.add(_loop_clause_head(tok).i)
        elif lower in ("backoff", "back-off") and not (
            i + 1 < n and doc[i + 1].text in (":", "=")
        ):
            retry_clause_heads.add(_loop_clause_head(tok).i)
        elif lower in _LOOP_FORMS and tok.pos_ == "VERB":
            retry_clause_heads.add(_loop_clause_head(tok).i)
        i += 1
    retry_loops = len(retry_clause_heads)
    parallel_ops = 0
    i = 0
    while i < n:
        if i in ignored_indices:
            i += 1
            continue
        if _tokens_match(doc, i, ignored_indices, ("fan", "-", {"out", "in"})):
            parallel_ops += 1
            i += 3
            continue
        if _tokens_match(doc, i, ignored_indices, ("fork", {"/", "-"}, "join")):
            parallel_ops += 1
            i += 3
            continue
        if _tokens_match(doc, i, ignored_indices, ("in", "parallel")):
            parallel_ops += 1
            i += 2
            continue
        if _tokens_match(doc, i, ignored_indices, (_FAN_FORMS, {"out", "in"})):
            parallel_ops += 1
            i += 2
            continue
        if _tokens_match(doc, i, ignored_indices, (_AWAIT_FORMS, "all")):
            parallel_ops += 1
            i += 2
            continue
        tok = doc[i]
        lower = tok.lower_
        if lower in ("concurrently", "simultaneously", "fan-out", "fan-in"):
            parallel_ops += 1
        elif tok.lemma_.lower() == "fork" and tok.pos_ == "VERB":
            parallel_ops += 1
        elif (
            tok.lemma_.lower() == "join"
            and tok.pos_ == "VERB"
            and _has_parallel_join_context(tok, doc, ignored_indices)
        ):
            parallel_ops += 1
        i += 1

    return {
        "cond_clauses": cond_clauses,
        "when_clauses": when_clauses,
        "max_cond_depth": max_cond_depth,
        "else_branches": else_branches,
        "retry_loops": retry_loops,
        "parallel_ops": parallel_ops,
    }


_STATE_FROM_TO_VERBS = {
    "transition",
    "move",
    "return",
    "revert",
    "promote",
    "demote",
    "advance",
    "shift",
    "switch",
    "change",
    "go",
    "pass",
    "fall",
    "enter",
    "escalate",
    "degrade",
    "recover",
    "progress",
    "trip",
    "reset",
    "rollback",
}
_STATE_TO_ONLY_VERBS = _STATE_FROM_TO_VERBS - {"pass"}
_STATE_LIFECYCLE_VERBS = {
    "transition",
    "promote",
    "demote",
    "enter",
    "exit",
    "trip",
    "reset",
    "move",
}
_EARS_WHILE_STATE_VERBS = {
    "be",
    "remain",
    "stay",
    "run",
    "operate",
    "wait",
    "sit",
    "hold",
    "stand",
}
_STATE_HEAD_NOUNS = {"state", "mode", "phase", "status"}
_PREP_OBJ_DEPS = {"pobj", "pcomp", "amod", "acomp"}
_LIFECYCLE_OBJ_DEPS = {"dobj", "obj", "attr", "oprd", "acomp"}
_NUMERIC_PREFIXES = "$€£¥+-~<>"
_REFLEXIVE_PRONOUNS = {"itself", "themselves", "himself", "herself", "myself", "yourself", "ourselves"}


def _is_uppercase_state_token(text):
    """Reports whether text is an uppercase state identifier like OPEN or HALF_OPEN."""
    if len(text) < 2 or not ("A" <= text[0] <= "Z"):
        return False
    upper_count = 0
    for ch in text:
        if "A" <= ch <= "Z":
            upper_count += 1
        elif not ("0" <= ch <= "9" or ch in "_-"):
            return False
    return upper_count >= 2


def _token_span_bounds(doc, tok, code_indices):
    """Returns (start, end) character bounds, expanding contiguous hyphenated compounds."""
    if tok.i in code_indices:
        return tok.idx, tok.idx + len(tok.text)
    left = tok.i
    right = tok.i
    while (
        left >= 2
        and doc[left - 1].text == "-"
        and doc[left - 2].i not in code_indices
        and doc[left - 2].idx + len(doc[left - 2].text) == doc[left - 1].idx
        and doc[left - 1].idx + 1 == doc[left].idx
        and not doc[left - 2].is_punct
    ):
        left -= 2
    while (
        right + 2 < len(doc)
        and doc[right + 1].text == "-"
        and doc[right + 2].i not in code_indices
        and doc[right].idx + len(doc[right].text) == doc[right + 1].idx
        and doc[right + 1].idx + 1 == doc[right + 2].idx
        and not doc[right + 2].is_punct
    ):
        right += 2
    return doc[left].idx, doc[right].idx + len(doc[right].text)


def _text_looks_numeric(text):
    if not text:
        return False
    if text[0].isdigit():
        return True
    if len(text) >= 2 and text[0] in _NUMERIC_PREFIXES and text[1].isdigit():
        return True
    if len(text) >= 2 and text[0] in ("v", "V") and text[1].isdigit():
        return True
    return False


def _is_numeric_target(doc, tok, code_indices):
    """Reports whether a transition target represents a numeric/time/size quantity."""
    if tok.i in code_indices:
        return False
    if tok.like_num or tok.pos_ == "NUM":
        return True
    start, end = _token_span_bounds(doc, tok, code_indices)
    if _text_looks_numeric(doc.text[start:end]):
        return True
    for child in tok.children:
        if child.dep_ in ("nummod", "quantmod"):
            return True
        if child.dep_ == "compound" and (child.like_num or child.pos_ == "NUM" or _text_looks_numeric(child.text)):
            return True
    return False


def _has_particle(verb, word):
    return any(
        child.lower_ == word and child.dep_ in ("prt", "advmod")
        for child in verb.children
    )


def _is_state_transition_verb(verb, verbs):
    if verb.pos_ != "VERB":
        return False
    lemma = verb.lemma_.lower()
    if lemma in verbs:
        return True
    return lemma == "roll" and _has_particle(verb, "back")


def _span_dict(doc, tok, code_indices):
    start, end = _token_span_bounds(doc, tok, code_indices)
    return {"start": start, "end": end}


def _from_to_span_dict(doc, tok, code_indices):
    """Returns span for a from/to target, expanding to include a leading code_span modifier."""
    start, end = _token_span_bounds(doc, tok, code_indices)
    if tok.i not in code_indices:
        for child in tok.children:
            if child.i < tok.i and child.i in code_indices:
                c_start, _ = _token_span_bounds(doc, child, code_indices)
                if c_start < start:
                    start = c_start
    return {"start": start, "end": end}


def _is_state_token(doc, tok, code_indices):
    if tok.i in code_indices:
        return True
    if _is_numeric_target(doc, tok, code_indices):
        return False
    start, end = _token_span_bounds(doc, tok, code_indices)
    return _is_uppercase_state_token(doc.text[start:end])


def _resolve_state_noun_modifier(doc, tok, code_indices):
    """For 'the OPEN state' / 'DEGRADED mode', returns the state-token modifier."""
    if tok.i in code_indices or tok.lower_ not in _STATE_HEAD_NOUNS:
        return None
    for child in tok.children:
        if child.dep_ in ("amod", "compound", "appos", "nmod") and _is_state_token(doc, child, code_indices):
            return child
    return None


def _state_candidate_from_np(doc, tok, code_indices):
    if _is_state_token(doc, tok, code_indices):
        return tok
    return _resolve_state_noun_modifier(doc, tok, code_indices)


def _prep_object(prep):
    for child in prep.children:
        if child.dep_ in _PREP_OBJ_DEPS:
            return child
    return None


def _from_to_target(doc, tok, code_indices):
    """Resolves a from/to PP object, preferring a state modifier on 'state'/'mode'."""
    mod = _resolve_state_noun_modifier(doc, tok, code_indices)
    return mod if mod is not None else tok


def _collect_verb_preps(verb, immutable_indices):
    """Collects (from_preps, to_preps) attached to verb, its direct object, or conj chains."""
    from_preps = []
    to_preps = []
    containers = [verb]
    for child in verb.children:
        if child.dep_ in ("dobj", "obj"):
            containers.append(child)
    seen_prep = set()
    worklist = []

    def _add_prep(tok):
        if tok.i in immutable_indices or tok.i in seen_prep:
            return
        lower = tok.lower_
        if lower == "from":
            seen_prep.add(tok.i)
            from_preps.append(tok)
            worklist.append(tok)
        elif lower in ("to", "into"):
            seen_prep.add(tok.i)
            to_preps.append(tok)
            worklist.append(tok)

    for container in containers:
        for child in container.children:
            if child.dep_ in ("prep", "conj"):
                _add_prep(child)
            elif child.dep_ == "advmod" and child.lower_ == "back":
                for sub in child.children:
                    if sub.dep_ == "prep":
                        _add_prep(sub)

    # Expand coordinated prepositions (e.g. "from CLOSED to OPEN and from OPEN to CLOSED"),
    # "back to" adverbial chains, and 'to'/'into' attached under 'from' or its pobj.
    idx = 0
    while idx < len(worklist):
        prep = worklist[idx]
        idx += 1
        pobj = _prep_object(prep)
        extra_parents = [prep] + ([pobj] if pobj is not None else [])
        for parent in extra_parents:
            for child in parent.children:
                if child.dep_ in ("prep", "conj"):
                    _add_prep(child)
                elif child.dep_ == "advmod" and child.lower_ == "back":
                    for sub in child.children:
                        if sub.dep_ == "prep":
                            _add_prep(sub)
    from_preps.sort(key=lambda t: t.i)
    to_preps.sort(key=lambda t: t.i)
    return from_preps, to_preps


def _collect_infinitive_state_targets(doc, verb, immutable_indices, code_indices):
    """Catches 'to OPEN' misparsed as infinitive PART/aux + VERB/advcl|xcomp."""
    targets = []
    for child in verb.children:
        if child.i in immutable_indices or child.dep_ not in ("advcl", "xcomp", "ccomp"):
            continue
        has_to_aux = any(
            sub.lower_ == "to"
            and sub.dep_ == "aux"
            and sub.i == child.i - 1
            and sub.i not in immutable_indices
            for sub in child.children
        )
        if has_to_aux and _is_state_token(doc, child, code_indices):
            targets.append(child)
    targets.sort(key=lambda t: t.i)
    return targets


def _extract_ears_while_state(doc, while_tok, code_indices):
    """Extracts a state token from an EARS 'while <state>' clause, or None."""
    head = while_tok.head
    # Elliptical "While in CODE, ..." / "While in the OPEN state, ..."
    if head.lower_ == "in" and head.pos_ == "ADP":
        pobj = _prep_object(head)
        if pobj is not None:
            return _state_candidate_from_np(doc, pobj, code_indices)
        return None
    # Bare EARS "While OPEN, ..." / "While CODE, ..." where while_tok.head is the state token.
    direct = _state_candidate_from_np(doc, head, code_indices)
    if direct is not None:
        return direct
    if head.pos_ not in ("AUX", "VERB") or head.lemma_.lower() not in _EARS_WHILE_STATE_VERBS:
        return None
    for child in head.children:
        if child.dep_ == "prep" and child.lower_ == "in":
            pobj = _prep_object(child)
            if pobj is not None:
                cand = _state_candidate_from_np(doc, pobj, code_indices)
                if cand is not None:
                    return cand
    # "While the circuit is OPEN" / "While the breaker is HALF_OPEN"
    for child in head.children:
        if child.dep_ in ("acomp", "attr", "oprd", "dobj", "obj"):
            cand = _state_candidate_from_np(doc, child, code_indices)
            if cand is not None:
                return cand
    return None


_SPATIAL_MOVE_VERBS = {"move", "go", "pass", "fall"}
_STATE_CONTAINER_NOUNS = {"state", "status", "phase", "stage", "mode"}


def _has_non_state_determiner(token):
    if token.lemma_.lower() in _STATE_CONTAINER_NOUNS:
        return False
    return any(child.dep_ in ("det", "poss") for child in token.children)


def _is_spatial_non_state_move(doc, verb, from_obj, to_obj, resolved_from, resolved_to, code_indices):
    """Rejects spatial moves like 'move the key from the drawer to the vault'."""
    if verb.lemma_.lower() not in _SPATIAL_MOVE_VERBS:
        return False
    if _is_state_token(doc, resolved_from, code_indices) or _is_state_token(doc, resolved_to, code_indices):
        return False
    return _has_non_state_determiner(from_obj) or _has_non_state_determiner(to_obj)

def _has_state_noun_context(tok):
    """Reports whether tok or its local NP head/children include a state container noun."""
    if tok is None:
        return False
    if tok.lemma_.lower() in _STATE_CONTAINER_NOUNS:
        return True
    if tok.head != tok and tok.head.lemma_.lower() in _STATE_CONTAINER_NOUNS:
        return True
    return any(c.lemma_.lower() in _STATE_CONTAINER_NOUNS for c in tok.children)


def extract_state_transitions(doc, immutable_spans=(), code_spans=None):
    """Extracts per-Sentence state-transition span primitives in syntaxText coordinates."""
    immutable_indices = guarded_token_indices(doc, immutable_spans)
    if code_spans is not None:
        code_ranges = normalize_code_spans(doc, code_spans)
        code_indices = guarded_token_indices(doc, code_ranges)
    else:
        code_indices = {tok.i for tok in doc if tok.text == "CODE"}


    from_to = []
    to_state = []
    ears_while = []
    lifecycle_ops = []

    consumed_verbs = set()
    numeric_from_to_verbs = set()

    # 1. Explicit from <X> to/into <Y> and to/into <STATE> on state-transition verbs.
    for verb in doc:
        if verb.i in immutable_indices or not _is_state_transition_verb(verb, _STATE_FROM_TO_VERBS):
            continue
        from_preps, to_preps = _collect_verb_preps(verb, immutable_indices)
        inf_targets = _collect_infinitive_state_targets(doc, verb, immutable_indices, code_indices)

        matched_from_to = False
        if from_preps:
            used_to_indices = set()
            for fp_idx, fp in enumerate(from_preps):
                next_from_i = from_preps[fp_idx + 1].i if fp_idx + 1 < len(from_preps) else len(doc)
                from_obj = _prep_object(fp)
                if from_obj is None:
                    continue
                to_obj = None
                for tp in to_preps:
                    if fp.i < tp.i < next_from_i and tp.i not in used_to_indices:
                        cand_to = _prep_object(tp)
                        if cand_to is not None:
                            to_obj = cand_to
                            used_to_indices.add(tp.i)
                            break
                if to_obj is None:
                    for inf in inf_targets:
                        if fp.i < inf.i < next_from_i and inf.i not in used_to_indices:
                            to_obj = inf
                            used_to_indices.add(inf.i)
                            break
                if to_obj is not None:
                    if _is_numeric_target(doc, from_obj, code_indices) or _is_numeric_target(doc, to_obj, code_indices):
                        numeric_from_to_verbs.add(verb.i)
                    else:
                        resolved_from = _from_to_target(doc, from_obj, code_indices)
                        resolved_to = _from_to_target(doc, to_obj, code_indices)
                        if not _is_spatial_non_state_move(doc, verb, from_obj, to_obj, resolved_from, resolved_to, code_indices):
                            entry = {
                                "from": _from_to_span_dict(doc, resolved_from, code_indices),
                                "to": _from_to_span_dict(doc, resolved_to, code_indices),
                            }
                            if _has_state_noun_context(from_obj) or _has_state_noun_context(to_obj):
                                entry["has_state_noun"] = True
                            from_to.append(entry)
                            consumed_verbs.add(verb.i)
                    matched_from_to = True
        if matched_from_to or verb.i in numeric_from_to_verbs:
            continue
        if not _is_state_transition_verb(verb, _STATE_TO_ONLY_VERBS):
            continue
        lemma = verb.lemma_.lower()
        if lemma == "fall" and _has_particle(verb, "back"):
            continue
        if lemma == "return" and any(
            child.dep_ in ("dobj", "obj") and child.lower_ not in _REFLEXIVE_PRONOUNS
            for child in verb.children
        ):
            continue

        to_candidate = None
        to_has_state_noun = False
        for tp in to_preps:
            obj = _prep_object(tp)
            if obj is None or _is_numeric_target(doc, obj, code_indices):
                continue
            cand = _state_candidate_from_np(doc, obj, code_indices)
            if cand is not None:
                to_candidate = cand
                to_has_state_noun = _has_state_noun_context(obj) or _has_state_noun_context(cand)
                break
        if to_candidate is None and inf_targets:
            to_candidate = inf_targets[0]
            to_has_state_noun = _has_state_noun_context(to_candidate)
        if to_candidate is not None:
            entry = {"to": _span_dict(doc, to_candidate, code_indices)}
            if to_has_state_noun:
                entry["has_state_noun"] = True
            to_state.append(entry)
            consumed_verbs.add(verb.i)
    # 2. EARS state-driven while guards.
    for tok in doc:
        if tok.i in immutable_indices or tok.lower_ != "while" or tok.dep_ != "mark":
            continue
        state_tok = _extract_ears_while_state(doc, tok, code_indices)
        if state_tok is not None:
            ears_while.append({"state": _span_dict(doc, state_tok, code_indices)})

    # 3. Standalone lifecycle predicates anchored to a code_span or uppercase state token.
    for verb in doc:
        if (
            verb.i in immutable_indices
            or verb.i in consumed_verbs
            or verb.i in numeric_from_to_verbs
            or verb.pos_ != "VERB"
            or verb.lemma_.lower() not in _STATE_LIFECYCLE_VERBS
        ):
            continue
        for child in verb.children:
            if child.i in immutable_indices:
                continue
            if child.dep_ not in _LIFECYCLE_OBJ_DEPS and not (
                child.dep_ in ("advmod", "acomp", "oprd", "advcl") and child.i > verb.i
            ):
                continue
            if any(sub.dep_ == "poss" for sub in child.children):
                continue
            if _is_numeric_target(doc, child, code_indices):
                continue
            cand = _state_candidate_from_np(doc, child, code_indices)
            if cand is not None:
                if any(sub.dep_ == "poss" for sub in cand.children):
                    continue
                entry = {"state": _span_dict(doc, cand, code_indices)}
                if verb.lemma_.lower() == "exit":
                    entry["exit"] = True
                lifecycle_ops.append(entry)
                break

    return {
        "from_to": from_to,
        "to_state": to_state,
        "ears_while": ears_while,
        "lifecycle_ops": lifecycle_ops,
    }


_INTERACTION_VERBS = {
    "send",
    "route",
    "forward",
    "publish",
    "emit",
    "call",
    "invoke",
    "query",
    "read",
    "write",
    "store",
    "persist",
    "enqueue",
    "consume",
    "return",
    "respond",
    "notify",
    "trigger",
    "authenticate",
    "delegate",
    "contain",
    "host",
    "deploy",
    "dispatch",
    "redirect",
    "deliver",
    "exchange",
    "subscribe",
    "submit",
    "click",
    "approve",
    "render",
    "exhaust",
    "update",
}

_INTERACTION_LEMMA_ALIASES = {
    "rout": "route",
}

_INTERACTION_PREPS = {
    "to",
    "into",
    "via",
    "from",
    "in",
    "on",
    "through",
    "with",
    "for",
    "across",
    "inside",
}

_OBJ_ATTACHED_PREPS = {
    "to",
    "into",
    "from",
    "via",
    "through",
}

_EXTRAPOSITION_PASSIVE_VERBS = {
    "decide",
    "recommend",
    "plan",
    "agree",
    "propose",
    "suggest",
    "determine",
    "prefer",
    "require",
    "intend",
    "advise",
    "expect",
    "assume",
    "believe",
    "consider",
    "report",
    "confirm",
    "note",
    "state",
    "conclude",
    "choose",
    "elect",
    "resolve",
}

_EXTRAPOSITION_ACTIVE_VERBS = {
    "help",
    "suffice",
    "matter",
    "take",
    "cost",
    "hurt",
    "pay",
}
_INTERACTION_NP_LOCAL_DEPS = {
    "compound",
    "amod",
    "det",
    "poss",
    "nummod",
    "nmod",
    "flat",
    "fixed",
    "case",
    "predet",
    "npadvmod",
}

_RELATIVE_PRONOUN_TAGS = {"WDT", "WP", "WP$"}
_RELATIVE_PRONOUN_WORDS = {"which", "that", "who", "whom", "whose"}
_ANAPHORIC_SUBJECT_PRONOUNS = {"it", "they"}
_PCOMP_CONTROL_PREPS = {"before", "after", "while", "by", "without", "upon"}
_NON_PREDICATE_VERB_DEPS = {"amod", "compound", "nmod", "aux", "auxpass"}


def _np_span(head):
    """Returns character span for a head noun and its local nominal modifiers."""
    tokens = [head]
    stack = [head]
    seen = {head.i}
    while stack:
        cur = stack.pop()
        for child in cur.children:
            if child.i in seen:
                continue
            if child.dep_ in _INTERACTION_NP_LOCAL_DEPS:
                seen.add(child.i)
                tokens.append(child)
                stack.append(child)
    start = min(tok.idx for tok in tokens)
    end = max(tok.idx + len(tok.text) for tok in tokens)
    return {"start": start, "end": end}


def _expand_conjuncts(token):
    """Returns token and all coordinated conj siblings in document order."""
    result = [token]
    seen = {token.i}
    queue = [token]
    while queue:
        cur = queue.pop(0)
        for child in cur.children:
            if child.dep_ == "conj" and child.i not in seen:
                seen.add(child.i)
                result.append(child)
                queue.append(child)
    result.sort(key=lambda tok: tok.i)
    return result


def _direct_interaction_subject(verb):
    """Returns (subject_tokens, is_pronoun) for a verb's direct subject, or None."""
    subj = next(
        (c for c in verb.children if c.dep_ in ("nsubj", "nsubjpass")),
        None,
    )
    if subj is None:
        return None
    if verb.dep_ == "relcl" and (
        subj.tag_ in _RELATIVE_PRONOUN_TAGS or subj.lower_ in _RELATIVE_PRONOUN_WORDS
    ):
        if verb.head.i != verb.i and verb.head.pos_ in ("NOUN", "PROPN"):
            return (_expand_conjuncts(verb.head), False)
        return ([], False)
    if subj.lower_ in _ANAPHORIC_SUBJECT_PRONOUNS:
        return ([], True)
    return (_expand_conjuncts(subj), False)

def _is_passive_verb(verb):
    """Reports whether verb is passive directly or via a coordinated passive head."""
    if any(c.dep_ in ("auxpass", "nsubjpass") for c in verb.children):
        return True
    if verb.tag_ != "VBN" or any(c.dep_ == "nsubj" for c in verb.children):
        return False
    cur = verb
    visited = {cur.i}
    while cur.dep_ == "conj" and cur.head.i != cur.i and cur.head.i not in visited:
        cur = cur.head
        visited.add(cur.i)
        if any(c.dep_ in ("auxpass", "nsubjpass") for c in cur.children):
            return True
    return False


def _direct_agent_of(verb):
    """Returns the 'by'-agent tokens directly attached to a passive verb, or None."""
    if not _is_passive_verb(verb):
        return None
    for child in verb.children:
        if child.dep_ == "agent" or (child.dep_ == "prep" and child.lower_ == "by"):
            pobj = next((c for c in child.children if c.dep_ == "pobj"), None)
            if pobj is not None:
                return _expand_conjuncts(pobj)
    return None


def _passive_agent_of(verb):
    """Returns logical subject tokens from a passive verb's 'by' agent (or a shared trailing passive conjunct's agent)."""
    direct = _direct_agent_of(verb)
    if direct is not None:
        return direct
    if not _is_passive_verb(verb):
        return None
    for sibling in _expand_conjuncts(verb):
        if sibling.i == verb.i:
            continue
        if any(c.dep_ in ("nsubj", "nsubjpass") or c.dep_ in AUX_DEPS for c in sibling.children):
            continue
        agent = _direct_agent_of(sibling)
        if agent is not None:
            return agent
    return None


def _passive_patient_tokens(verb):
    """Returns nsubjpass tokens for a passive verb, inheriting from a governing passive conj head when omitted."""
    patients = []
    for child in verb.children:
        if child.dep_ == "nsubjpass":
            patients.extend(_expand_conjuncts(child))
    if patients:
        return patients
    cur = verb
    visited = {cur.i}
    while cur.dep_ == "conj" and cur.head.i != cur.i and cur.head.i not in visited:
        cur = cur.head
        visited.add(cur.i)
        for child in cur.children:
            if child.dep_ == "nsubjpass":
                patients.extend(_expand_conjuncts(child))
        if patients:
            return patients
    return patients


def _is_extraposed_it_head(head, xcomp_verb):
    """Reports whether head has a dummy/extraposed 'it' subject for an xcomp infinitive."""
    subj = next((c for c in head.children if c.dep_ in ("nsubj", "nsubjpass")), None)
    if subj is None or subj.lower_ != "it":
        return False
    has_infinitive_to = any(c.dep_ == "aux" and c.lower_ == "to" for c in xcomp_verb.children)
    if not has_infinitive_to:
        return False
    if any(
        c.dep_ == "acomp" or (c.dep_ == "oprd" and c.pos_ == "ADJ")
        for c in head.children
    ):
        return True
    lemma = head.lemma_.lower()
    if any(c.dep_ in ("auxpass", "nsubjpass") for c in head.children) and lemma in _EXTRAPOSITION_PASSIVE_VERBS:
        return True
    if lemma in _EXTRAPOSITION_ACTIVE_VERBS:
        return True
    return False


def _resolve_interaction_subjects(verb):
    """Resolves logical subject tokens for an interaction verb."""
    agent = _passive_agent_of(verb)
    if agent is not None:
        return (agent, False, True)

    direct = _direct_interaction_subject(verb)
    if direct is not None:
        return (direct[0], direct[1], False)

    cur = verb
    visited = {cur.i}
    while cur.head.i != cur.i and cur.head.i not in visited:
        if cur.dep_ == "conj":
            cur = cur.head
        elif (
            cur.dep_ == "pcomp"
            and cur.head.dep_ == "prep"
            and cur.head.lower_ in _PCOMP_CONTROL_PREPS
            and cur.head.head.i != cur.head.i
        ):
            cur = cur.head.head
        elif cur.dep_ == "advcl" and cur.head.pos_ == "VERB":
            cur = cur.head
        elif cur.dep_ == "xcomp" and cur.head.pos_ == "VERB":
            if _is_extraposed_it_head(cur.head, cur):
                return ([], False, False)
            patients = _passive_patient_tokens(cur.head)
            if patients:
                if len(patients) == 1 and patients[0].lower_ in _ANAPHORIC_SUBJECT_PRONOUNS:
                    return ([], True, False)
                return (patients, False, False)
            obj_child = next(
                (c for c in cur.head.children if c.dep_ in ("dobj", "obj") and c.i < cur.i),
                None,
            )
            if obj_child is not None:
                if obj_child.lower_ in _ANAPHORIC_SUBJECT_PRONOUNS:
                    return ([], True, False)
                return (_expand_conjuncts(obj_child), False, False)
            cur = cur.head
        elif cur.dep_ == "acl" and cur.head.pos_ in ("NOUN", "PROPN"):
            return (_expand_conjuncts(cur.head), False, False)
        else:
            break
        visited.add(cur.i)
        agent = _passive_agent_of(cur)
        if agent is not None:
            return (agent, False, True)
        direct = _direct_interaction_subject(cur)
        if direct is not None:
            return (direct[0], direct[1], False)
    return ([], False, False)

def _append_unique_span(spans, seen, span):
    key = (span["start"], span["end"])
    if key not in seen:
        seen.add(key)
        spans.append(span)


def _collect_prep_recipients(token, recipient_spans, seen_recipients, allowed_preps=_INTERACTION_PREPS):
    for child in token.children:
        if (
            child.dep_ == "prep"
            or (child.dep_ == "dative" and child.pos_ == "ADP")
        ) and child.lower_ in allowed_preps:
            for pobj in child.children:
                if pobj.dep_ == "pobj":
                    for item in _expand_conjuncts(pobj):
                        _append_unique_span(recipient_spans, seen_recipients, _np_span(item))

def extract_entity_interactions(doc, immutable_spans=()):
    """Extracts directed predicate-argument interaction frames in syntaxText coordinates."""
    if not doc or not doc.text.strip():
        return []
    immutable_indices = guarded_token_indices(doc, immutable_spans)
    interactions = []
    pred_group = 0
    for verb in doc:
        if verb.i in immutable_indices:
            continue
        if verb.pos_ != "VERB" or verb.dep_ in _NON_PREDICATE_VERB_DEPS:
            continue
        lemma = verb.lemma_.lower()
        lemma = _INTERACTION_LEMMA_ALIASES.get(lemma, lemma)
        if lemma not in _INTERACTION_VERBS:
            continue

        subj_tokens, subj_pronoun, passive_agent_used = _resolve_interaction_subjects(verb)
        if not subj_tokens and not subj_pronoun:
            continue

        object_spans = []
        seen_objects = set()
        recipient_spans = []
        seen_recipients = set()

        obj_tokens = []
        if passive_agent_used:
            for item in _passive_patient_tokens(verb):
                obj_tokens.append(item)
                _append_unique_span(object_spans, seen_objects, _np_span(item))
        for child in verb.children:
            if child.dep_ in ("dobj", "obj") or (child.dep_ == "dative" and child.pos_ != "ADP"):
                for item in _expand_conjuncts(child):
                    obj_tokens.append(item)
                    _append_unique_span(object_spans, seen_objects, _np_span(item))

        _collect_prep_recipients(verb, recipient_spans, seen_recipients, _INTERACTION_PREPS)
        for obj_tok in obj_tokens:
            _collect_prep_recipients(obj_tok, recipient_spans, seen_recipients, _OBJ_ATTACHED_PREPS)
        for child in verb.children:
            if child.dep_ in ("prt", "advmod"):
                _collect_prep_recipients(child, recipient_spans, seen_recipients, _INTERACTION_PREPS)

        if not object_spans and not recipient_spans:
            continue

        if subj_pronoun:
            interactions.append(
                {
                    "predicate": lemma,
                    "subject_span": None,
                    "subject_pronoun": True,
                    "object_spans": object_spans,
                    "recipient_spans": recipient_spans,
                }
            )
        else:
            group_id = 0
            if len(subj_tokens) > 1:
                pred_group += 1
                group_id = pred_group
            for subj_tok in subj_tokens:
                entry = {
                    "predicate": lemma,
                    "subject_span": _np_span(subj_tok),
                    "subject_pronoun": False,
                    "object_spans": list(object_spans),
                    "recipient_spans": list(recipient_spans),
                }
                if group_id > 0:
                    entry["predicate_group"] = group_id
                interactions.append(entry)
    return interactions


def analyse(doc, immutable_spans=(), gliner_model=None, code_spans=None):
    """Returns the Sentence's result as the protocol describes it."""
    inline_enumerations = find_inline_enumerations(doc, immutable_spans)
    action_units = count_action_units(doc, immutable_spans)
    control_flow = extract_control_flow(doc, immutable_spans, code_spans=code_spans)
    state_transitions = extract_state_transitions(doc, immutable_spans, code_spans=code_spans)
    entity_interactions = extract_entity_interactions(doc, immutable_spans)
    heads = t_unit_heads(doc)
    result = {
        "fragment": not heads,
        "t_units": [],
        "action_units": action_units,
        "inline_enumerations": inline_enumerations,
        "nsubj_span": root_nsubj_span(doc),
        "control_flow": control_flow,
        "state_transitions": state_transitions,
        "entity_interactions": entity_interactions,
    }
    if gliner_model is not None:
        try:
            if doc.text.strip():
                raw_entities = gliner_model.predict_entities(
                    doc.text,
                    GLINER_LABELS,
                    threshold=GLINER_THRESHOLD,
                )
                result["entities"] = _format_gliner_entities(
                    doc, raw_entities, code_spans=code_spans
                )
            else:
                result["entities"] = []
        except Exception as err:
            result["gliner_error"] = str(err).strip() or type(err).__name__
    if not heads:
        return result

    head_ids = {head.i for head in heads}
    clauses = {head.i: 0 for head in heads}
    for token in doc:
        if not is_clause(token):
            continue
        owner = nearest_head(token, head_ids)
        if owner is not None:
            clauses[owner.i] += 1

    # Each token belongs to exactly one T-unit: the nearest head above it.
    owner_of = {}
    for head in heads:
        for token in own_tokens(head, head_ids):
            owner_of[token.i] = head.i

    t_units = []
    for head in sorted(heads, key=lambda token: token.i):
        # The span is the longest run of the head's own tokens that contains the
        # head, so tokens of another T-unit inside the sentence are never covered.
        first = last = head.i
        while owner_of.get(first - 1) == head.i:
            first -= 1
        while owner_of.get(last + 1) == head.i:
            last += 1
        tokens = doc[first : last + 1]
        start = min(token.idx for token in tokens)
        end = max(token.idx + len(token.text) for token in tokens)
        t_units.append({"clauses": clauses[head.i], "start": start, "end": end})
    result["fragment"] = False
    result["t_units"] = t_units
    return result




@contextlib.contextmanager
def _skip_weight_init():
    """Skip initializers for parameters that the saved weights replace."""
    import torch

    initializers = tuple(
        (torch.nn.init, name)
        for name in ("normal_", "uniform_", "kaiming_uniform_", "xavier_uniform_", "zeros_", "ones_")
    ) + ((torch.Tensor, "normal_"),)
    originals = [(owner, name, getattr(owner, name)) for owner, name in initializers]
    skip_init = lambda tensor, *args, **kwargs: tensor
    try:
        for owner, name, _ in originals:
            setattr(owner, name, skip_init)
        yield
    finally:
        for owner, name, original in originals:
            setattr(owner, name, original)


def _inference_mode():
    if "torch" in sys.modules:
        return sys.modules["torch"].inference_mode()
    return contextlib.nullcontext()


_STAGING_COPY_NOTED = False
# Staging dirs older than this are leftovers from a crashed or locked-out load.
_STAGING_STALE_SECONDS = 3600
# Only Windows stages beside the model cache: without symlink privilege it needs
# same-volume hardlinks. Elsewhere symlinks work from the default temp dir.
_STAGE_BESIDE_CACHE = sys.platform == "win32"


def _staging_root(snapshot_dir):
    """Returns the staging dir on the snapshot's volume, or None to use the default temp dir.

    The dir sits beside the hub cache (snapshots/<rev> -> repo -> hub -> parent), so
    hardlinks into it stay on one volume and HF cache scans never see it. Off
    Windows it returns None, so nothing is left beside the cache.
    """
    if not _STAGE_BESIDE_CACHE:
        return None
    hub_parent = os.path.dirname(
        os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(snapshot_dir))))
    )
    # The <cache>/sesame-street-reader-staging folder persists on purpose: it keeps staging on the blobs' volume for hardlinks.
    root = os.path.join(hub_parent, "sesame-street-reader-staging")
    try:
        os.makedirs(root, exist_ok=True)
    except OSError:
        return None
    return root


def _sweep_stale_staging(root):
    """Best-effort removal of tmp* staging dirs older than _STAGING_STALE_SECONDS."""
    import shutil

    cutoff = time.time() - _STAGING_STALE_SECONDS
    try:
        with os.scandir(root) as entries:
            stale = [
                entry.path
                for entry in entries
                if entry.name.startswith("tmp")
                and entry.is_dir(follow_symlinks=False)
                and entry.stat(follow_symlinks=False).st_mtime < cutoff
            ]
    except OSError:
        return
    for path in stale:
        try:
            shutil.rmtree(path, ignore_errors=True)
        except OSError:
            pass


@contextlib.contextmanager
def _staging_dir(snapshot_dir):
    """Yields a fresh staging dir, beside the cache when possible, and never fails on cleanup.

    A Windows sharing violation or antivirus lock on a staged file must not
    discard a model that already loaded, so cleanup errors are ignored.
    """
    import shutil
    import tempfile

    path = None
    root = _staging_root(snapshot_dir)
    if root:
        _sweep_stale_staging(root)
        try:
            path = tempfile.mkdtemp(dir=root)
        except OSError:
            path = None
    if path is None:
        path = tempfile.mkdtemp()
    try:
        yield path
    finally:
        try:
            shutil.rmtree(path, ignore_errors=True)
        except OSError:
            pass


def _stage_entry(src, dst):
    """Places one snapshot entry at dst: symlink, else hardlink, else copy."""
    global _STAGING_COPY_NOTED
    try:
        os.symlink(src, dst)
        return
    except (OSError, NotImplementedError):
        pass
    # HF snapshot entries are symlinks into ../../blobs; link the resolved blob,
    # never the symlink itself (Windows links the reparse point, not its target).
    real = os.path.realpath(src)
    if not os.path.isdir(real):
        try:
            os.link(real, dst)
            return
        except (OSError, NotImplementedError):
            pass
    import shutil

    if not _STAGING_COPY_NOTED:
        _STAGING_COPY_NOTED = True
        print(
            "sidecar: cannot link GLiNER model files; copying them instead (slower)",
            file=sys.stderr,
            flush=True,
        )
    if os.path.isdir(real):
        shutil.copytree(real, dst)
    else:
        shutil.copy2(real, dst)


def load_gliner():
    """Loads the pinned GLiNER and DeBERTa snapshots only from the local cache."""
    os.environ["HF_HUB_OFFLINE"] = "1"
    os.environ["TRANSFORMERS_OFFLINE"] = "1"
    try:
        cache_dir = _apply_model_cache_env()
        from huggingface_hub import snapshot_download

        cache_kwargs = {"cache_dir": os.path.join(cache_dir, "hub")} if cache_dir else {}
        gliner_dir = snapshot_download(
            GLINER_MODEL,
            revision=GLINER_REVISION,
            local_files_only=True,
            **cache_kwargs,
        )
        gliner_dir = os.path.abspath(gliner_dir)
        deberta_dir = os.path.abspath(
            snapshot_download(
                DEBERTA_MODEL,
                revision=DEBERTA_REVISION,
                local_files_only=True,
                **cache_kwargs,
            )
        )
        from gliner import GLiNER

        with _staging_dir(gliner_dir) as model_dir:
            with os.scandir(gliner_dir) as entries:
                for entry in entries:
                    if entry.name == "gliner_config.json":
                        continue
                    _stage_entry(entry.path, os.path.join(model_dir, entry.name))
            with open(
                os.path.join(gliner_dir, "gliner_config.json"),
                encoding="utf-8",
            ) as source:
                config = json.load(source)
            config["model_name"] = deberta_dir
            with open(
                os.path.join(model_dir, "gliner_config.json"),
                "w",
                encoding="utf-8",
            ) as target:
                json.dump(config, target)
            with contextlib.redirect_stdout(sys.stderr), _skip_weight_init():
                model = GLiNER.from_pretrained(
                    model_dir,
                    local_files_only=True,
                )
        return model, ""
    except Exception as err:
        return None, (
            "could not load pinned GLiNER model %s at revision %s: %s; "
            "run sesame-street-reader sidecar install to pre-fetch it"
            % (GLINER_MODEL, GLINER_REVISION, err)
        )






def own_tokens(head, head_ids):
    """Yields the tokens under head, leaving out the subtrees of other T-unit heads."""
    stack = [head]
    while stack:
        token = stack.pop()
        yield token
        for child in token.children:
            if child.i not in head_ids:
                stack.append(child)


def load_pipeline():
    import spacy

    with _skip_weight_init():
        return spacy.load(MODEL, exclude=EXCLUDED)


def validate_immutable_spans(sentences, immutable_spans):
    """Checks the per-Sentence JSON shape without validating offset bounds."""
    if not isinstance(immutable_spans, list) or len(immutable_spans) != len(sentences):
        raise ValueError('"immutable_spans" must be a list with one list per sentence')
    for sentence_spans in immutable_spans:
        if not isinstance(sentence_spans, list):
            raise ValueError('each "immutable_spans" entry must be a list')
        for span in sentence_spans:
            if not isinstance(span, dict):
                raise ValueError("each immutable span must be an object")
            start = span.get("start")
            end = span.get("end")
            if (
                not isinstance(start, int)
                or isinstance(start, bool)
                or not isinstance(end, int)
                or isinstance(end, bool)
            ):
                raise ValueError('immutable span "start" and "end" must be integers')
    return immutable_spans


def validate_code_spans(sentences, code_spans):
    """Checks each per-Sentence Code Span range and its character bounds."""
    if not isinstance(code_spans, list) or len(code_spans) != len(sentences):
        raise ValueError('"code_spans" must be a list with one list per sentence')
    for sentence, sentence_spans in zip(sentences, code_spans):
        if not isinstance(sentence_spans, list):
            raise ValueError('each "code_spans" entry must be a list')
        for span in sentence_spans:
            if not isinstance(span, dict):
                raise ValueError("each code span must be an object")
            start = span.get("start")
            end = span.get("end")
            if (
                not isinstance(start, int)
                or isinstance(start, bool)
                or not isinstance(end, int)
                or isinstance(end, bool)
            ):
                raise ValueError('code span "start" and "end" must be integers')
            if start < 0 or start >= end or end > len(sentence):
                raise ValueError(
                    'code span "start" and "end" must satisfy 0 <= start < end <= sentence length'
                )
    return code_spans


def normalize_code_spans(doc, spans):
    """Returns merged, valid Code Span ranges in document coordinates."""
    if not isinstance(spans, list):
        raise ValueError('"code_spans" entry must be a list')
    text_len = len(doc.text)
    ranges = []
    for item in spans:
        if not isinstance(item, dict):
            raise ValueError("each code span must be an object")
        start = item.get("start")
        end = item.get("end")
        if (
            not isinstance(start, int)
            or isinstance(start, bool)
            or not isinstance(end, int)
            or isinstance(end, bool)
        ):
            raise ValueError('code span "start" and "end" must be integers')
        if start < 0 or start >= end or end > text_len:
            raise ValueError(
                'code span "start" and "end" must satisfy 0 <= start < end <= sentence length'
            )
        ranges.append((start, end))

    merged = []
    for start, end in sorted(ranges):
        if merged and start <= merged[-1][1]:
            merged[-1] = (merged[-1][0], max(merged[-1][1], end))
        else:
            merged.append((start, end))
    return merged


def normalize_immutable_spans(doc, spans):
    """Returns valid, non-overlapping character ranges without changing the Doc."""
    text_len = len(doc.text)
    ordered = sorted(spans, key=lambda span: (span["start"], -(span["end"] - span["start"])))
    normalized = []
    previous_end = -1
    for item in ordered:
        start, end = item["start"], item["end"]
        if start < 0 or end > text_len or start >= end or start < previous_end:
            continue
        normalized.append((start, end))
        previous_end = end
    return normalized


def immutable_span_for_token(token, immutable_spans):
    """Returns the guarded character range overlapping token, if any."""
    token_start = token.idx
    token_end = token_start + len(token.text)
    for start, end in immutable_spans:
        if token_start < end and start < token_end:
            return (start, end)
    return None


def _populate_gliner_results(
    docs, results, gliner_model, code_spans, budget_seconds, batch_size, start_time
):
    nonempty = []
    for idx, doc in enumerate(docs):
        if doc.text.strip():
            nonempty.append((idx, doc))
        else:
            results[idx]["entities"] = []
    if not nonempty:
        return

    use_batch = hasattr(gliner_model, "batch_predict_entities")
    step = max(1, int(batch_size)) if use_batch else 1
    if use_batch and len(nonempty) > step:
        nonempty.sort(key=lambda item: len(item[1].text))

    for pos in range(0, len(nonempty), step):
        if budget_seconds is not None and (time.monotonic() - start_time) >= budget_seconds:
            for rem_idx, _ in nonempty[pos:]:
                results[rem_idx]["gliner_error"] = "GLiNER batch time budget exceeded"
            return
        chunk = nonempty[pos : pos + step]
        if use_batch:
            try:
                with _inference_mode():
                    raw_batches = gliner_model.batch_predict_entities(
                        [doc.text for _, doc in chunk],
                        GLINER_LABELS,
                        threshold=GLINER_THRESHOLD,
                    )
                if len(raw_batches) != len(chunk):
                    raise ValueError(
                        "GLiNER batch returned %d results for %d sentences"
                        % (len(raw_batches), len(chunk))
                    )
                for (idx, doc), raw_entities in zip(chunk, raw_batches):
                    sentence_code_spans = code_spans[idx] if code_spans is not None else None
                    results[idx]["entities"] = _format_gliner_entities(
                        doc, raw_entities, code_spans=sentence_code_spans
                    )
            except Exception as err:
                message = str(err).strip() or type(err).__name__
                for idx, _ in chunk:
                    results[idx]["gliner_error"] = message
        else:
            idx, doc = chunk[0]
            try:
                with _inference_mode():
                    raw_entities = gliner_model.predict_entities(
                        doc.text,
                        GLINER_LABELS,
                        threshold=GLINER_THRESHOLD,
                    )
                sentence_code_spans = code_spans[idx] if code_spans is not None else None
                results[idx]["entities"] = _format_gliner_entities(
                    doc, raw_entities, code_spans=sentence_code_spans
                )
            except Exception as err:
                results[idx]["gliner_error"] = str(err).strip() or type(err).__name__


def parse(
    nlp,
    sentences,
    immutable_spans=None,
    gliner_model=None,
    gliner_budget_seconds=GLINER_TIME_BUDGET_SECONDS,
    gliner_batch_size=GLINER_BATCH_SIZE,
    code_spans=None,
):
    batch_start = time.monotonic()
    if immutable_spans is None:
        immutable_spans = [[] for _ in sentences]
    else:
        immutable_spans = validate_immutable_spans(sentences, immutable_spans)
    if code_spans is None:
        code_spans = [None for _ in sentences]
    else:
        code_spans = validate_code_spans(sentences, code_spans)
    docs = []
    results = []
    with _inference_mode():
        nonempty_docs = iter(nlp.pipe([sentence for sentence in sentences if sentence.strip()]))
        for sentence, spans, sentence_code_spans in zip(sentences, immutable_spans, code_spans):
            doc = next(nonempty_docs) if sentence.strip() else nlp.make_doc(sentence)
            docs.append(doc)
            guarded = normalize_immutable_spans(doc, spans)
            results.append(
                analyse(doc, immutable_spans=guarded, gliner_model=None, code_spans=sentence_code_spans)
            )
    if gliner_model is not None:
        _populate_gliner_results(
            docs,
            results,
            gliner_model,
            code_spans=code_spans,
            budget_seconds=gliner_budget_seconds,
            batch_size=gliner_batch_size,
            start_time=batch_start,
        )
    return results







def _is_peer_disconnected(conn):
    """Check whether the peer can still receive a reply, even after SHUT_WR."""
    try:
        if hasattr(select, "kqueue"):
            try:
                kq = select.kqueue()
            except OSError:
                # Failure to allocate a monitor says nothing about the peer.
                return False
            try:
                watch = select.kevent(
                    conn.fileno(), filter=select.KQ_FILTER_WRITE,
                    flags=select.KQ_EV_ADD | select.KQ_EV_ONESHOT,
                )
                kq.control([watch], 0, 0)
                return any(event.flags & select.KQ_EV_EOF for event in kq.control(None, 1, 0))
            finally:
                kq.close()
        if hasattr(select, "poll"):
            hangup = select.POLLHUP | select.POLLERR | select.POLLNVAL
            poller = select.poll()
            poller.register(conn, hangup)
            return any(events & hangup for _, events in poller.poll(0))
        return False
    except (OSError, ValueError):
        return True


def serve(
    stdin, stdout, nlp, gliner_model=None, parse_lock=None, stop_event=None,
    *, queue_timeout=DEFAULT_QUEUE_TIMEOUT, conn=None,
):
    """Answer requests until input closes or the connection is cancelled."""

    def send(message):
        stdout.write((json.dumps(message) + "\n").encode("utf-8"))
        stdout.flush()

    def cancelled():
        return (
            (stop_event is not None and stop_event.is_set())
            or (conn is not None and _is_peer_disconnected(conn))
        )

    while True:
        if stop_event is not None and stop_event.is_set():
            return
        raw = stdin.readline()
        if not raw:
            return
        request_id = None
        try:
            request = json.loads(raw.decode("utf-8"))
            if not isinstance(request, dict):
                raise ValueError("request is not a JSON object")
            sentences = request.get("sentences")
            if not isinstance(sentences, list) or not all(isinstance(s, str) for s in sentences):
                raise ValueError('"sentences" must be a list of strings')
            if "immutable_spans" in request:
                immutable_spans = validate_immutable_spans(sentences, request["immutable_spans"])
            else:
                immutable_spans = None
            code_spans = request.get("code_spans")
            if code_spans is not None:
                code_spans = validate_code_spans(sentences, code_spans)
            if not isinstance(request.get("id"), int):
                raise ValueError('"id" must be an integer')
            request_id = request["id"]
        except (ValueError, UnicodeDecodeError, RecursionError) as err:
            send({"id": None, "error": "malformed request: %s" % err})
            continue
        acquired = False
        deadline = None
        try:
            if parse_lock is not None:
                deadline = time.monotonic() + queue_timeout
                while not cancelled():
                    remaining = deadline - time.monotonic()
                    if remaining <= 0:
                        break
                    acquired = parse_lock.acquire(timeout=min(remaining, QUEUE_POLL_INTERVAL))
                    if acquired:
                        break
            if cancelled():
                return
            if deadline is not None and (not acquired or time.monotonic() >= deadline):
                response = {"id": request_id, "error": "request timed out waiting for parser"}
            else:
                results = parse(nlp, sentences, immutable_spans, gliner_model, code_spans=code_spans)
                response = {"id": request_id, "results": results}
        except Exception as err:  # keep serving after a failed batch
            response = {"id": request_id, "error": "parse failed: %s" % err}
        finally:
            if acquired:
                parse_lock.release()
        try:
            send(response)
        except BrokenPipeError:
            return


def _load_models():
    try:
        nlp = load_pipeline()
    except Exception as err:
        capabilities = {
            "spacy": {"available": False, "model": MODEL, "reason": str(err)},
            "gliner": {
                "available": False,
                "model": GLINER_MODEL,
                "revision": GLINER_REVISION,
                "reason": GLINER_UNAVAILABLE_REASON,
            },
        }
        return None, None, {"ready": False, "error": str(err), "capabilities": capabilities}

    gliner_model, gliner_reason = load_gliner()
    gliner_capability = {
        "available": gliner_model is not None,
        "model": GLINER_MODEL,
        "revision": GLINER_REVISION,
    }
    if gliner_model is None:
        gliner_capability["reason"] = gliner_reason
    ready = {
        "ready": True,
        "model": MODEL,
        "capabilities": {
            "spacy": {"available": True, "model": MODEL},
            "gliner": gliner_capability,
        },
    }
    return nlp, gliner_model, ready


def _ready_line(ready):
    return (json.dumps(ready) + "\n").encode("utf-8")


def _fail_startup(stdout, error, socket_error=False):
    ready = {"ready": False, "error": str(error)}
    if socket_error:
        ready["socket_error"] = True
    stdout.write(_ready_line(ready))
    stdout.flush()
    sys.exit(1)


def _parse_daemon_args(args):
    socket_path = None
    idle_timeout = 600.0
    values = iter(args)
    for flag in values:
        if flag not in ("--serve-unix", "--idle-timeout"):
            raise ValueError("unknown argument: %s" % flag)
        value = next(values, "")
        if not value or value.startswith("--"):
            raise ValueError("%s requires a value" % flag)
        if flag == "--serve-unix":
            socket_path = value
        else:
            try:
                idle_timeout = float(value)
            except ValueError:
                raise ValueError("--idle-timeout must be a positive finite number") from None
            if not math.isfinite(idle_timeout) or idle_timeout <= 0:
                raise ValueError("--idle-timeout must be a positive finite number")
    if socket_path is None:
        raise ValueError("--idle-timeout requires --serve-unix")
    if len(os.fsencode(socket_path)) > 103:
        raise ValueError("AF_UNIX socket path too long (max 103 bytes)")
    return socket_path, idle_timeout


def _detach_stdio():
    null_fd = os.open(os.devnull, os.O_RDWR)
    try:
        for fd in (0, 1, 2):
            os.dup2(null_fd, fd)
    finally:
        if null_fd > 2:
            os.close(null_fd)
    sys.stdin = open(os.devnull, "r")
    sys.stdout = sys.stderr = open(os.devnull, "w")


# Bound each accept wait to stay within socket.settimeout's platform limit.
# The daemon still computes expiration against the full configured idle timeout.
MAX_ACCEPT_TIMEOUT = 3600.0


def _publish_unix_socket(server_sock, socket_path, idle_timeout):
    with contextlib.suppress(FileNotFoundError):
        os.unlink(socket_path)

    old_umask = os.umask(0o177)  # Create the socket with mode 0600 at bind time.
    try:
        server_sock.bind(socket_path)
    finally:
        os.umask(old_umask)

    bound_stat = os.lstat(socket_path)
    if not stat.S_ISSOCK(bound_stat.st_mode):
        raise OSError("bound path is not a socket: %s" % socket_path)
    server_sock.listen(64)
    server_sock.settimeout(min(idle_timeout, MAX_ACCEPT_TIMEOUT))
    return bound_stat


def _serve_unix_main(socket_path, idle_timeout):
    server_sock = None
    sock_stat = None
    stopping = False
    active_conns = {}
    state_lock = threading.Lock()
    parse_lock = threading.Lock()
    gliner_lock = threading.Lock()
    stop_event = threading.Event()

    def stop(signum, frame):
        nonlocal stopping
        if stopping:
            return
        stopping = True
        stop_event.set()
        # Wake the accept loop; shutdown and joins belong outside the signal handler.
        server_sock.close()

    def client_gliner(conn):
        nonlocal gliner_model, ready_bytes
        model = gliner_model
        if model is not None:
            return ready_bytes, model
        with gliner_lock:
            if stop_event.is_set() or _is_peer_disconnected(conn):
                return ready_bytes, gliner_model
            if gliner_model is None:
                model, reason = load_gliner()
                capability = ready["capabilities"]["gliner"]
                if model is None:
                    capability["reason"] = reason
                else:
                    capability["available"] = True
                    capability.pop("reason", None)
                ready_bytes = _ready_line(ready)
                # Publish success only after the matching readiness line is ready.
                gliner_model = model
            return ready_bytes, gliner_model

    def serve_client(conn):
        nonlocal last_disconnect
        try:
            with conn:
                conn.settimeout(None)
                client_ready, model = client_gliner(conn)
                with conn.makefile("rb") as rfile, conn.makefile("wb") as wfile:
                    wfile.write(client_ready)
                    wfile.flush()
                    serve(rfile, wfile, nlp, model, parse_lock=parse_lock, stop_event=stop_event, conn=conn)
        except OSError:
            # Broken pipes and connection resets only affect this client.
            pass
        finally:
            with state_lock:
                del active_conns[conn]
                if not active_conns:
                    last_disconnect = time.monotonic()

    try:
        with os.fdopen(os.dup(1), "wb") as ready_out:
            # Keep Python and native library diagnostics off the readiness pipe.
            sys.stdout = sys.stderr
            os.dup2(2, 1)
            nlp, gliner_model, ready = _load_models()
            if not ready["ready"]:
                ready_out.write(_ready_line(ready))
                ready_out.flush()
                sys.exit(1)

            try:
                server_sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
                sock_stat = _publish_unix_socket(server_sock, socket_path, idle_timeout)
            except (OSError, OverflowError) as err:
                _fail_startup(ready_out, err, socket_error=True)

            # The launcher can signal the daemon as soon as it sees readiness.
            signal.signal(signal.SIGTERM, stop)
            signal.signal(signal.SIGINT, stop)
            ready_bytes = _ready_line(ready)
            ready_out.write(ready_bytes)
            ready_out.flush()

        _detach_stdio()
        last_disconnect = time.monotonic()

        while not stopping:
            with state_lock:
                timeout = idle_timeout
                if not active_conns:
                    timeout -= time.monotonic() - last_disconnect
                    if timeout <= 0:
                        break
            try:
                server_sock.settimeout(min(timeout, MAX_ACCEPT_TIMEOUT))
                conn, _ = server_sock.accept()
            except socket.timeout:
                continue
            except OSError:
                if stopping:
                    break
                raise
            if stopping:
                conn.close()
                break
            worker = None
            with state_lock:
                if len(active_conns) < MAX_DAEMON_WORKERS:
                    worker = threading.Thread(target=serve_client, args=(conn,))
                    active_conns[conn] = worker
            if worker is None:
                conn.close()
                continue
            try:
                worker.start()
            except RuntimeError:
                with state_lock:
                    del active_conns[conn]
                conn.close()
                continue
    finally:
        if server_sock is not None:
            server_sock.close()
        with state_lock:
            connections = list(active_conns.items())
        for conn, _ in connections:
            with contextlib.suppress(OSError):
                conn.shutdown(socket.SHUT_RDWR)
            with contextlib.suppress(OSError):
                conn.close()
        for _, worker in connections:
            worker.join()
        if sock_stat is not None:
            with contextlib.suppress(OSError):
                current = os.lstat(socket_path)
                if (current.st_dev, current.st_ino) == (sock_stat.st_dev, sock_stat.st_ino):
                    os.unlink(socket_path)


def main():
    args = sys.argv[1:]
    if args:
        try:
            socket_path, idle_timeout = _parse_daemon_args(args)
        except ValueError as err:
            _fail_startup(sys.stdout.buffer, err)

    os.environ["HF_HUB_OFFLINE"] = "1"
    os.environ["TRANSFORMERS_OFFLINE"] = "1"
    if args:
        _serve_unix_main(socket_path, idle_timeout)
        return

    # Protocol lines go to the real stdout; library output goes to stderr.
    stdout = sys.stdout.buffer
    sys.stdout = sys.stderr
    nlp, gliner_model, ready = _load_models()
    stdout.write(_ready_line(ready))
    stdout.flush()
    if not ready["ready"]:
        sys.exit(1)
    serve(sys.stdin.buffer, stdout, nlp, gliner_model)


if __name__ == "__main__":
    main()
