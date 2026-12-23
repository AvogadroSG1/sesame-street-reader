#!/usr/bin/env python3
"""Run throwaway prototype commands in a fail-closed macOS Seatbelt sandbox."""

import argparse
import math
import os
import secrets
import shutil
from pathlib import Path
import subprocess
import sys
import sysconfig
import tempfile


SANDBOX_BIN = Path("/usr/bin/sandbox-exec")
UNAVAILABLE = (
    "SANDBOX-REFUSED [MANUAL-PREREQ]: safe prototype sandbox unavailable; "
    "do not run prototype code; record a high [MANUAL-PREREQ] Review Flag"
)

# Isolated boundary probe run via `python3 -I -c` against the EXACT generated .sb profile.
BOUNDARY_PROBE = r'''
import errno
import os
from pathlib import Path
import socket
import sys

run_dir = Path(sys.argv[1])
probe_file = Path(sys.argv[2])
outside_create = Path(sys.argv[3])

# 1. Host secret env var must be absent.
if "SANDBOX_PROBE_SECRET" in os.environ:
    raise SystemExit("host secret leaked into sandbox")

# 2. Write + read + unlink inside run_dir must succeed.
inside = run_dir / ".sandbox-check.tmp"
inside.write_text("ok", encoding="utf-8")
if inside.read_text(encoding="utf-8") != "ok":
    raise SystemExit("failed inside run_dir readback")
inside.unlink()

# 3. Read of non-allowlisted outside file must fail with EACCES/EPERM.
try:
    probe_file.read_text(encoding="utf-8")
    raise SystemExit("outside file read was not denied")
except PermissionError:
    pass

# 4. Append to outside file must fail with EACCES/EPERM.
try:
    with probe_file.open("a", encoding="utf-8") as fh:
        fh.write("x")
    raise SystemExit("outside file append was not denied")
except PermissionError:
    pass

# 5. Creating a new file outside run_dir must fail with EACCES/EPERM.
try:
    with outside_create.open("x", encoding="utf-8") as fh:
        fh.write("x")
    raise SystemExit("outside file creation was not denied")
except PermissionError:
    pass

# 6. Deleting an outside file must fail with EACCES/EPERM.
try:
    os.unlink(probe_file)
    raise SystemExit("outside file unlink was not denied")
except PermissionError:
    pass

# 7. Network access must fail specifically with EPERM/EACCES from Seatbelt (not ECONNREFUSED).
sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
sock.settimeout(1.0)
try:
    try:
        sock.connect(("127.0.0.1", 1))
        raise SystemExit("network connect was not denied")
    except OSError as exc:
        if exc.errno not in (errno.EPERM, errno.EACCES):
            raise SystemExit(f"network denied with unexpected errno {exc.errno}")
finally:
    sock.close()
'''


def path_literal(path):
    value = str(path)
    if "\n" in value or "\r" in value or "\x00" in value:
        raise ValueError("path contains unsupported control characters")
    return '"' + value.replace("\\", "\\\\").replace('"', '\\"') + '"'


def secret_path(path):
    parts = [part.lower() for part in path.parts]
    return any(
        part.startswith(".env") or part == ".ssh"
        or part.endswith((".pem", ".key")) or part.startswith("id_rsa")
        or (idx > 0 and parts[idx - 1] == ".aws" and part == "credentials")
        for idx, part in enumerate(parts)
    )


def raw_path(value):
    path = Path(value).expanduser().absolute()
    path_literal(path)
    if ".." in path.parts:
        raise ValueError("paths must not contain '..' components")
    return path


def directory_root(value, label):
    raw = raw_path(value)
    if raw.is_symlink():
        raise ValueError(f"{label} must not be a symlink")
    resolved = raw.resolve(strict=True)
    path_literal(resolved)
    if not resolved.is_dir():
        raise ValueError(f"{label} must be an existing directory")
    return raw, resolved


def validate_contained(value, root_raw, root, label, require_exists=True):
    raw = raw_path(value)
    # Accept either the supplied root or its canonical spelling, while checking
    # every component below that root before resolving it.
    for boundary in (root_raw, root):
        try:
            relative = raw.relative_to(boundary)
            break
        except ValueError:
            continue
    else:
        raise ValueError(f"{label} is outside its assigned root")
    if not relative.parts:
        raise ValueError(f"{label} must be strictly inside its assigned root")
    current = boundary
    for part in relative.parts:
        current = current / part
        if current.is_symlink():
            raise ValueError(f"{label} traverses a symlink inside its assigned root")
    resolved = raw.resolve(strict=require_exists)
    path_literal(resolved)
    if resolved == root or root not in resolved.parents:
        raise ValueError(f"{label} escapes its assigned root")
    return resolved


