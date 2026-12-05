"""Tests for the clause and T-unit rules in internal/sidecar/tunits.py.

The rules run on en_core_web_trf, so the tests are skipped only when that model
cannot be imported. The script is loaded by path because it is embedded in the Go
binary and is not an installed package.
"""

import errno
import importlib.util
import io
import json
import os
import select
import signal
import socket
import subprocess
import sys
import tempfile
import threading
import time
from contextlib import contextmanager
from pathlib import Path
from types import SimpleNamespace

import pytest

ROOT = Path(__file__).resolve().parents[2]
SCRIPT = ROOT / "internal" / "sidecar" / "tunits.py"

try:
    import en_core_web_trf  # noqa: F401

    HAVE_MODEL = True
except ImportError:
    HAVE_MODEL = False

needs_model = pytest.mark.skipif(not HAVE_MODEL, reason="en_core_web_trf is not installed")

# The --serve-unix daemon binds an AF_UNIX socket under /tmp, selects on its
# stdout pipe, and handles SIGTERM/SIGINT; Windows runs the Sidecar only in stdio mode.
unix_daemon_only = pytest.mark.skipif(
    sys.platform == "win32",
    reason="Unix-socket Sidecar daemon (--serve-unix) is Unix-only; Windows uses stdio mode",
)
# serve(conn=...) notices a vanished peer through kqueue or poll, which Windows
# lacks; only the Unix-socket daemon passes a connection. This goes beyond the
# spec's --serve-unix skip list because _is_peer_disconnected has no kqueue/poll
# path on Windows and always reports the peer as connected there.
needs_peer_hangup_detection = pytest.mark.skipif(
    sys.platform == "win32",
    reason="peer-disconnect detection uses kqueue/poll (absent on Windows) and serves only the Unix-socket daemon",
)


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
# T-unit of its own only when a conjunction or a semicolon joins them. CHECKS
# already holds the semicolon and the conjunction cases.
RULE_CASES = [
    ('"It works," she said.', [2]),
    ("The cache is stale, we think.", [2]),
    ("Because the disk was full.", None),
    # The subordinate clause is a root with a mark child, so it is not a head. Its
    # clause has no T-unit head above it and is not counted.
    ("Because the truck broke down on Fifth St. We sent a replacement.", [1]),
    # Two roots that each give a T-unit.
    ("The build passed. We shipped it.", [1, 1]),
]


def test_clause_tables_hold_each_sentence_once():
    sentences = [s for s, _ in CHECKS + RULE_CASES]
    assert len(sentences) == len(set(sentences))


@needs_model
@pytest.mark.parametrize("sentence,expected", CHECKS + RULE_CASES, ids=[s for s, _ in CHECKS + RULE_CASES])
def test_clause_and_t_unit_counts_and_spans(tunits, nlp, sentence, expected):
    result = tunits.parse(nlp, [sentence])[0]
    if expected is None:
        assert result["fragment"] is True
        assert result["t_units"] == []
        return
    assert result["fragment"] is False
    assert [t["clauses"] for t in result["t_units"]] == expected
    # The same parse must give spans that lie inside the Sentence and do not overlap.
    spans = sorted((t["start"], t["end"]) for t in result["t_units"])
    for start, end in spans:
        assert 0 <= start < end <= len(sentence), f"span out of bounds in {spans}"
    for (_, end), (next_start, _) in zip(spans, spans[1:]):
        assert end <= next_start, f"overlapping spans {spans}"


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
    monkeypatch.setattr(tunits.sys, "argv", [str(SCRIPT)])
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
    assert handshake["capabilities"]["gliner"]["model"] == tunits.GLINER_MODEL
    assert handshake["capabilities"]["gliner"]["revision"] == tunits.GLINER_REVISION
    assert "sidecar install" in handshake["capabilities"]["gliner"]["reason"]

def test_main_enables_hf_offline_before_loading_spacy(tunits, monkeypatch):
    monkeypatch.delenv("HF_HUB_OFFLINE", raising=False)
    monkeypatch.delenv("TRANSFORMERS_OFFLINE", raising=False)

    def load_pipeline():
        assert tunits.os.environ["HF_HUB_OFFLINE"] == "1"
        assert tunits.os.environ["TRANSFORMERS_OFFLINE"] == "1"
        return object()

    stdout = io.TextIOWrapper(io.BytesIO(), encoding="utf-8")
    monkeypatch.setattr(tunits.sys, "stdout", stdout)
    monkeypatch.setattr(tunits.sys, "stderr", io.StringIO())
    monkeypatch.setattr(tunits.sys, "argv", [str(SCRIPT)])
    monkeypatch.setattr(tunits, "load_pipeline", load_pipeline)
    monkeypatch.setattr(tunits, "load_gliner", lambda: (None, "not cached"))
    monkeypatch.setattr(tunits, "serve", lambda *args: None)

    tunits.main()

    assert json.loads(stdout.buffer.getvalue())["ready"] is True


@pytest.mark.parametrize(
    "args",
    [
        ["--unknown"],
        ["--serve-unix"],
        ["--serve-unix", ""],
        ["--idle-timeout", "10"],
        *(
            ["--serve-unix", "d.sock", "--idle-timeout", *value]
            for value in ([], ["bad"], ["0"], ["-1"], ["NaN"], ["inf"], ["-inf"])
        ),
    ],
)
def test_daemon_rejects_invalid_args_before_loading_models(tunits, monkeypatch, capsys, args):
    def unexpected_load():
        pytest.fail("invalid arguments must be rejected before loading models")

    monkeypatch.setattr(tunits.sys, "argv", [str(SCRIPT), *args])
    monkeypatch.setattr(tunits, "load_pipeline", unexpected_load)
    monkeypatch.setattr(tunits, "load_gliner", unexpected_load)

    with pytest.raises(SystemExit) as error:
        tunits.main()

    assert error.value.code == 1
    stdout, _ = capsys.readouterr()
    payload = json.loads(stdout)
    assert payload["ready"] is False
    assert payload["error"]


@contextmanager
def run_daemon(socket_path, idle_timeout="60", before_main=""):
    launcher = """
import os
import sys
from types import SimpleNamespace

sys.path.insert(0, sys.argv.pop(1))
import tunits

class Doc(list):
    def __init__(self, text):
        self.text = text

def load_pipeline():
    print("loading fake pipeline", flush=True)
    os.write(1, b"native diagnostic\\n")
    return SimpleNamespace(pipe=lambda sentences: map(Doc, sentences))

tunits.load_pipeline = load_pipeline
tunits.load_gliner = lambda: (None, "not cached")
""" + before_main + "\ntunits.main()\n"
    args = [
        sys.executable, "-c", launcher, str(SCRIPT.parent),
        "--serve-unix", str(socket_path), "--idle-timeout", idle_timeout,
    ]
    with subprocess.Popen(
        args, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
        bufsize=0, umask=0,
    ) as proc:
        try:
            assert select.select([proc.stdout], [], [], 5)[0], "no startup readiness"
            ready_line = proc.stdout.readline()
            assert ready_line, proc.stderr.read()
            yield proc, ready_line
        finally:
            if proc.poll() is None:
                proc.kill()


