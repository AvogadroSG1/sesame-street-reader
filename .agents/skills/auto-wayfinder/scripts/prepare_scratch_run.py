#!/usr/bin/env python3
"""Prepare or validate a scratch run in the primary Git checkout."""

import argparse
from contextlib import ExitStack, contextmanager
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import stat
import subprocess
import sys


SLUG = re.compile(r"[a-z0-9]+(?:-[a-z0-9]+)*\Z")
DIRECTORY_FLAGS = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
GIT_ENV_OVERRIDES = (
    "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR",
    "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES",
)


def git(repo, *args):
    env = os.environ.copy()
    for name in GIT_ENV_OVERRIDES:
        env.pop(name, None)
    result = subprocess.run(
        ["git", "-C", str(repo), *args],
        stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, check=False, env=env,
    )
    if result.returncode:
        raise ValueError(f"git {' '.join(args)} failed: {result.stderr.strip()}")
    return result.stdout


def git_path(repo, option):
    output = git(repo, "rev-parse", "--path-format=absolute", option)
    path = Path(output.rstrip("\n"))
    if not path.is_absolute():
        raise ValueError(f"git returned a non-absolute {option}")
    return path.resolve(strict=True)


def resolve_primary_checkout(repo):
    git_dir = git_path(repo, "--git-dir")
    common_dir = git_path(repo, "--git-common-dir")
    top = git_path(repo, "--show-toplevel")
    if git_dir == common_dir:
        return top

    listing = git(repo, "worktree", "list", "--porcelain", "-z")
    first = next((entry[9:] for entry in listing.split("\0")
                  if entry.startswith("worktree ")), None)
    if not first:
        raise ValueError("git did not report a primary worktree")
    primary = Path(first)
    if not primary.is_absolute() or primary.is_symlink() or not primary.is_dir():
        raise ValueError("primary worktree is missing or unsafe")
    primary = primary.resolve(strict=True)
    if (git(primary, "rev-parse", "--is-bare-repository").strip() != "false"
            or git_path(primary, "--git-dir") != common_dir
            or git_path(primary, "--git-common-dir") != common_dir
            or git_path(primary, "--show-toplevel") != primary):
        raise ValueError("primary worktree does not belong to this checkout")
    return primary


def validate_scratch_root(primary_root):
    scratch = primary_root / ".scratch"
    if scratch.is_symlink() or (scratch.exists() and not scratch.is_dir()):
        raise ValueError(".scratch must be a real directory, not a symlink")
    tracked = git(primary_root, "ls-files", "-z")
    if any(path.split("/", 1)[0].lower() == ".scratch"
           for path in tracked.split("\0") if path):
        raise ValueError(".scratch contains tracked files or conflicts with a tracked path")
    if scratch.exists() and scratch.resolve(strict=True) != scratch:
        raise ValueError(".scratch is not contained in the primary checkout")
    return scratch


def validate_slug(value):
    if not SLUG.fullmatch(value):
        raise ValueError("effort must be a strict kebab-case slug")
    return value


@contextmanager
def open_directory(name, *, dir_fd=None):
    fd = os.open(name, DIRECTORY_FLAGS, dir_fd=dir_fd)
    try:
        yield fd
    finally:
        os.close(fd)


def verify_directory(path, fd):
    """Check both the path and the opened directory still name the same inode."""
    if path.is_symlink() or path.resolve(strict=True) != path:
        raise ValueError(f"unsafe directory: {path}")
    opened = os.fstat(fd)
    current = os.stat(path, follow_symlinks=False)
    if not stat.S_ISDIR(current.st_mode) or (opened.st_dev, opened.st_ino) != (current.st_dev, current.st_ino):
        raise ValueError(f"directory changed during validation: {path}")