def approved_input_files(value, root_raw, root):
    resolved = validate_contained(value, root_raw, root, "read-only input")
    if secret_path(resolved):
        raise ValueError(f"read-only input points to a restricted secret path: {resolved.name}")
    if resolved.is_file():
        return [resolved]
    if not resolved.is_dir():
        raise ValueError("read-only input must be a regular file or directory")

    def fail_walk(error):
        raise error

    approved = []
    for directory, dirs, files in os.walk(resolved, followlinks=False, onerror=fail_walk):
        for name in dirs + files:
            path = Path(directory) / name
            path_literal(path)
            if path.is_symlink():
                raise ValueError(f"read-only directory contains a symlink: {name}")
            if secret_path(path):
                raise ValueError(f"read-only directory contains a restricted secret path: {name}")
            if name in dirs:
                if not path.is_dir():
                    raise ValueError("read-only directory contains a non-directory entry")
            elif path.is_file():
                approved.append(path)
            else:
                raise ValueError("read-only directory contains a non-regular file")
    return approved


def build_profile(run_dir, inputs):
    rules = [
        "(version 1)",
        "(deny default)",
        '(import "system.sb")',
        "(allow process-exec)",
        "(allow process-fork)",
        "(allow process-info* (target self))",
        "(allow signal (target self))",
        "(allow file-read-metadata)",
        "(deny network*)",
        "(deny mach-lookup)",
        "(deny file-write*)",
        "(deny file-read-data)",
        "(allow file-read-data",
        '  (literal "/")',
    ]
    for path in (
        "/usr/lib",
        "/usr/bin",
        "/usr/share",
        "/bin",
        "/sbin",
        "/System/Library",
        "/System/Cryptexes",
        "/System/Volumes/Preboot",
        "/private/var/db/dyld",
    ):
        rules.append(f"  (subpath {path_literal(path)})")
    paths = sysconfig.get_paths()
    runtime_dirs = {
        Path(paths["stdlib"]).resolve(),
        Path(paths["platstdlib"]).resolve(),
        Path(sys.executable).resolve().parent,
    }
    base_parts = Path(sys.base_prefix).resolve().parts
    if "Python.framework" in base_parts:
        index = base_parts.index("Python.framework")
        if len(base_parts) > index + 2 and base_parts[index + 1] == "Versions":
            runtime_dirs.add(Path(*base_parts[:index + 3]))
    for path in sorted(runtime_dirs):
        if path in (Path(path.anchor), Path.home().resolve(), Path("/usr/local"),
                    Path("/opt/homebrew"), Path("/Library/Frameworks")):
            raise ValueError("Python runtime directory is too broad for sandboxing")
        rules.append(f"  (subpath {path_literal(path)})")
    python3 = shutil.which("python3")
    if python3:
        rules.append(f"  (literal {path_literal(Path(python3).resolve(strict=True))})")
    for path in ("/dev/null", "/dev/urandom", "/dev/random", "/dev/zero"):
        rules.append(f"  (literal {path_literal(path)})")
    rules[-1] += ")"
    rules.append(f"(allow file-read* file-read-data file-write* (subpath {path_literal(run_dir)}))")
    rules.append('(allow file-write* (literal "/dev/null"))')
    for path in inputs:
        rules.append(f"(allow file-read* file-read-data (literal {path_literal(path)}))")
    return "\n".join(rules) + "\n"


def positive_seconds(value):
    try:
        seconds = float(value)
    except ValueError as exc:
        raise argparse.ArgumentTypeError("timeout must be a positive number") from exc
    if not math.isfinite(seconds) or seconds <= 0:
        raise argparse.ArgumentTypeError("timeout must be a positive finite number")
    return seconds