@pytest.fixture
def daemon_socket_path():
    # Keep the path within the macOS AF_UNIX path limit.
    with tempfile.TemporaryDirectory(prefix="ssr-daemon-", dir="/tmp") as directory:
        yield Path(directory) / "d.sock"


@contextmanager
def connect_daemon(socket_path, ready_line):
    with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as conn:
        conn.settimeout(5)
        conn.connect(str(socket_path))
        with conn.makefile("rb") as incoming:
            assert incoming.readline() == ready_line
            yield conn, incoming


@unix_daemon_only
def test_daemon_serves_sequential_clients_and_removes_socket_on_idle_exit(daemon_socket_path):
    sock_path = daemon_socket_path
    sock_path.write_text("stale", encoding="utf-8")
    with run_daemon(sock_path, idle_timeout="1") as (proc, ready_line):
        assert json.loads(ready_line)["ready"] is True
        assert sock_path.stat().st_mode & 0o777 == 0o600

        for request_id in (1, 2):
            request = {"id": request_id, "sentences": ["A fragment."]}
            with connect_daemon(sock_path, ready_line) as (conn, incoming):
                if request_id == 1:
                    assert select.select([proc.stdout], [], [], 2)[0]
                    assert proc.stdout.read(1) == b""
                    assert select.select([proc.stderr], [], [], 2)[0]
                    assert proc.stderr.readline() == b"loading fake pipeline\n"
                    assert proc.stderr.readline() == b"native diagnostic\n"
                    assert select.select([proc.stderr], [], [], 2)[0]
                    assert proc.stderr.read(1) == b""
                conn.sendall((json.dumps(request) + "\n").encode())
                reply = json.loads(incoming.readline())

            assert reply == {"id": request_id, "results": [{
                "fragment": True,
                "t_units": [],
                "action_units": 0,
                "inline_enumerations": [],
                "nsubj_span": None,
                "control_flow": {
                    "cond_clauses": 0,
                    "when_clauses": 0,
                    "max_cond_depth": 0,
                    "else_branches": 0,
                    "retry_loops": 0,
                    "parallel_ops": 0,
                },
                "state_transitions": {
                    "from_to": [],
                    "to_state": [],
                    "ears_while": [],
                    "lifecycle_ops": [],
                },
                "entity_interactions": [],
            }]}

        assert proc.wait(timeout=5) == 0
        assert not sock_path.exists()


@unix_daemon_only
def test_daemon_recovers_gliner_for_subsequent_connections(daemon_socket_path):
    before_main = """
model = object()
attempts = iter([(None, "cache still missing"), (model, "")])

tunits._load_models = lambda: (object(), None, {
    "ready": True,
    "capabilities": {
        "spacy": {"available": True},
        "gliner": {"available": False, "reason": "cache missing at startup"},
    },
})
tunits.load_gliner = lambda: next(attempts)
tunits.parse = lambda nlp, sentences, spans, gliner_model, **kwargs: [
    {"has_gliner": gliner_model is model},
]
"""
    with run_daemon(daemon_socket_path, before_main=before_main) as (_, ready_line):
        assert json.loads(ready_line)["capabilities"]["gliner"] == {
            "available": False, "reason": "cache missing at startup",
        }
        for request_id, capability in enumerate([
            {"available": False, "reason": "cache still missing"},
            {"available": True},
            {"available": True},
        ], start=1):
            with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as conn:
                conn.settimeout(5)
                conn.connect(str(daemon_socket_path))
                with conn.makefile("rb") as incoming:
                    ready = json.loads(incoming.readline())
                    assert ready["capabilities"]["gliner"] == capability
                    conn.sendall((json.dumps({"id": request_id, "sentences": ["Text."]}) + "\n").encode())
                    assert json.loads(incoming.readline()) == {
                        "id": request_id,
                        "results": [{"has_gliner": capability["available"]}],
                    }


def test_protocol_times_out_waiting_for_parser(tunits, monkeypatch):
    def unexpected_parse(*args, **kwargs):
        pytest.fail("an expired request must not invoke parse()")

    monkeypatch.setattr(tunits, "parse", unexpected_parse)
    stdin = io.BytesIO(b'{"id":1,"sentences":["Queued."]}\n')
    stdout = io.BytesIO()
    parse_lock = threading.Lock()
    with parse_lock:
        worker = threading.Thread(
            target=tunits.serve, args=(stdin, stdout, object()),
            kwargs={"parse_lock": parse_lock, "queue_timeout": 0.01},
        )
        worker.start()
        worker.join(timeout=2)
        finished_while_locked = not worker.is_alive()
    worker.join(timeout=2)
    assert finished_while_locked
    assert json.loads(stdout.getvalue()) == {"id": 1, "error": "request timed out waiting for parser"}


@pytest.mark.parametrize("pipelined", [False, True])
@needs_peer_hangup_detection
def test_protocol_discards_disconnected_queued_request(tunits, monkeypatch, pipelined):
    parse_lock = threading.Lock()
    waiting = threading.Event()
    parsed = []

    def acquire(timeout):
        waiting.set()
        return parse_lock.acquire(timeout=timeout)

    def fake_parse(nlp, sentences, *args, **kwargs):
        parsed.extend(sentences)
        return []

    monkeypatch.setattr(tunits, "parse", fake_parse)
    lock = SimpleNamespace(acquire=acquire, release=parse_lock.release)

    def serve_client(conn):
        with conn, conn.makefile("rb", buffering=0) as stdin, conn.makefile("wb") as stdout:
            tunits.serve(stdin, stdout, object(), parse_lock=lock, conn=conn)

    client, server = socket.socketpair()
    first = threading.Thread(target=serve_client, args=(server,))
    try:
        with parse_lock, client:
            client.sendall(b'{"id":1,"sentences":["Disconnected."]}\n')
            first.start()
            assert waiting.wait(timeout=2)
            if pipelined:
                client.sendall(b'{"id":2,"sentences":["Abandoned pipeline."]}\n')
            client.close()
            first.join(timeout=2)
            assert not first.is_alive(), "disconnected client kept waiting for the parser"
    finally:
        first.join(timeout=2)

    client, server = socket.socketpair()
    second = threading.Thread(target=serve_client, args=(server,))
    try:
        with client, client.makefile("rb") as incoming:
            client.settimeout(5)
            client.sendall(b'{"id":2,"sentences":["Next."]}\n{"id":3,"sentences":["Pipelined."]}\n')
            second.start()
            assert json.loads(incoming.readline()) == {"id": 2, "results": []}
            assert json.loads(incoming.readline()) == {"id": 3, "results": []}
    finally:
        second.join(timeout=2)
    assert not second.is_alive()
    assert parsed == ["Next.", "Pipelined."]


