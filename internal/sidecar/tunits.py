"""Clause and T-unit parser for the Cognitive Load Metrics.

The Go command starts this file as `python -c <this file>` and talks to it over
stdin and stdout, one JSON object per line in UTF-8.

On start, once the model has loaded, it writes {"ready": true, "model": ...}.
A request is {"id": N, "sentences": [...]}. The reply is {"id": N, "results":
[...]} with one result per Sentence, in order:

    {"fragment": false, "t_units": [{"clauses": 2, "start": 0, "end": 46}]}

start and end are character offsets of the T-unit in its Sentence, end exclusive.
A request that cannot be read gets {"id": null, "error": "..."} and the process
keeps running. It exits when stdin closes. Nothing but protocol lines goes to
stdout; diagnostics go to stderr.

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

import json
import sys

MODEL = "en_core_web_trf"

# Pipeline components the parse does not use. The lemmatizer and the named entity
# recogniser are excluded so that they are neither loaded nor run.
EXCLUDED = ["ner", "lemmatizer"]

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


def analyse(doc):
    """Returns the Sentence's result as the protocol describes it.

    A Clause with no T-unit head above it is not counted. A Sentence is a fragment
    only when none of its roots yields a T-unit head.
    """
    heads = t_unit_heads(doc)
    if not heads:
        return {"fragment": True, "t_units": []}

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
    return {"fragment": False, "t_units": t_units}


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

    return spacy.load(MODEL, exclude=EXCLUDED)


def parse(nlp, sentences):
    return [analyse(doc) for doc in nlp.pipe(sentences)]


def serve(stdin, stdout, nlp):
    """Answers requests until stdin closes."""

    def send(message):
        stdout.write((json.dumps(message) + "\n").encode("utf-8"))
        stdout.flush()

    while True:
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
            if not isinstance(request.get("id"), int):
                raise ValueError('"id" must be an integer')
            request_id = request["id"]
        except (ValueError, UnicodeDecodeError) as err:
            send({"id": None, "error": "malformed request: %s" % err})
            continue
        try:
            send({"id": request_id, "results": parse(nlp, sentences)})
        except Exception as err:  # keep serving after a failed batch
            send({"id": request_id, "error": "parse failed: %s" % err})


def main():
    # Protocol lines go to the real stdout. Anything else written by a library
    # goes to stderr instead of corrupting the stream.
    stdout = sys.stdout.buffer
    sys.stdout = sys.stderr
    try:
        nlp = load_pipeline()
    except Exception as err:
        stdout.write((json.dumps({"ready": False, "error": str(err)}) + "\n").encode("utf-8"))
        stdout.flush()
        sys.exit(1)
    stdout.write((json.dumps({"ready": True, "model": MODEL}) + "\n").encode("utf-8"))
    stdout.flush()
    serve(sys.stdin.buffer, stdout, nlp)


if __name__ == "__main__":
    main()
