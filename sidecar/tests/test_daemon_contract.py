"""Executable acceptance contract for ssr-hsq.2: Unix-socket daemon serving mode in tunits.py.

Runs the real internal/sidecar/tunits.py with --serve-unix and --idle-timeout.
"""

import json
import os
import select
import signal
import socket
import stat
import subprocess
import sys
import tempfile
import time
from pathlib import Path

import pytest

TUNITS = Path(__file__).resolve().parents[2] / "internal" / "sidecar" / "tunits.py"


def _short_sock_path(name: str) -> Path:
    # Keep Unix socket paths well under macOS's 104-byte sun_path limit.
    tmp = Path(tempfile.mkdtemp(prefix="ssr-d-", dir="/tmp"))
    return tmp / name



def _reaches_eof(stream, seconds: float) -> bool:
    """Report whether the pipe reaches EOF before the deadline, without ever blocking past it."""
    fd = stream.fileno()
    deadline = time.monotonic() + seconds
    while True:
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            return False
        readable, _, _ = select.select([fd], [], [], remaining)
        if not readable:
            return False
        if os.read(fd, 65536) == b"":
            return True


def test_reaches_eof_is_bounded_and_tells_attached_from_detached():
    attached = subprocess.Popen(
        [sys.executable, "-c", "import time; time.sleep(30)"], stderr=subprocess.PIPE
    )
    detached = subprocess.Popen(
        [sys.executable, "-c", "import os, time; os.close(2); time.sleep(30)"], stderr=subprocess.PIPE
    )
    try:
        started = time.monotonic()
        assert not _reaches_eof(attached.stderr, seconds=0.5)
        assert time.monotonic() - started < 2, "the attached-stderr check did not fail promptly"
        assert _reaches_eof(detached.stderr, seconds=5)
    finally:
        for proc in (attached, detached):
            proc.kill()
            proc.wait(timeout=5)


def _unix_roundtrip(sock_path: Path, req_id: int, sentences: list[str]) -> tuple[dict, dict]:
    with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as conn:
        conn.settimeout(30)
        conn.connect(str(sock_path))
        rfile = conn.makefile("rb")
        wfile = conn.makefile("wb")
        try:
            ready_raw = rfile.readline()
            assert ready_raw, "daemon closed connection before sending ready line"
            ready = json.loads(ready_raw.decode("utf-8"))
            wfile.write((json.dumps({"id": req_id, "sentences": sentences}) + "\n").encode("utf-8"))
            wfile.flush()
            reply_raw = rfile.readline()
            assert reply_raw, "daemon closed connection before sending reply"
            reply = json.loads(reply_raw.decode("utf-8"))
            return ready, reply
        finally:
            rfile.close()
            wfile.close()