def test_protocol_replies_after_client_shuts_down_write_side(tunits, monkeypatch):
    monkeypatch.setattr(tunits, "parse", lambda *args, **kwargs: ["parsed"])
    client, server = socket.socketpair()
    with client:
        client.settimeout(3)
        client.sendall(b'{"id":1,"sentences":["Text."]}\n')
        client.shutdown(socket.SHUT_WR)
        with server, server.makefile("rb") as stdin, server.makefile("wb") as stdout:
            tunits.serve(stdin, stdout, object(), parse_lock=threading.Lock(), conn=server)
        with client.makefile("rb") as incoming:
            assert json.loads(incoming.readline()) == {"id": 1, "results": ["parsed"]}


@pytest.mark.parametrize("error_number", [errno.EMFILE, errno.ENFILE])
def test_protocol_replies_when_kqueue_allocation_fails(tunits, monkeypatch, error_number):
    def fail_kqueue():
        raise OSError(error_number, "Too many open files")

    monkeypatch.setattr(select, "kqueue", fail_kqueue, raising=False)
    monkeypatch.setattr(tunits, "parse", lambda *args, **kwargs: ["parsed"])
    client, server = socket.socketpair()
    with client, server, server.makefile("wb") as stdout, client.makefile("rb") as incoming:
        client.settimeout(3)
        stdin = io.BytesIO(b'{"id":1,"sentences":["Text."]}\n')
        tunits.serve(stdin, stdout, object(), parse_lock=threading.Lock(), conn=server)
        server.shutdown(socket.SHUT_WR)
        assert json.loads(incoming.readline()) == {"id": 1, "results": ["parsed"]}


@pytest.mark.parametrize("cancel", ["shutdown", "disconnect"])
@unix_daemon_only
def test_daemon_skips_cancelled_queued_gliner_retries(daemon_socket_path, tmp_path, cancel):
    loading = tmp_path / "loading"
    queued = tmp_path / "queued"
    release = tmp_path / "release"
    retried = tmp_path / "retried"
    before_main = f"""
import threading
import time
from pathlib import Path

locks = iter([threading.Lock(), threading.Lock()])

class ObservedGlinerLock:
    def __init__(self):
        self.lock = threading.Lock()

    def __enter__(self):
        if self.lock.locked():
            Path({str(queued)!r}).touch()
        self.lock.acquire()

    def __exit__(self, *args):
        self.lock.release()

tunits.threading = SimpleNamespace(
    Lock=lambda: next(locks, gliner_lock), Thread=threading.Thread, Event=threading.Event,
)
gliner_lock = ObservedGlinerLock()
tunits._load_models = lambda: (object(), None, {{
    "ready": True, "capabilities": {{"gliner": {{"available": False, "reason": "missing"}}}},
}})

def load_gliner():
    loading = Path({str(loading)!r})
    if loading.exists():
        Path({str(retried)!r}).touch()
    else:
        loading.touch()
        deadline = time.monotonic() + 10
        while not Path({str(release)!r}).exists() and time.monotonic() < deadline:
            time.sleep(0.01)
    return None, "missing"

tunits.load_gliner = load_gliner
"""

    def wait_for_file(path):
        deadline = time.monotonic() + 3
        while not path.exists() and time.monotonic() < deadline:
            time.sleep(0.01)
        assert path.exists()

    with run_daemon(daemon_socket_path, idle_timeout="0.5", before_main=before_main) as (proc, _):
        with socket.socket(socket.AF_UNIX) as first, socket.socket(socket.AF_UNIX) as second:
            first.settimeout(3)
            first.connect(str(daemon_socket_path))
            wait_for_file(loading)
            second.connect(str(daemon_socket_path))
            wait_for_file(queued)
            if cancel == "shutdown":
                proc.send_signal(signal.SIGTERM)
                assert first.recv(1) == b""  # Shutdown has interrupted both clients.
                release.touch()
            else:
                second.close()
                release.touch()
                with first.makefile("rb") as incoming:
                    ready = json.loads(incoming.readline())
                    assert not ready["capabilities"]["gliner"]["available"]
        assert proc.wait(timeout=3) == 0
    assert not retried.exists()


@unix_daemon_only
def test_daemon_serves_with_huge_idle_timeout(daemon_socket_path):
    with run_daemon(daemon_socket_path, idle_timeout="9223372036.854776") as (proc, ready_line):
        assert json.loads(ready_line)["ready"] is True
        with connect_daemon(daemon_socket_path, ready_line):
            pass
        proc.send_signal(signal.SIGTERM)
        assert proc.wait(timeout=3) == 0
    assert not daemon_socket_path.exists()


@pytest.mark.parametrize("signum", [signal.SIGTERM, signal.SIGINT])
@unix_daemon_only
def test_daemon_signal_interrupts_clients_with_pending_reads(daemon_socket_path, signum):
    sock_path = daemon_socket_path
    with run_daemon(sock_path) as (proc, ready_line):
        assert json.loads(ready_line)["ready"] is True
        with connect_daemon(sock_path, ready_line) as (first, _):
            first.sendall(b'{"id":')
            with connect_daemon(sock_path, ready_line) as (second, _):
                second.sendall(b'{"id":')
                proc.send_signal(signum)
                assert proc.wait(timeout=3) == 0
        assert not sock_path.exists()


@unix_daemon_only
def test_daemon_idle_exit_preserves_replacement_symlink(daemon_socket_path):
    sock_path = daemon_socket_path
    with run_daemon(sock_path, idle_timeout="0.5") as (proc, ready_line):
        assert json.loads(ready_line)["ready"] is True
        original = sock_path.with_name("original.sock")
        sock_path.rename(original)
        sock_path.symlink_to(original)
        assert proc.wait(timeout=3) == 0
        assert sock_path.readlink() == original