def run_probe(sb_path, run_dir, write_fd, clean_env, timeout):
    probe_name = None
    outside_name = None
    prior = os.environ.get("SANDBOX_PROBE_SECRET")
    try:
        candidate = ".sandbox-probe-" + secrets.token_hex(16)
        fd = os.open(candidate, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW,
                     0o600, dir_fd=write_fd)
        probe_name = candidate
        with os.fdopen(fd, "wb") as probe:
            probe.write(b"probe")
        outside_name = probe_name + ".create"
        probe_path = run_dir.parent / probe_name
        outside_create = run_dir.parent / outside_name
        os.environ["SANDBOX_PROBE_SECRET"] = "secret"
        result = subprocess.run(
            [str(SANDBOX_BIN), "-f", str(sb_path), sys.executable, "-I", "-c", BOUNDARY_PROBE,
             str(run_dir), str(probe_path), str(outside_create)],
            cwd="/",
            env=clean_env,
            stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            close_fds=True,
            timeout=min(timeout, 30.0),
            check=False,
        )
        return result.returncode == 0
    finally:
        if prior is None:
            os.environ.pop("SANDBOX_PROBE_SECRET", None)
        else:
            os.environ["SANDBOX_PROBE_SECRET"] = prior
        if probe_name is not None:
            try:
                os.unlink(probe_name, dir_fd=write_fd)
            except FileNotFoundError:
                pass


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write-root", required=True, help="Verified prototypes root")
    parser.add_argument("--run-dir", required=True)
    parser.add_argument("--read-root", help="Verified root for explicitly approved read-only inputs")
    parser.add_argument("--ro-input", action="append", default=[])
    parser.add_argument("--check", action="store_true")
    parser.add_argument("--timeout", type=positive_seconds, default=60)
    parser.add_argument("command", nargs=argparse.REMAINDER)
    args = parser.parse_args()

    command = args.command
    if command and command[0] == "--":
        command = command[1:]
    if not args.check and not command:
        parser.error("a command is required unless --check is specified")
    if args.check and command:
        parser.error("--check cannot be combined with a command")
    if args.ro_input and not args.read_root:
        parser.error("--read-root is required whenever --ro-input is supplied")

    sb_path = None
    write_fd = None
    run_fd = None
    try:
        write_raw, write_root = directory_root(args.write_root, "write root")
        if write_root == Path(write_root.anchor) or write_root == Path.home().resolve():
            raise ValueError("write root must not be the filesystem root or home directory")
        run_dir = validate_contained(
            args.run_dir, write_raw, write_root, "run directory", require_exists=False
        )
        if run_dir.parent != write_root or ".." in run_dir.name:
            raise ValueError("run directory must be a safe direct child of write root")
        if run_dir in (Path(run_dir.anchor), Path.home().resolve()):
            raise ValueError("run directory must not be the filesystem root or home directory")

        inputs = []
        if args.read_root:
            read_raw, read_root = directory_root(args.read_root, "read root")
            for value in args.ro_input:
                input_path = validate_contained(value, read_raw, read_root, "read-only input")
                for writable in (write_root, run_dir):
                    if input_path == writable or input_path in writable.parents or writable in input_path.parents:
                        raise ValueError("read-only input must not overlap writable paths")
                inputs.extend(approved_input_files(value, read_raw, read_root))

        # Validate inputs even when Seatbelt is unavailable, before any setup writes.
        if (
            os.environ.get("AUTO_WAYFINDER_DISABLE_SANDBOX") == "1"
            or sys.platform != "darwin"
            or not SANDBOX_BIN.is_file()
            or not os.access(SANDBOX_BIN, os.X_OK)
        ):
            print(UNAVAILABLE, file=sys.stderr)
            return 3

        flags = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
        expected_write = os.stat(write_root, follow_symlinks=False)
        write_fd = os.open(write_root, flags)
        opened_write = os.fstat(write_fd)
        if (expected_write.st_dev, expected_write.st_ino) != (opened_write.st_dev, opened_write.st_ino):
            raise ValueError("write root changed during sandbox setup")
        try:
            os.mkdir(run_dir.name, dir_fd=write_fd)
        except FileExistsError:
            pass
        run_fd = os.open(run_dir.name, flags, dir_fd=write_fd)
        expected_run = os.stat(run_dir, follow_symlinks=False)
        opened_run = os.fstat(run_fd)
        if (expected_run.st_dev, expected_run.st_ino) != (opened_run.st_dev, opened_run.st_ino):
            raise ValueError("run directory changed during sandbox setup")

        home = run_dir / ".sandbox-home"
        tmp = run_dir / ".sandbox-tmp"
        for name in (home.name, tmp.name):
            try:
                os.mkdir(name, dir_fd=run_fd)
            except FileExistsError:
                pass
            child_fd = os.open(name, flags, dir_fd=run_fd)
            os.close(child_fd)

        clean_env = {
            "PATH": os.pathsep.join(filter(None, (
                str(Path(sys.executable).absolute().parent),
                str(Path(shutil.which("python3")).parent) if shutil.which("python3") else None,
                "/usr/bin", "/bin",
            ))),
            "LANG": "C.UTF-8",
            "LC_ALL": "C.UTF-8",
            "HOME": str(home),
            "TMPDIR": str(tmp),
            "NO_COLOR": "1",
        }

        with tempfile.NamedTemporaryFile(mode="w", encoding="utf-8", suffix=".sb", delete=False) as sb:
            sb_path = Path(sb.name)
            sb.write(build_profile(run_dir, inputs))

        # Always prove the EXACT generated profile before running any prototype command.
        if not run_probe(sb_path, run_dir, write_fd, clean_env, args.timeout):
            print(UNAVAILABLE, file=sys.stderr)
            return 3
        if args.check:
            return 0

        result = subprocess.run(
            [str(SANDBOX_BIN), "-f", str(sb_path), *command],
            cwd=run_dir,
            env=clean_env,
            stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            close_fds=True,
            timeout=args.timeout,
            check=False,
        )
        if result.stdout:
            sys.stdout.buffer.write(result.stdout)
            sys.stdout.buffer.flush()
        if result.stderr:
            sys.stderr.buffer.write(result.stderr)
            sys.stderr.buffer.flush()
        return result.returncode
    except (OSError, ValueError, subprocess.TimeoutExpired) as exc:
        print(f"{UNAVAILABLE}: {exc}", file=sys.stderr)
        return 3
    finally:
        if sb_path is not None:
            sb_path.unlink(missing_ok=True)
        if run_fd is not None:
            os.close(run_fd)
        if write_fd is not None:
            os.close(write_fd)


if __name__ == "__main__":
    sys.exit(main())