def test_serve_unix_end_to_end_clients_disconnect_permissions_and_idle_exit():
    sock_path = _short_sock_path("d.sock")
    proc = subprocess.Popen(
        [
            sys.executable,
            str(TUNITS),
            "--serve-unix",
            str(sock_path),
            "--idle-timeout",
            "2",
        ],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    try:
        assert proc.stdout is not None and proc.stderr is not None
        ready_line = proc.stdout.readline()
        assert ready_line, f"daemon exited before ready; stderr={proc.stderr.read()!r}"
        ready = json.loads(ready_line)
        assert ready.get("ready") is True
        assert ready["capabilities"]["spacy"]["available"] is True

        # Stdio must be detached: stderr reaches EOF while the daemon is still serving.
        assert _reaches_eof(proc.stderr, seconds=1.5), "the daemon kept its stderr attached after ready"
        assert proc.poll() is None, "the daemon exited before the detachment check finished"

        # Socket must exist with 0600 permissions.
        mode = stat.S_IMODE(os.stat(sock_path).st_mode)
        assert mode == 0o600, f"expected 0o600 socket permissions, got {oct(mode)}"

        # Client 1: normal request/reply.
        c1_ready, c1_reply = _unix_roundtrip(sock_path, 1, ["The cache warms up quickly."])
        assert c1_ready.get("ready") is True
        assert c1_reply["id"] == 1
        assert "error" not in c1_reply
        assert len(c1_reply["results"]) == 1

        # Abrupt client disconnect (connect and immediately close) must not crash daemon.
        with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as abrupt:
            abrupt.settimeout(5)
            abrupt.connect(str(sock_path))

        # Client 2: still works after abrupt disconnect.
        c2_ready, c2_reply = _unix_roundtrip(sock_path, 2, ["Slack routes alerts to teams."])
        assert c2_ready.get("ready") is True
        assert c2_reply["id"] == 2
        assert "error" not in c2_reply
        assert len(c2_reply["results"]) == 1

        # Idle timeout (~2s) must cause clean exit and socket removal.
        rc = proc.wait(timeout=10)
        assert rc == 0
        assert not sock_path.exists(), "socket file was not cleaned up on idle exit"
    finally:
        if proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()
        if sock_path.exists():
            sock_path.unlink(missing_ok=True)
        sock_path.parent.rmdir()


def test_serve_unix_sigterm_exits_cleanly_and_preserves_replaced_socket():
    sock_path = _short_sock_path("sig.sock")
    proc = subprocess.Popen(
        [
            sys.executable,
            str(TUNITS),
            "--serve-unix",
            str(sock_path),
            "--idle-timeout",
            "60",
        ],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    try:
        assert proc.stdout is not None
        ready_line = proc.stdout.readline()
        assert ready_line
        assert json.loads(ready_line).get("ready") is True
        assert sock_path.exists()

        # Replace socket_path with a different inode to ensure cleanup checks dev/ino.
        replacement = sock_path.with_name("replacement.tmp")
        replacement.write_text("do-not-delete", encoding="utf-8")
        os.replace(replacement, sock_path)

        proc.send_signal(signal.SIGTERM)
        rc = proc.wait(timeout=10)
        assert rc == 0
        assert sock_path.exists(), "daemon unlinked a replacement file with a different inode"
        assert sock_path.read_text(encoding="utf-8") == "do-not-delete"
    finally:
        if proc.poll() is None:
            proc.kill()
            proc.wait(timeout=5)
        sock_path.unlink(missing_ok=True)
        sock_path.parent.rmdir()


def test_serve_unix_allows_concurrent_client_while_another_sends_nothing():
    sock_path = _short_sock_path("conc.sock")
    proc = subprocess.Popen(
        [
            sys.executable,
            str(TUNITS),
            "--serve-unix",
            str(sock_path),
            "--idle-timeout",
            "2",
        ],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    try:
        assert proc.stdout is not None
        ready_line = proc.stdout.readline()
        assert ready_line
        assert json.loads(ready_line).get("ready") is True

        # Client 1 connects, reads ready, and sends nothing while staying open.
        with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as idle_conn:
            idle_conn.settimeout(10)
            idle_conn.connect(str(sock_path))
            idle_rfile = idle_conn.makefile("rb")
            try:
                idle_ready = idle_rfile.readline()
                assert idle_ready
                assert json.loads(idle_ready.decode("utf-8")).get("ready") is True

                # Client 2 must still receive ready and complete a roundtrip promptly.
                c2_ready, c2_reply = _unix_roundtrip(
                    sock_path, 7, ["The daemon handles concurrent clients."]
                )
                assert c2_ready.get("ready") is True
                assert c2_reply["id"] == 7
                assert "error" not in c2_reply
                assert len(c2_reply["results"]) == 1
            finally:
                idle_rfile.close()

        # After all clients disconnect, idle timeout exits cleanly.
        rc = proc.wait(timeout=10)
        assert rc == 0
        assert not sock_path.exists()
    finally:
        if proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()
        sock_path.unlink(missing_ok=True)
        sock_path.parent.rmdir()


def _existing_hf_hub_cache() -> Path:
    configured = os.environ.get("SESAME_MODEL_CACHE", "").strip()
    if configured:
        return Path(configured).expanduser().resolve() / "hub"
    from huggingface_hub import constants as hf_constants

    return Path(hf_constants.HF_HUB_CACHE).expanduser().resolve()


def test_serve_unix_recovers_gliner_after_cache_repaired_at_same_path(tmp_path):
    real_hub = _existing_hf_hub_cache()
    if not real_hub.is_dir():
        pytest.skip(f"pre-fetched HF hub cache not found at {real_hub}")

    cache_root = tmp_path / "model-cache"
    cache_root.mkdir()
    sock_path = _short_sock_path("gliner-heal.sock")
    env = os.environ.copy()
    env["SESAME_MODEL_CACHE"] = str(cache_root)

    proc = subprocess.Popen(
        [
            sys.executable,
            str(TUNITS),
            "--serve-unix",
            str(sock_path),
            "--idle-timeout",
            "10",
        ],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        env=env,
    )
    try:
        assert proc.stdout is not None
        ready_line = proc.stdout.readline()
        assert ready_line
        startup_ready = json.loads(ready_line)
        assert startup_ready.get("ready") is True
        assert startup_ready["capabilities"]["spacy"]["available"] is True
        assert startup_ready["capabilities"]["gliner"]["available"] is False

        # Client 1 sees degraded GLiNER while cache is missing.
        c1_ready, c1_reply = _unix_roundtrip(sock_path, 1, ["Slack routes alerts to Kubernetes."])
        assert c1_ready["capabilities"]["gliner"]["available"] is False
        assert "error" not in c1_reply

        # Repair the cache at the exact same SESAME_MODEL_CACHE path.
        (cache_root / "hub").symlink_to(real_hub, target_is_directory=True)

        # Client 2 on the same daemon must recover GLiNER availability and extract entities.
        c2_ready, c2_reply = _unix_roundtrip(sock_path, 2, ["Slack routes alerts to Kubernetes."])
        assert c2_ready["capabilities"]["gliner"]["available"] is True, (
            f"expected daemon to recover GLiNER after cache repair, got {c2_ready['capabilities']['gliner']!r}"
        )
        assert "error" not in c2_reply
        assert c2_reply["results"][0].get("gliner_error") is None
        assert c2_reply["results"][0].get("entities"), (
            f"expected GLiNER entities after cache repair, got {c2_reply['results'][0]!r}"
        )
    finally:
        if proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()
        sock_path.unlink(missing_ok=True)
        sock_path.parent.rmdir()


def test_serve_unix_discards_disconnected_queued_client_before_parse(tmp_path):
    sock_path = _short_sock_path("qdisc.sock")
    block_entered = tmp_path / "block_entered"
    unblock_file = tmp_path / "unblock"
    parse_log = tmp_path / "parse_log.jsonl"
    worker_exits = tmp_path / "worker_exits.log"

    harness = f"""
import json, pathlib, sys, threading, time
sys.path.insert(0, {str(TUNITS.parent)!r})
import tunits

block_entered = pathlib.Path({str(block_entered)!r})
unblock_file = pathlib.Path({str(unblock_file)!r})
parse_log = pathlib.Path({str(parse_log)!r})
worker_exits = pathlib.Path({str(worker_exits)!r})
orig_serve = tunits.serve
exit_lock = threading.Lock()

def tracked_serve(*args, **kwargs):
    try:
        return orig_serve(*args, **kwargs)
    finally:
        with exit_lock:
            with worker_exits.open("a", encoding="utf-8") as fh:
                fh.write("exit\\n")
def fake_load_models():
    return object(), object(), {{
        "ready": True,
        "model": "fake",
        "capabilities": {{
            "spacy": {{"available": True, "model": "fake"}},
            "gliner": {{"available": True, "model": "fake", "revision": "fake"}},
        }},
    }}

def fake_parse(nlp, sentences, immutable_spans=None, gliner_model=None, code_spans=None):
    with parse_log.open("a", encoding="utf-8") as fh:
        fh.write(json.dumps(sentences) + "\\n")
    if sentences == ["BLOCK"]:
        block_entered.write_text("1", encoding="utf-8")
        deadline = time.monotonic() + 10.0
        while not unblock_file.exists() and time.monotonic() < deadline:
            time.sleep(0.02)
    return [{{"fragment": False, "t_units": [{{"clauses": 1, "start": 0, "end": len(s)}}], "action_units": 0, "enumerations": [], "entities": []}} for s in sentences]

tunits._load_models = fake_load_models
tunits.parse = fake_parse
tunits.serve = tracked_serve
sys.argv = ["tunits.py", "--serve-unix", {str(sock_path)!r}, "--idle-timeout", "5"]
tunits.main()
"""
    proc = subprocess.Popen(
        [sys.executable, "-c", harness],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    try:
        assert proc.stdout is not None
        ready_line = proc.stdout.readline()
        assert ready_line and json.loads(ready_line).get("ready") is True

        # Client 1: starts a blocking inference holding parse_lock.
        c1 = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        c1.settimeout(15)
        c1.connect(str(sock_path))
        c1_r = c1.makefile("rb")
        c1_w = c1.makefile("wb")
        assert json.loads(c1_r.readline().decode("utf-8")).get("ready") is True
        c1_w.write((json.dumps({"id": 1, "sentences": ["BLOCK"]}) + "\n").encode("utf-8"))
        c1_w.flush()

        # Wait until Client 1 is inside fake_parse holding parse_lock.
        import time

        deadline = time.monotonic() + 5.0
        while not block_entered.exists() and time.monotonic() < deadline:
            time.sleep(0.02)
        assert block_entered.exists(), "Client 1 never entered parse()"

        # Client 2: queues a request while parse_lock is held, then disconnects before lock release.
        c2 = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        c2.settimeout(5)
        c2.connect(str(sock_path))
        c2_r = c2.makefile("rb")
        c2_w = c2.makefile("wb")
        assert json.loads(c2_r.readline().decode("utf-8")).get("ready") is True
        c2_w.write((json.dumps({"id": 2, "sentences": ["DISCONNECTED_QUEUED"]}) + "\n").encode("utf-8"))
        c2_w.flush()
        time.sleep(0.15)
        c2_r.close()
        c2_w.close()
        c2.close()

        # Client 3: queues a valid request after Client 2 disconnected.
        c3 = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        c3.settimeout(15)
        c3.connect(str(sock_path))
        c3_r = c3.makefile("rb")
        c3_w = c3.makefile("wb")
        assert json.loads(c3_r.readline().decode("utf-8")).get("ready") is True
        c3_w.write((json.dumps({"id": 3, "sentences": ["THIRD_CLIENT"]}) + "\n").encode("utf-8"))
        c3_w.flush()
        time.sleep(0.1)

        # Release Client 1's blocked inference.
        unblock_file.write_text("1", encoding="utf-8")

        c1_reply = json.loads(c1_r.readline().decode("utf-8"))
        assert c1_reply["id"] == 1 and "error" not in c1_reply

        c3_reply = json.loads(c3_r.readline().decode("utf-8"))
        assert c3_reply["id"] == 3 and "error" not in c3_reply

        for fh in (c1_r, c1_w, c3_r, c3_w):
            fh.close()
        c1.close()
        c3.close()

        # Wait until all 3 client workers (including disconnected Client 2) have exited.
        deadline = time.monotonic() + 5.0
        while time.monotonic() < deadline:
            if worker_exits.exists() and len(worker_exits.read_text(encoding="utf-8").splitlines()) >= 3:
                break
            time.sleep(0.02)
        assert worker_exits.exists() and len(worker_exits.read_text(encoding="utf-8").splitlines()) >= 3, (
            "timed out waiting for all 3 client workers to exit"
        )

        called = [json.loads(line) for line in parse_log.read_text(encoding="utf-8").splitlines() if line.strip()]
        assert ["BLOCK"] in called
        assert ["THIRD_CLIENT"] in called
        assert ["DISCONNECTED_QUEUED"] not in called, (
            f"disconnected queued client still invoked parse(): {called!r}"
        )
    finally:
        unblock_file.write_text("1", encoding="utf-8")
        if proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()
        sock_path.unlink(missing_ok=True)
        sock_path.parent.rmdir()