@unix_daemon_only
def test_daemon_binds_socket_with_private_mode_without_chmodding_replacement(daemon_socket_path):
    before_main = """
import socket
import stat

class ReplacingSocket(socket.socket):
    def bind(self, path):
        super().bind(path)
        assert stat.S_IMODE(os.lstat(path).st_mode) == 0o600
        os.rename(path, path + ".original")
        with open(path, "w", encoding="utf-8") as replacement:
            replacement.write("replacement")
        os.chmod(path, 0o644)

tunits.socket.socket = ReplacingSocket
"""
    sock_path = daemon_socket_path
    with run_daemon(sock_path, before_main=before_main) as (proc, ready_line):
        ready = json.loads(ready_line)
        assert ready["ready"] is False
        assert "not a socket" in ready["error"]
        assert proc.wait(timeout=3) == 1
        assert sock_path.stat().st_mode & 0o777 == 0o644
        assert sock_path.read_text(encoding="utf-8") == "replacement"


def test_daemon_rejects_unix_socket_path_over_103_bytes():
    too_long = "/tmp/" + ("a" * 100) + ".sock"
    assert len(too_long.encode()) > 103
    proc = subprocess.run(
        [sys.executable, str(SCRIPT), "--serve-unix", too_long],
        stdin=subprocess.DEVNULL,
        capture_output=True,
        text=True,
        timeout=10,
        check=False,
    )
    assert proc.returncode == 1
    ready = json.loads(proc.stdout.splitlines()[0])
    assert ready["ready"] is False
    assert "too long" in ready["error"]

def assert_daemon_rejects_connection(sock_path):
    with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as conn:
        conn.settimeout(3)
        conn.connect(str(sock_path))
        assert conn.recv(1) == b""


@unix_daemon_only
def test_daemon_rejects_connections_above_worker_limit(daemon_socket_path):
    sock_path = daemon_socket_path
    with run_daemon(sock_path, before_main="tunits.MAX_DAEMON_WORKERS = 1") as (proc, ready_line):
        assert json.loads(ready_line)["ready"] is True
        with connect_daemon(sock_path, ready_line) as (conn, incoming):
            assert_daemon_rejects_connection(sock_path)
            conn.sendall(b'{"id":1,"sentences":[]}\n')
            assert json.loads(incoming.readline()) == {"id": 1, "results": []}
        proc.terminate()
        assert proc.wait(timeout=3) == 0


@unix_daemon_only
def test_daemon_isolates_worker_start_failures(daemon_socket_path):
    before_main = """
import threading

class ThreadWithFailure(threading.Thread):
    starts = 0

    def start(self):
        ThreadWithFailure.starts += 1
        if ThreadWithFailure.starts == 2:
            raise RuntimeError("can't start new thread")
        super().start()

tunits.threading.Thread = ThreadWithFailure
"""
    sock_path = daemon_socket_path
    with run_daemon(sock_path, before_main=before_main) as (proc, ready_line):
        assert json.loads(ready_line)["ready"] is True
        with connect_daemon(sock_path, ready_line) as (first, first_incoming):
            assert_daemon_rejects_connection(sock_path)
            with connect_daemon(sock_path, ready_line) as (third, third_incoming):
                first.sendall(b'{"id":1,"sentences":[]}\n')
                third.sendall(b'{"id":3,"sentences":[]}\n')
                assert json.loads(first_incoming.readline()) == {"id": 1, "results": []}
                assert json.loads(third_incoming.readline()) == {"id": 3, "results": []}
        proc.terminate()
        assert proc.wait(timeout=3) == 0


@pytest.mark.parametrize("shutdown_before_read", [True, False])
def test_protocol_stops_before_inference_on_shutdown(tunits, shutdown_before_read):
    stop_event = threading.Event()
    if shutdown_before_read:
        stop_event.set()

    parse_lock = threading.Lock()

    def acquire(timeout):
        # Simulate shutdown while this request is waiting for the model lock.
        stop_event.set()
        return parse_lock.acquire(timeout=timeout)

    def unexpected_inference(sentences):
        pytest.fail("shutdown must not start inference")

    stdin = io.BytesIO(b'{"id":1,"sentences":["A fragment."]}\n')
    stdout = io.BytesIO()
    nlp = SimpleNamespace(pipe=unexpected_inference)
    lock = SimpleNamespace(acquire=acquire, release=parse_lock.release)
    tunits.serve(stdin, stdout, nlp, parse_lock=lock, stop_event=stop_event)
    assert (stdin.tell() == 0) is shutdown_before_read
    assert stdout.getvalue() == b""
    assert not parse_lock.locked()


@unix_daemon_only
def test_daemon_idle_timer_does_not_expire_while_clients_are_connected(daemon_socket_path):
    sock_path = daemon_socket_path
    with run_daemon(sock_path, idle_timeout="0.5") as (proc, ready_line):
        assert json.loads(ready_line)["ready"] is True
        with connect_daemon(sock_path, ready_line):
            with pytest.raises(subprocess.TimeoutExpired):
                proc.wait(timeout=0.75)
            with connect_daemon(sock_path, ready_line) as (conn, incoming):
                conn.sendall(b'{"id":1,"sentences":[]}\n')
                assert json.loads(incoming.readline()) == {"id": 1, "results": []}
        assert proc.wait(timeout=3) == 0
        assert not sock_path.exists()


def test_protocol_rejects_deeply_nested_json_and_keeps_serving(tunits):
    depth = max(10_000, sys.getrecursionlimit() + 1)
    nested = "[" * depth + "0" + "]" * depth
    payload = '{"id":1,"sentences":[],"extra":' + nested + "}"
    with pytest.raises(RecursionError):
        json.loads(payload)
    nlp = SimpleNamespace(pipe=lambda sentences: iter(()))
    bad, good = run_protocol(tunits, nlp, [payload, '{"id":2,"sentences":[]}'])
    assert bad["id"] is None
    assert bad["error"].startswith("malformed request:")
    assert good == {"id": 2, "results": []}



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



def test_protocol_rejects_malformed_code_spans(tunits):
    replies = run_protocol(
        tunits,
        object(),
        [
            '{"id": 1, "sentences": ["It works."], "code_spans": []}',
            '{"id": 2, "sentences": ["It works."], "code_spans": [[{"start": true, "end": 8}]]}',
            '{"id": 3, "sentences": ["It works."], "code_spans": [null]}',
            '{"id": 4, "sentences": ["It works."], "code_spans": [[{"start": -1, "end": 8}]]}',
            '{"id": 5, "sentences": ["It works."], "code_spans": [[{"start": 8, "end": 4}]]}',
            '{"id": 6, "sentences": ["It works."], "code_spans": [[{"start": 0, "end": 10}]]}',
        ],
    )
    assert [reply["id"] for reply in replies] == [None] * 6
    assert all("malformed request" in reply["error"] for reply in replies)
    assert all("code_spans" in reply["error"] or "code span" in reply["error"] for reply in replies)


@needs_model
def test_parse_defaults_to_empty_immutable_spans(tunits, nlp):
    sentence = "We tested the build, and the team shipped it."
    assert tunits.parse(nlp, [sentence]) == tunits.parse(nlp, [sentence], [[]])


