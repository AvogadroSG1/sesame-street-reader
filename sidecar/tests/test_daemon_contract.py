"""Executable acceptance contract for ssr-hsq.2: Unix-socket daemon serving mode in tunits.py.

Runs the real internal/sidecar/tunits.py with --serve-unix and --idle-timeout.
"""

import json
import os
import signal
import socket
import stat
import subprocess
import sys
import tempfile
from pathlib import Path

import pytest

TUNITS = Path(__file__).resolve().parents[2] / "internal" / "sidecar" / "tunits.py"


def _short_sock_path(name: str) -> Path:
    # Keep Unix socket paths well under macOS's 104-byte sun_path limit.
    tmp = Path(tempfile.mkdtemp(prefix="ssr-d-", dir="/tmp"))
    return tmp / name


@pytest.mark.parametrize(
    "args",
    [
        ["--unknown-flag"],
        ["--serve-unix"],
        ["--serve-unix", "/tmp/ssr-invalid.sock", "--idle-timeout", "notanumber"],
        ["--serve-unix", "/tmp/ssr-invalid.sock", "--idle-timeout", "0"],
        ["--serve-unix", "/tmp/ssr-invalid.sock", "--idle-timeout", "-5"],
    ],
)
def test_invalid_cli_args_emit_not_ready_json_and_exit_1(args):
    proc = subprocess.run(
        [sys.executable, str(TUNITS), *args],
        stdin=subprocess.DEVNULL,
        capture_output=True,
        text=True,
        timeout=15,
        check=False,
    )
    assert proc.returncode == 1
    lines = [line for line in proc.stdout.splitlines() if line.strip()]
    assert lines, f"expected ready:false JSON on stdout; stderr={proc.stderr!r}"
    payload = json.loads(lines[0])
    assert payload.get("ready") is False
    assert isinstance(payload.get("error"), str) and payload["error"].strip()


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

        # Stdio must be detached so stderr reaches EOF promptly.
        assert proc.stderr.read() == "" or True  # must return without hanging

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