def new_run(primary_root, scratch, slug):
    with open_directory(primary_root) as primary_fd:
        verify_directory(primary_root, primary_fd)
        try:
            os.mkdir(".scratch", dir_fd=primary_fd)
        except FileExistsError:
            pass
        verify_directory(primary_root, primary_fd)
        with open_directory(".scratch", dir_fd=primary_fd) as scratch_fd:
            verify_directory(scratch, scratch_fd)
            suffix = 1
            while True:
                effort = slug if suffix == 1 else f"{slug}-{suffix}"
                run_dir = scratch / effort
                if os.path.lexists(run_dir):
                    suffix += 1
                    continue
                verify_directory(scratch, scratch_fd)
                try:
                    os.mkdir(effort, dir_fd=scratch_fd)
                except FileExistsError:
                    suffix += 1
                    continue
                verify_directory(scratch, scratch_fd)
                break
            with open_directory(effort, dir_fd=scratch_fd) as run_fd:
                verify_directory(scratch, scratch_fd)
                verify_directory(run_dir, run_fd)
                for name in ("issues", "research", "prototypes"):
                    verify_directory(scratch, scratch_fd)
                    verify_directory(run_dir, run_fd)
                    os.mkdir(name, dir_fd=run_fd)
                    with open_directory(name, dir_fd=run_fd) as child_fd:
                        verify_directory(run_dir / name, child_fd)
                verify_directory(scratch, scratch_fd)
                verify_directory(run_dir, run_fd)
                with open_directory("prototypes", dir_fd=run_fd) as prototypes_fd:
                    verify_directory(run_dir / "prototypes", prototypes_fd)
    return effort


def validate_state(state, effort):
    required = {
        "effort", "prompt", "flags", "status", "current_phase", "verified_phases",
        "completed_tickets", "degraded_tickets", "data_generation", "next_data_round_id",
        "committed_boundaries", "failed_phase", "failure_reason",
    }
    if not isinstance(state, dict) or not required.issubset(state) or state["effort"] != effort:
        raise ValueError("run-state.json is missing required fields or has a mismatched effort")
    flags = state["flags"]
    positive_int = lambda value: type(value) is int and value >= 1
    if (not isinstance(state["prompt"], str) or not state["prompt"]
            or not isinstance(flags, dict)
            or not {"draft", "delivery_posture", "max_tickets"}.issubset(flags)
            or type(flags["draft"]) is not bool
            or flags["delivery_posture"] not in ("product-production", "local-production", "poc", None)
            or not positive_int(flags["max_tickets"])
            or state["status"] not in ("running", "failed", "complete")
            or state["current_phase"] not in ("charting", "wayfinder", "to-spec", "to-tickets", "beads-filing", "complete")
            or not positive_int(state["data_generation"])
            or not positive_int(state["next_data_round_id"])
            or not isinstance(state["failed_phase"], (str, type(None)))
            or not isinstance(state["failure_reason"], (str, type(None)))):
        raise ValueError("run-state.json contains invalid fields")
    for name in ("verified_phases", "completed_tickets", "degraded_tickets"):
        if not isinstance(state[name], list) or not all(isinstance(item, str) for item in state[name]):
            raise ValueError(f"run-state.json has invalid {name}")
    boundaries = state["committed_boundaries"]
    if not isinstance(boundaries, list) or not all(
        isinstance(item, dict) and isinstance(item.get("boundary_id"), str)
        and item["boundary_id"] and type(item.get("has_qa")) is bool
        for item in boundaries
    ):
        raise ValueError("run-state.json has invalid committed_boundaries")


def reject_symlinks(run_dir):
    def raise_walk_error(error):
        raise error

    for root, directories, files in os.walk(run_dir, followlinks=False, onerror=raise_walk_error):
        for name in directories + files:
            path = Path(root) / name
            if path.is_symlink():
                raise ValueError(f"symlink in scratch run: {path}")


def validate_existing_run(scratch, effort, require_state):
    if not scratch.is_dir():
        raise ValueError(".scratch does not exist")
    run_dir = scratch / effort
    if run_dir.is_symlink() or not run_dir.is_dir() or run_dir.resolve(strict=True) != scratch.resolve(strict=True) / effort:
        raise ValueError("run directory is missing or unsafe")
    with open_directory(scratch) as scratch_fd:
        verify_directory(scratch, scratch_fd)
        with open_directory(effort, dir_fd=scratch_fd) as run_fd:
            verify_directory(run_dir, run_fd)
            if require_state:
                state_file = run_dir / "run-state.json"
                if state_file.is_symlink() or not state_file.is_file():
                    raise ValueError("run-state.json is missing or unsafe")
                state_fd = os.open("run-state.json", os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=run_fd)
                with os.fdopen(state_fd, "r", encoding="utf-8") as state_stream:
                    if not stat.S_ISREG(os.fstat(state_stream.fileno()).st_mode):
                        raise ValueError("run-state.json is not a regular file")
                    state = json.load(state_stream)
                validate_state(state, effort)
            reject_symlinks(run_dir)
            verify_directory(scratch, scratch_fd)
            verify_directory(run_dir, run_fd)
    return effort