@needs_model
def test_parse_forwards_normalized_immutable_spans_to_analyse(tunits, nlp, monkeypatch):
    seen = []
    real_analyse = tunits.analyse

    def spy_analyse(doc, immutable_spans=(), gliner_model=None, code_spans=None):
        seen.append(list(immutable_spans))
        return real_analyse(
            doc,
            immutable_spans=immutable_spans,
            gliner_model=gliner_model,
            code_spans=code_spans,
        )

    monkeypatch.setattr(tunits, "analyse", spy_analyse)
    sentences = ["We hire Ph.D.", "We need Plan B."]
    spans = [[{"start": 8, "end": 12}], [{"start": 8, "end": 14}]]
    results = tunits.parse(nlp, sentences, spans)
    assert len(results) == 2
    assert seen == [[(8, 12)], [(8, 14)]]


@needs_model
def test_parse_forwards_code_spans_to_analyse(tunits, nlp, monkeypatch):
    seen = []
    real_analyse = tunits.analyse

    def spy_analyse(doc, immutable_spans=(), gliner_model=None, code_spans=None):
        seen.append(code_spans)
        return real_analyse(
            doc,
            immutable_spans=immutable_spans,
            gliner_model=gliner_model,
            code_spans=code_spans,
        )

    monkeypatch.setattr(tunits, "analyse", spy_analyse)
    sentence = "The CODEGateway service forwards traffic."
    spans = [[{"start": 4, "end": 8}]]
    assert tunits.parse(nlp, [sentence], code_spans=spans)
    assert seen == spans


@needs_model
def test_normalize_entity_span_lemmatizes_only_common_plural_heads(tunits, nlp):
    sentence = "The routers forward requests."
    doc = nlp(sentence)
    assert tunits.normalize_entity_span(doc, 0, len("The routers")) == "router"

    systems_sentence = "systems integration service"
    systems_doc = nlp(systems_sentence)
    assert (
        tunits.normalize_entity_span(systems_doc, 0, len(systems_sentence))
        == "systems integration service"
    )

    js_sentence = "Node.js runtime"
    js_start = js_sentence.index("js runtime")
    js_doc = nlp(js_sentence)
    assert (
        tunits.normalize_entity_span(js_doc, js_start, len(js_sentence))
        == "js runtime"
    )

    proper_sentence = "Teams, Kubernetes, Redis, and Jenkins run here."
    proper_doc = nlp(proper_sentence)
    for proper in ("Teams", "Kubernetes", "Redis", "Jenkins"):
        start = proper_sentence.index(proper)
        assert (
            tunits.normalize_entity_span(proper_doc, start, start + len(proper))
            == proper.lower()
        )


@needs_model
def test_root_nsubj_span_is_the_root_subject_token(tunits, nlp):
    sentence = "Teams run here."
    span = tunits.root_nsubj_span(nlp(sentence))
    assert span == {"start": 0, "end": len("Teams")}
    assert sentence[span["start"] : span["end"]] == "Teams"


@needs_model
def test_root_nsubj_prefers_the_first_independent_clause(tunits, nlp):
    sentence = "Because the truck broke down on Fifth St. We sent a replacement."
    span = tunits.root_nsubj_span(nlp(sentence))
    assert span is not None
    assert sentence[span["start"] : span["end"]] == "We"


@needs_model
def test_gliner_inference_error_keeps_spacy_analysis(tunits, nlp):
    class FailingGLiNER:
        def predict_entities(self, text, labels, threshold):
            raise RuntimeError("inference failed")

    result = tunits.analyse(
        nlp("We validate input, record failures, and emit alerts."),
        gliner_model=FailingGLiNER(),
    )

    assert result["gliner_error"] == "inference failed"
    assert "entities" not in result
    assert result["fragment"] is False
    assert result["t_units"]
    assert result["action_units"] > 0
    assert "inline_enumerations" in result
    assert result["nsubj_span"] is not None


@needs_model
def test_gliner_prediction_overlapping_code_placeholder_is_filtered(tunits, nlp):
    class FakeGLiNER:
        def predict_entities(self, text, labels, threshold):
            start = text.index("the CODE")
            return [
                {
                    "text": "the CODE",
                    "start": start,
                    "end": start + len("the CODE"),
                    "score": 0.9,
                }
            ]

    result = tunits.analyse(
        nlp("Use the CODE to connect."),
        gliner_model=FakeGLiNER(),
    )
    assert result["entities"] == []


@needs_model
def test_gliner_uses_explicit_code_spans_without_filtering_literal_code(tunits, nlp):
    class FakeGLiNER:
        def predict_entities(self, text, labels, threshold):
            start = text.index("CODE")
            return [{"text": "CODE", "start": start, "end": start + 4, "score": 0.9}]

    model = FakeGLiNER()
    adjacent = "The CODEGateway service forwards traffic to Slack."
    masked = tunits.parse(
        nlp,
        [adjacent],
        gliner_model=model,
        code_spans=[[{"start": 4, "end": 8}]],
    )[0]
    assert masked["entities"] == []

    prose = "The CODE label appears in prose."
    literal = tunits.parse(
        nlp,
        [prose],
        gliner_model=model,
        code_spans=[[]],
    )[0]
    assert literal["entities"] == [
        {
            "text": "CODE",
            "normalized": "code",
            "label": "",
            "start": prose.index("CODE"),
            "end": prose.index("CODE") + 4,
            "score": 0.9,
        }
    ]


@needs_model
def test_normalize_code_spans_merges_overlapping_masks(tunits, nlp):
    sentence = "The CODEGateway service forwards traffic to Slack."
    doc = nlp(sentence)
    code_spans = [{"start": 4, "end": 8}, {"start": 6, "end": 49}]

    assert sentence.index("Slack") == 44
    assert tunits.normalize_code_spans(doc, code_spans) == [(4, 49)]
    assert tunits._format_gliner_entities(
        doc,
        [{"text": "Slack", "start": 44, "end": 49, "score": 0.9}],
        code_spans=code_spans,
    ) == []



@needs_model
def test_analyse_emits_normalized_gliner_entities_and_skips_code_and_empty_docs(tunits, nlp):
    class FakeGLiNER:
        def __init__(self):
            self.calls = []

        def predict_entities(self, text, labels, threshold):
            self.calls.append((text, labels, threshold))
            if not text.strip():
                raise AssertionError("predict_entities called for whitespace")
            return [
                {"text": "The routers", "label": "service", "start": 0, "end": 11, "score": 0.9},
                {"text": "CODE", "label": "service", "start": 16, "end": 20, "score": 0.8},
            ]

    model = FakeGLiNER()
    sentence = "The routers use CODE."
    result = tunits.analyse(nlp(sentence), gliner_model=model)
    assert result["entities"] == [
        {
            "text": "The routers",
            "normalized": "router",
            "label": "service",
            "start": 0,
            "end": 11,
            "score": 0.9,
        }
    ]
    assert result["nsubj_span"] is not None
    assert model.calls == [(sentence, tunits.GLINER_LABELS, tunits.GLINER_THRESHOLD)]

    results = tunits.parse(nlp, ["", "  \t"], gliner_model=model)
    assert [item["entities"] for item in results] == [[], []]
    assert [item["nsubj_span"] for item in results] == [None, None]
    assert len(model.calls) == 1


def test_apply_model_cache_env_overrides_huggingface_cache_variables(tunits):
    env = {
        "SESAME_MODEL_CACHE": " /tool/model-cache ",
        "HF_HOME": "/ambient/home",
        "HF_HUB_CACHE": "/ambient/hub",
        "HUGGINGFACE_HUB_CACHE": "/ambient/legacy-hub",
    }

    assert tunits._apply_model_cache_env(env) == "/tool/model-cache"
    assert env == {
        "SESAME_MODEL_CACHE": " /tool/model-cache ",
        "HF_HOME": "/tool/model-cache",
    }


def test_apply_model_cache_env_expands_home_relative_path(tunits, monkeypatch, tmp_path):
    # Windows expands "~" from USERPROFILE and keeps the "/" separators after it.
    monkeypatch.setenv("HOME", str(tmp_path))
    monkeypatch.setenv("USERPROFILE", str(tmp_path))
    env = {"SESAME_MODEL_CACHE": "~/.cache/model-cache"}

    expected = str(tmp_path / ".cache" / "model-cache")
    # Normalize only on Windows; elsewhere the expansion must match exactly.
    normalize = os.path.normpath if sys.platform == "win32" else (lambda path: path)
    assert normalize(tunits._apply_model_cache_env(env)) == expected
    assert normalize(env["HF_HOME"]) == expected


def test_apply_model_cache_env_preserves_huggingface_cache_variables_when_unset(tunits):
    env = {
        "HF_HOME": "/ambient/home",
        "HF_HUB_CACHE": "/ambient/hub",
        "HUGGINGFACE_HUB_CACHE": "/ambient/legacy-hub",
    }

    assert tunits._apply_model_cache_env(env) == ""
    assert env == {
        "HF_HOME": "/ambient/home",
        "HF_HUB_CACHE": "/ambient/hub",
        "HUGGINGFACE_HUB_CACHE": "/ambient/legacy-hub",
    }


def test_load_gliner_uses_pinned_local_snapshots_not_a_cwd_model(
    tunits, monkeypatch, tmp_path
):
    import sys
    from types import ModuleType, SimpleNamespace

    cache_root = tmp_path / "tool-model-cache"
    monkeypatch.setenv("SESAME_MODEL_CACHE", str(cache_root))
    monkeypatch.setenv("HF_HOME", "/ambient/home")
    monkeypatch.setenv("HF_HUB_CACHE", "/ambient/hub")
    monkeypatch.setenv("HUGGINGFACE_HUB_CACHE", "/ambient/legacy-hub")
    gliner_dir = tmp_path / "cached-gliner"
    gliner_dir.mkdir()
    (gliner_dir / "gliner_config.json").write_text(
        json.dumps({"model_name": tunits.DEBERTA_MODEL}),
        encoding="utf-8",
    )
    (gliner_dir / "model.safetensors").write_bytes(b"")
    deberta_dir = tmp_path / "cached-deberta"
    dummy_model = tmp_path / tunits.GLINER_MODEL
    dummy_model.mkdir(parents=True)
    monkeypatch.chdir(tmp_path)

    downloads = []

    def snapshot_download(repo_id, *, revision, local_files_only, cache_dir=None):
        downloads.append((repo_id, revision, local_files_only, cache_dir))
        return {
            tunits.GLINER_MODEL: str(gliner_dir),
            tunits.DEBERTA_MODEL: str(deberta_dir),
        }[repo_id]

    hub = ModuleType("huggingface_hub")
    hub.snapshot_download = snapshot_download
    monkeypatch.setitem(sys.modules, "huggingface_hub", hub)

    expected_model = object()
    calls = []

    def from_pretrained(path, **kwargs):
        p = Path(path)
        config = json.loads((p / "gliner_config.json").read_text(encoding="utf-8"))
        calls.append((p, kwargs, config, (p / "model.safetensors").is_symlink()))
        return expected_model

    module = ModuleType("gliner")
    module.GLiNER = SimpleNamespace(from_pretrained=from_pretrained)
    monkeypatch.setitem(sys.modules, "gliner", module)
    monkeypatch.delenv("HF_HUB_OFFLINE", raising=False)
    monkeypatch.delenv("TRANSFORMERS_OFFLINE", raising=False)

    model, reason = tunits.load_gliner()

    assert tunits.os.environ["HF_HUB_OFFLINE"] == "1"
    assert tunits.os.environ["TRANSFORMERS_OFFLINE"] == "1"
    assert model is expected_model
    assert reason == ""
    assert tunits.os.environ["HF_HOME"] == str(cache_root)
    assert "HF_HUB_CACHE" not in tunits.os.environ
    assert "HUGGINGFACE_HUB_CACHE" not in tunits.os.environ
    assert downloads == [
        (tunits.GLINER_MODEL, tunits.GLINER_REVISION, True, str(cache_root / "hub")),
        (tunits.DEBERTA_MODEL, tunits.DEBERTA_REVISION, True, str(cache_root / "hub")),
    ]
    assert len(calls) == 1
    model_path, kwargs, config, weights_linked = calls[0]
    assert model_path != dummy_model
    assert kwargs == {"local_files_only": True}
    assert config["model_name"] == str(deberta_dir)
    assert weights_linked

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

    assert result == {
        "fragment": True,
        "t_units": [],
        "action_units": 0,
        "inline_enumerations": [],
        "nsubj_span": None,
        "control_flow": {
            "cond_clauses": 0,
            "when_clauses": 0,
            "max_cond_depth": 0,
            "else_branches": 0,
            "retry_loops": 0,
            "parallel_ops": 0,
        },
        "state_transitions": {
            "from_to": [],
            "to_state": [],
            "ears_while": [],
            "lifecycle_ops": [],
        },
        "entity_interactions": [],
    }