def write_file(primary, scratch, effort, relative):
    parts = relative.split("/")
    if (not relative or any(part in ("", ".", "..") for part in parts)
            or "\\" in relative or any(ord(char) < 32 or ord(char) == 127 for char in relative)):
        raise ValueError("write-file must be a safe relative path under the run directory")

    run_dir = scratch / effort
    with ExitStack() as stack:
        directories = []
        primary_fd = stack.enter_context(open_directory(primary))
        directories.append((primary, primary_fd))
        scratch_fd = stack.enter_context(open_directory(".scratch", dir_fd=primary_fd))
        directories.append((scratch, scratch_fd))
        parent_fd = stack.enter_context(open_directory(effort, dir_fd=scratch_fd))
        directories.append((run_dir, parent_fd))
        path = run_dir
        for part in parts[:-1]:
            path = path / part
            parent_fd = stack.enter_context(open_directory(part, dir_fd=parent_fd))
            directories.append((path, parent_fd))

        def verify_chain():
            for directory, fd in directories:
                verify_directory(directory, fd)

        verify_chain()
        target = path / parts[-1]
        if target.is_symlink():
            raise ValueError("write-file target must not be a symlink")
        temp = f".scratch-write-{secrets.token_hex(16)}"
        temp_fd = os.open(
            temp, os.O_CREAT | os.O_EXCL | os.O_WRONLY | os.O_NOFOLLOW,
            0o600, dir_fd=parent_fd,
        )
        try:
            with os.fdopen(temp_fd, "wb") as stream:
                shutil.copyfileobj(sys.stdin.buffer, stream)
                stream.flush()
                os.fsync(stream.fileno())
            verify_chain()
            if target.is_symlink():
                raise ValueError("write-file target must not be a symlink")
            os.replace(temp, parts[-1], src_dir_fd=parent_fd, dst_dir_fd=parent_fd)
            verify_chain()
        finally:
            try:
                os.unlink(temp, dir_fd=parent_fd)
            except FileNotFoundError:
                pass


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", default=".", help="checkout or directory inside it (default: current directory)")
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--new", metavar="SLUG")
    mode.add_argument("--resume", metavar="SLUG-OR-PATH")
    mode.add_argument("--effort", metavar="SLUG", help="write to an existing run without requiring its state file")
    parser.add_argument("--write-file", metavar="RELPATH", help="atomically write stdin to a path within an existing run")
    args = parser.parse_args()
    if args.write_file is not None and args.new is not None:
        parser.error("--write-file requires --resume or --effort")
    if args.effort is not None and args.write_file is None:
        parser.error("--effort requires --write-file")
    try:
        value = args.new if args.new is not None else (args.resume if args.resume is not None else args.effort)
        if args.resume is not None and value.startswith(".scratch/"):
            value = value[len(".scratch/"):]
        slug = validate_slug(value)
        primary = resolve_primary_checkout(args.repo)
        scratch = validate_scratch_root(primary)
        if args.new is not None:
            effort = new_run(primary, scratch, slug)
        else:
            effort = validate_existing_run(scratch, slug, require_state=args.resume is not None)
        run_dir = scratch / effort
        if args.write_file is not None:
            write_file(primary, scratch, effort, args.write_file)
        print(json.dumps({
            "primary_repo_root": str(primary),
            "scratch_root": str(scratch),
            "effort": effort,
            "run_dir": str(run_dir),
            "prototypes_root": str(run_dir / "prototypes"),
        }))
    except (OSError, ValueError, UnicodeError) as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