@needs_model
@pytest.mark.parametrize(
    "sentence,expected",
    [
        ("The service stores logs, metrics, and traces.", 1),
        ("The service supports local caches, remote stores, and encrypted archives.", 1),
        ("The cluster is fast, stable, and secure.", 1),
        ("The service runs in staging, in production, and in disaster recovery.", 1),
        ("The service validates inputs, records failures, and emits alerts.", 1),
        ("The worker starts, the monitor checks health, and the controller restarts it.", 1),
        ("The API supports JSON, XML, and YAML for logs, traces, and metrics.", 2),
        ("The API validates inputs, enriches records with names, IDs, and scopes, and emits metrics.", 2),
        ("The router handles input and output cleanly.", 0),
        ("The gateway, a core proxy, forwards requests.", 0),
        ("The gateway, a proxy with routing, caching, and security, forwards requests.", 0),
        ("The service that validates inputs, records failures, and emits alerts is stable.", 0),
        ("The service (which validates inputs, records failures, and emits alerts) is stable.", 0),
        ("It may return 1, 2, or 3.", 1),
        ("Workers may use 1024, 2048, or 2222.", 1),
        ("May we use 1024, 2048, or 2222?", 1),
        ("Schedule for 1, 2, or 3 may.", 0),
        ("Schedule for may the 1st, 2nd, or 3rd.", 0),
        ("1, 2, or 3 may fail.", 1),
        ("Schedule for may, the 1st of June, or the 2nd of June.", 0),
        ("Schedule for may 1, 2, or 3.", 0),
        ("The dates are may 1, 2, or 3.", 0),
        ("Schedule for may 2024.", 0),
        ("Releases ship in may, june, and july.", 0),
        ("Deployments run on May 1, 2, or 3.", 0),
        ("Releases ship in May, June, and July.", 0),
        ("The release was planned for January 1, 2024.", 0),
        (
            "The releases occurred on January 1, 2024, February 2, 2025, and March 3, 2026.",
            0,
        ),
        ("Redis handles ingress and egress.", 0),
    ],
    ids=[
        "coordinated-nouns",
        "coordinated-noun-phrases",
        "coordinated-adjectives",
        "coordinated-prepositional-phrases",
        "coordinated-verbs",
        "coordinated-clauses",
        "multiple-coordination-chains",
        "nested-coordination-chains",
        "two-item-pairing",
        "appositive",
        "coordination-in-appositive",
        "coordination-in-relative-clause",
        "parenthetical-coordination",
        "may-modal-numeric-enumeration",
        "may-modal-large-number-enumeration",
        "sentence-initial-may-modal",
        "day-first-may-date",
        "ordinal-may-date",
        "modal-may-after-number-list",
        "lowercase-may-in-date-only-list",
        "lowercase-may-date",
        "lowercase-may-date-with-copula",
        "lowercase-may-year",
        "lowercase-may-coordinated-months",
        "capitalized-may-date",
        "capitalized-month-enumeration",
        "single-date",
        "coordinated-dates",
        "two-item-fixed-pairing",
    ]

)
def test_find_inline_enumerations(tunits, nlp, sentence, expected):
    result = tunits.find_inline_enumerations(nlp(sentence))

    assert len(result) == expected
    assert all(item["items"] >= 3 for item in result)
    assert all(0 <= item["start"] < item["end"] <= len(sentence) for item in result)


@needs_model
def test_immutable_term_collapses_to_one_enumeration_item(tunits, nlp):
    sentence = "The service validates ingress and egress, DNS, and routes."
    start = sentence.index("ingress")
    spans = [(start, start + len("ingress and egress"))]
    result = tunits.find_inline_enumerations(nlp(sentence), spans)

    assert len(result) == 1
    assert result[0]["items"] == 3
    assert sentence[result[0]["start"] : result[0]["end"]] == (
        "ingress and egress, DNS, and routes"
    )


@needs_model
def test_immutable_term_and_dns_do_not_form_an_enumeration(tunits, nlp):
    sentence = "The firewall filters ingress and egress and DNS."
    start = sentence.index("ingress")
    spans = [(start, start + len("ingress and egress"))]

    assert tunits.find_inline_enumerations(nlp(sentence), spans) == []



@needs_model
def test_parse_returns_inline_enumerations(tunits, nlp):
    sentence = "Track latency, throughput, and errors."

    result = tunits.parse(nlp, [sentence])[0]

    assert len(result["inline_enumerations"]) == 1
    enumeration = result["inline_enumerations"][0]
    assert sentence[enumeration["start"] : enumeration["end"]] == (
        "latency, throughput, and errors"
    )
    assert enumeration["items"] == 3


def test_find_inline_enumerations_large_chain_scales_linearly(tunits):
    from time import perf_counter

    from spacy.tokens import Doc
    from spacy.vocab import Vocab

    size = 10_000
    doc = Doc(
        Vocab(),
        words=["item%d" % index for index in range(size)],
        heads=[0] + [0] * (size - 1),
        deps=["ROOT"] + ["conj"] * (size - 1),
        pos=["NOUN"] * size,
    )
    start = perf_counter()

    result = tunits.find_inline_enumerations(doc)

    assert perf_counter() - start < 2
    assert len(result) == 1
    assert result[0]["items"] == size


def test_find_inline_enumerations_keeps_branching_nested_groups_separate(tunits):
    from spacy.tokens import Doc
    from spacy.vocab import Vocab

    # alpha -> conj(beta), conj(gamma); beta -> conj(delta), conj(epsilon)
    doc = Doc(
        Vocab(),
        words=["alpha", "beta", "gamma", "delta", "epsilon"],
        heads=[0, 0, 0, 1, 1],
        deps=["ROOT", "conj", "conj", "conj", "conj"],
        pos=["NOUN"] * 5,
    )

    result = tunits.find_inline_enumerations(doc)

    assert [enumeration["items"] for enumeration in result] == [3, 3]
    assert [enumeration["start"] for enumeration in result] == [
        doc[0].idx,
        doc[1].idx,
    ]


@needs_model
@pytest.mark.parametrize(
    "sentence",
    [
        "The releases happened on Mon, Tue, and Thu.",
        "The releases happened in Jan, Feb, and Mar.",
        "The releases happened in 2019, 2020, and 2021.",
        "The releases happened in January 2019, February 2020, and March 2021.",
        "The outage days were March 1, 2, and 3.",
    ],
)
def test_find_inline_enumerations_excludes_date_words_and_numbers(tunits, nlp, sentence):
    assert tunits.find_inline_enumerations(nlp(sentence)) == []


@needs_model
def test_find_inline_enumerations_excludes_dash_parentheticals_only(tunits, nlp):
    for delimiter in ("—", "–", "--"):
        aside = (
            f"The system {delimiter} it logs errors, metrics, and traces "
            f"{delimiter} is stable."
        )
        assert tunits.find_inline_enumerations(nlp(aside)) == []

    sentence = (
        "The system — it logs errors, metrics, and traces — "
        "is stable, reliable, and secure."
    )
    enumerations = tunits.find_inline_enumerations(nlp(sentence))
    assert len(enumerations) == 1
    assert sentence[enumerations[0]["start"] : enumerations[0]["end"]] == (
        "stable, reliable, and secure"
    )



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


@needs_model
def test_find_inline_enumerations_review_regressions(tunits, nlp):
    # Date list without relying on disabled NER
    assert tunits.find_inline_enumerations(nlp("The releases are on Monday, Tuesday, and Wednesday.")) == []
    # Paired em-dash parenthetical aside
    assert tunits.find_inline_enumerations(nlp("The system — it logs errors, metrics, and traces — is stable.")) == []
    # First item's modifiers included in emitted span
    sentence = "We use local caches, remote stores, and encrypted archives."
    enums = tunits.find_inline_enumerations(nlp(sentence))
    assert len(enums) == 1
    assert sentence[enums[0]["start"] : enums[0]["end"]] == "local caches, remote stores, and encrypted archives"


@needs_model
def test_find_inline_enumerations_round2_regressions(tunits, nlp):
    # Unicode superscript digit must not crash _numeric_value
    assert tunits.find_inline_enumerations(nlp("The superscript ² marks the result.")) == []
    # Dash inside parentheses must not pair with a single exterior dash
    s_dash = "The staging service (slow — but safe) handles logs, metrics, and traces — but not events."
    assert len(tunits.find_inline_enumerations(nlp(s_dash))) == 1
    # Four-digit numeric unit list must not be suppressed as years
    s_ms = "Set the timeout to 1200, 1600, or 2400 milliseconds."
    assert len(tunits.find_inline_enumerations(nlp(s_ms))) == 1
    # Verb-list span excludes shared subject
    s_verb = "The service validates inputs, records failures, and emits alerts."
    enums = tunits.find_inline_enumerations(nlp(s_verb))
    assert len(enums) == 1
    assert s_verb[enums[0]["start"] : enums[0]["end"]] == "validates inputs, records failures, and emits alerts"


@needs_model
def test_pr2_review_fixes_four_digit_lists_and_nsubj_phrase(tunits, nlp):
    for sentence in (
        "Listen on 1024, 2048, or 2222.",
        "Use a timeout of 1200, 1600, or 2400.",
    ):
        enums = tunits.find_inline_enumerations(nlp(sentence))
        assert len(enums) == 1, sentence
        assert enums[0]["items"] == 3, sentence

    sentence = "For Teams users, the Slack bridge forwards messages."
    span = tunits.root_nsubj_span(nlp(sentence))
    assert span is not None
    phrase = sentence[span["start"] : span["end"]]
    assert "Slack" in phrase and "bridge" in phrase
    assert "Teams" not in phrase


@needs_model
def test_parse_batches_gliner_and_degrades_on_budget(tunits, nlp):
    class BatchedGLiNER:
        def __init__(self):
            self.calls = []

        def batch_predict_entities(self, texts, labels, threshold=0.5):
            self.calls.append(list(texts))
            out = []
            for text in texts:
                idx = text.find("Slack")
                if idx >= 0:
                    out.append(
                        [
                            {
                                "text": "Slack",
                                "start": idx,
                                "end": idx + len("Slack"),
                                "score": 0.9,
                            }
                        ]
                    )
                else:
                    out.append([])
            return out

    sentences = [
        "Slack sends alerts.",
        "Slack retries jobs.",
        "Slack emits metrics.",
    ]
    model = BatchedGLiNER()
    results = tunits.parse(nlp, sentences, gliner_model=model, gliner_batch_size=2)
    assert model.calls == [sentences[:2], sentences[2:]]
    assert all(r["entities"][0]["normalized"] == "slack" for r in results)
    assert all("gliner_error" not in r for r in results)

    # When the GLiNER budget is exceeded, spaCy metrics still succeed cleanly.
    budget_results = tunits.parse(
        nlp,
        sentences,
        gliner_model=model,
        gliner_budget_seconds=0.0,
        gliner_batch_size=2,
    )
    assert all(not r["fragment"] and r["action_units"] == 1 for r in budget_results)
    assert all("budget" in r.get("gliner_error", "") for r in budget_results)


@needs_model
def test_pretrained_models_match_with_and_without_weight_init(tunits, nlp, monkeypatch):
    from contextlib import nullcontext

    sentences = ["Slack sends alerts to engineering.", "Postgres stores the delivery history."]
    model, reason = tunits.load_gliner()
    assert model is not None, reason
    optimized = tunits.parse(nlp, sentences, gliner_model=model, gliner_budget_seconds=None)
    assert all(result["entities"] for result in optimized)

    monkeypatch.setattr(tunits, "_skip_weight_init", nullcontext)
    baseline_nlp = tunits.load_pipeline()
    baseline_model, reason = tunits.load_gliner()
    assert baseline_model is not None, reason
    baseline = tunits.parse(
        baseline_nlp, sentences, gliner_model=baseline_model, gliner_budget_seconds=None
    )
    assert optimized == baseline


@needs_model
@pytest.mark.parametrize("budget", [None, 1.0])
def test_parse_length_sorted_batches_keep_sentence_order(tunits, nlp, monkeypatch, budget):
    sentences = [
        "Postgres stores the delivery history for all outgoing notifications.",
        "Redis caches keys.",
        "Slack sends alerts to engineering.",
        " ",
    ]
    calls = []

    class BatchedGLiNER:
        def batch_predict_entities(self, texts, labels, threshold):
            calls.append(texts)
            names = [text.split()[0] for text in texts]
            return [
                [{"text": name, "start": 0, "end": len(name), "score": 0.9}]
                for name in names
            ]

    monkeypatch.setattr(tunits, "time", type("Clock", (), {"monotonic": lambda: float(len(calls))}))
    results = tunits.parse(
        nlp, sentences, gliner_model=BatchedGLiNER(), gliner_batch_size=2,
        gliner_budget_seconds=budget,
    )

    assert calls[0] == sentences[1:3]
    assert [result.get("gliner_error") for result in results] == [
        None if budget is None else "GLiNER batch time budget exceeded",
        None, None, None,
    ]
    expected_names = ["Postgres", "Redis", "Slack", None]
    if budget is None:
        assert calls == [sentences[1:3], sentences[:1]]
    else:
        assert calls == [sentences[1:3]]
        assert "entities" not in results[0]
        assert not results[0]["fragment"]
        expected_names[0] = None
    assert [
        result["entities"][0]["text"] if result.get("entities") else None
        for result in results
    ] == expected_names
    assert results[3]["entities"] == []
