#!/usr/bin/env python3
"""Extract redacted, non-Wayfinder human-source log entries in a UTC window."""

import argparse
from contextlib import closing
from datetime import date, datetime, timedelta, timezone
import json
import os
from pathlib import Path
import re
import sqlite3
import stat
import sys


LEADING_WRAPPER = re.compile(r"^\s*(?:<(?:system-reminder|kandev-system|system-notice)\b[^>]*>[\s\S]*?</(?:system-reminder|kandev-system|system-notice)>\s*)+", re.IGNORECASE)
INVOCATION = re.compile(r"^\s*/(?:skill:)?auto-wayfinder(?:\s|$)", re.IGNORECASE)
SESSION_TITLE = INVOCATION
WIRE_HEADER = re.compile(r"^\s*Data-Round-ID:\s*\d+", re.MULTILINE)
SKILL_PATH = re.compile(r"(?:skill://auto-wayfinder|(?:^|[/\s\"'~])(?:\.agents/skills|skills/ai-workflow)/auto-wayfinder)(?=$|[/\s\"'?#])", re.IGNORECASE)
SKILL_URI = re.compile(r"skill://auto-wayfinder(?=$|[/\s\"'?#])", re.IGNORECASE)
AGENT_PATH = re.compile(r"agent://(?:Data|ChartingWorker|Ticket[^\s/\"']*Worker|ToSpecWorker|ToTicketsWorker)[^\s/\"']*", re.IGNORECASE)
WORKER = re.compile(r"(?:Data(?:\d+|-\d+)?|ChartingWorker|Ticket\d*Worker|ToSpecWorker|ToTicketsWorker)", re.IGNORECASE)
PEM_BEGIN = re.compile(r"-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----")
REDACTIONS = (
    (re.compile(r"-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----|-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----(?:[ \t]*\r?\n(?:[A-Za-z0-9+/= \t]+|Proc-Type:.*|DEK-Info:.*))*"), "[REDACTED:PRIVATE_KEY]"),
    (re.compile(r"(?<![A-Za-z0-9])(?:ghp_[A-Za-z0-9]{10,}|github_pat_[A-Za-z0-9_]{10,}|gho_[A-Za-z0-9]{10,})"), "[REDACTED:GITHUB_TOKEN]"),
    (re.compile(r"(?<![A-Za-z0-9])sk-[A-Za-z0-9_-]{10,}"), "[REDACTED:API_KEY]"),
    (re.compile(r"\bbearer\s+[A-Za-z0-9\-._~+/]{8,}=*", re.IGNORECASE), "[REDACTED:BEARER_TOKEN]"),
    (re.compile(r"(?<![A-Za-z0-9])AKIA[0-9A-Z]{16}(?![A-Za-z0-9])"), "[REDACTED:AWS_KEY]"),
    (re.compile(r"(?<![A-Za-z0-9])xox[bpas]-[A-Za-z0-9-]{10,}"), "[REDACTED:SLACK_TOKEN]"),
    (re.compile(r"(?<![A-Za-z0-9])AIza[0-9A-Za-z_-]{20,}"), "[REDACTED:GOOGLE_API_KEY]"),
    (re.compile(r"\bauthorization:\s*basic\s+[A-Za-z0-9+/=]{8,}", re.IGNORECASE), "[REDACTED:BASIC_AUTH]"),
    (re.compile(r"(?<![A-Za-z0-9])eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}"), "[REDACTED:JWT]"),
    (re.compile(r"://[^/\s:@]+:[^/\s:@]+@"), "://[REDACTED:URL_CREDENTIALS]@"),
)
LOCAL_PATH = r"""(?:/(?:Users|home|srv|var|tmp)/[^\s"'<>]+|[A-Za-z]:\\Users\\[^\s"'<>]+)"""
RESTRICTED = re.compile(r"03-People-Management|\b(?:performance\s+review|compensation|salary|pip|termination|medical|confidential|nda|attorney-client|hr\s+case|social\s+security|ssn)\b|\b(?:private|personal|internal[- ]only|do\s+not\s+share|restricted)\s*:|\[(?:private|confidential|restricted)\]", re.IGNORECASE)
PII = re.compile(r"""[A-Za-z0-9.!#$%&'*+/=?^_`{|}~-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}|(?<!\w)(?:\+?1[-.\s]?)?(?:\(\d{3}\)|\d{3})[-.\s]\d{3}[-.\s]\d{4}\b|\+[1-9]\d{9,14}\b|\b\d{3}-\d{2}-\d{4}\b|(?:ssn|social\s+security|taxpayer\s+id|tin)[^\n\d]{0,12}\d{9}\b""", re.IGNORECASE)
CREDENTIAL_KEY = r"""["']?[A-Za-z0-9_-]*(?:password|passwd|pwd|secret|api[_-]?key|access[_-]?key|signing[_-]?key|client[_-]?secret|access[_-]?token|private[_-]?key|auth[_-]?token|cookie)["']?"""
PLAINTEXT_CREDENTIAL = re.compile(CREDENTIAL_KEY + r"""\s*[:=]\s*["']?(?!\[REDACTED:)[^\s"',;]{4,}""", re.IGNORECASE)
QUOTED_SECRET = re.compile(CREDENTIAL_KEY + r"""\s*[:=]\s*(["'])(?!\[REDACTED:)""", re.IGNORECASE)
SECRET_PATH = re.compile(r"""(?<![A-Za-z0-9._-])\.env(?:\.[A-Za-z0-9_-]+)*(?=$|[/\s"'`,:;\])])|(?:^|[/\s"'`])(?:\.ssh(?:/|$)|\.aws/credentials(?=$|[/\s"'`:;,\])])|[^\s/"'`]*\.keychain(?:-db)?(?=$|[/\s"'`:;,\])])|keychain[\s_-]+dump\b)""", re.IGNORECASE)
PREF_VERB = re.compile(r"\b(?:prefer|always|never|keep|use|avoid|must|should|require|default|decouple|fail[- ]closed|run|write|document|enforce|validate|check|target|split|fold|reuse|strict)\b", re.IGNORECASE)
ENG_DOMAIN = re.compile(r"(?:\bgo\s+(?:stdlib|parser|cli|daemon|daemons|code|test|tests|module|binary|binaries|service|http|net/http)\b|\bin\s+go\b|\b(?:golang|python|rust|typescript|c#|bash|cli|bdd|tdd|ddd|hexagonal|stdlib|mise|beads|forge|instill|kandev|worktree|git|sql|sqlite|json|yaml|schema|schemas|validator|validators|sandbox|test|tests|lint|ci|api|http|mcp|adr|doc|docs|flag|parser|package|packages|util|stdout|stderr|exit\s+code|profile|skill|skills|wayfinder|benchmark|timing|timings|eval|daemon|daemons|zip|member|paths?|gate|gates|framework|frameworks|deps)\b)", re.IGNORECASE)


def clean(value):
    value = str(value or "")
    for pattern, replacement in REDACTIONS:
        value = pattern.sub(replacement, value)
    return value


def withhold_reason(text, cwd, path):
    context = "\n".join((str(cwd or ""), str(path or ""), text))
    if RESTRICTED.search(context):
        return "restricted_private_content"
    if PII.search(text):
        return "pii_detected"
    if PLAINTEXT_CREDENTIAL.search(text):
        return "plaintext_credential"
    if SECRET_PATH.search(context.replace("\\", "/")):
        return "unsafe_secret_path"
    return None


def unique_json_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("duplicate key in manifest")
        result[key] = value
    return result


def read_approved_manifest(path):
    if path is None:
        return {"approved_session_ids": set(), "approved_files": set()}
    path = path.expanduser()
    if path.is_symlink():
        raise ValueError("invalid approval manifest")
    flags = os.O_RDONLY | getattr(os, "O_NOFOLLOW", 0) | getattr(os, "O_NONBLOCK", 0)
    with os.fdopen(os.open(path, flags), encoding="utf-8") as stream:
        if not stat.S_ISREG(os.fstat(stream.fileno()).st_mode):
            raise ValueError("invalid approval manifest")
        data = json.load(stream, object_pairs_hook=unique_json_object)
    keys = ("approved_session_ids", "approved_files")
    if not isinstance(data, dict) or any(key not in keys for key in data):
        raise ValueError("invalid approval manifest")
    if any(not isinstance(data.get(key, []), list) or
           any(not isinstance(value, str) for value in data.get(key, [])) for key in keys):
        raise ValueError("invalid approval manifest")
    approved_files = set()
    for value in data.get("approved_files", []):
        candidate = Path(value)
        if not candidate.is_absolute() and os.sep not in value:
            raise ValueError("ambiguous approved file")
        if not candidate.is_absolute():
            candidate = path.resolve().parent / candidate
        candidate = candidate.resolve(strict=True)
        if not candidate.is_file():
            raise ValueError("invalid approved file")
        approved_files.add(candidate)
    return {"approved_session_ids": set(data.get("approved_session_ids", [])),
            "approved_files": approved_files}


def clearance_source(raw_text, sanitized_text, group, manifest, limit):
    if not sanitized_text.strip() or len(raw_text) > limit or len(sanitized_text) > limit:
        return None
    if ((group["id"] and group["id"] in manifest["approved_session_ids"]) or
            (group["path"] and group["path"].resolve() in manifest["approved_files"])):
        return "approved_manifest"
    if PREF_VERB.search(sanitized_text) and ENG_DOMAIN.search(sanitized_text):
        return "local_engineering_classifier"
    return None


def closing_quote(text, quote, start):
    for index in range(start, len(text)):
        if text[index] == quote:
            backslashes = 0
            previous = index - 1
            while previous >= 0 and text[previous] == "\\":
                backslashes += 1
                previous -= 1
            if backslashes % 2 == 0:
                return index
    return -1


def secret_blocks(text, quote, pem_open):
    continuation = bool(quote or pem_open)
    if quote:
        end = closing_quote(text, quote, 0)
        start = len(text) if end < 0 else end + 1
        if end >= 0:
            quote = None
    else:
        start = 0
    while not quote:
        match = QUOTED_SECRET.search(text, start)
        if not match:
            break
        end = closing_quote(text, match.group(1), match.end())
        if end < 0:
            quote = match.group(1)
            break
        start = end + 1
    for match in re.finditer(r"-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----|-----END [A-Z0-9 ]*PRIVATE KEY-----", text):
        pem_open = bool(PEM_BEGIN.fullmatch(match.group()))
    return continuation, quote, pem_open


def timestamp(value):
    if value is not None and (isinstance(value, bool) or not isinstance(value, (str, int, float))):
        raise ValueError(f"invalid timestamp type: {type(value).__name__}")
    try:
        if value is None:
            return None
        if isinstance(value, (int, float)) or (isinstance(value, str) and re.fullmatch(r"-?\d+(?:\.\d+)?", value)):
            seconds = float(value)
            if abs(seconds) >= 1e12:
                seconds /= 1000
            return datetime.fromtimestamp(seconds, timezone.utc)
        parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
        if parsed.tzinfo is None:
            parsed = parsed.replace(tzinfo=timezone.utc)
        return parsed.astimezone(timezone.utc)
    except (ValueError, TypeError, OverflowError, OSError):
        return None


def iso(value):
    return value.isoformat(timespec="microseconds").replace("+00:00", "Z")


def scratch(path):
    return ".scratch" in Path(path).parts


def normalized(path, base):
    path = Path(path).expanduser()
    return (path if path.is_absolute() else base / path).resolve()


def worker_metadata(value):
    if isinstance(value, dict):
        return any((key.lower() in ("agent", "agentname", "agent_name", "name", "subagent") and
                    isinstance(item, str) and WORKER.fullmatch(item)) or worker_metadata(item)
                   for key, item in value.items())
    if isinstance(value, list):
        return any(worker_metadata(item) for item in value)
    return False


def content_text(value):
    if isinstance(value, str):
        return value
    if isinstance(value, list):
        return "\n".join(filter(None, (content_text(item) for item in value)))
    if isinstance(value, dict):
        if value.get("type") in (None, "text", "input_text", "output_text"):
            return content_text(value.get("text", value.get("content", "")))
    return ""


def json_records(path):
    if scratch(path) or scratch(path.resolve()) or not path.exists():
        return
    if path.is_symlink() or not path.is_file():
        raise ValueError(f"invalid JSONL file: {path}")
    try:
        with path.open(encoding="utf-8") as stream:
            for number, line in enumerate(stream, 1):
                try:
                    record = json.loads(line)
                except ValueError as exc:
                    raise ValueError(f"malformed JSONL in {path} at line {number}: {exc.msg}") from exc
                if not isinstance(record, dict):
                    raise ValueError(f"non-object JSONL in {path} at line {number}")
                yield number, record
    except (OSError, UnicodeError) as exc:
        raise ValueError(f"cannot read JSONL {path}: {exc}") from exc


def read_db(db, statements, optional_table=None):
    if scratch(db) or scratch(db.resolve()) or not db.exists():
        return [[] for _ in statements], []
    try:
        with closing(sqlite3.connect(db.resolve().as_uri() + "?mode=ro", uri=True)) as connection:
            connection.execute("BEGIN")
            results = [connection.execute(sql).fetchall() for sql in statements]
            optional = []
            if optional_table and connection.execute(
                    "SELECT 1 FROM sqlite_master WHERE type='table' AND name=?", (optional_table,)
            ).fetchone():
                optional = connection.execute("SELECT session_id, title FROM session_titles").fetchall()
            return results, optional
    except sqlite3.Error as exc:
        raise ValueError(f"cannot query SQLite database {db}: {exc}") from exc


def parent_link(record):
    for item in (record, record.get("payload")):
        if not isinstance(item, dict):
            continue
        parent = item.get("parentSession") or item.get("parent_thread_id")
        source = item.get("source")
        if not parent and isinstance(source, dict):
            subagent = source.get("subagent")
            spawn = subagent.get("thread_spawn") if isinstance(subagent, dict) else None
            if isinstance(spawn, dict):
                parent = spawn.get("parent_thread_id")
        if parent:
            return str(parent)
    return ""


def string_values(value):
    if isinstance(value, str):
        yield value
    elif isinstance(value, dict):
        for item in value.values():
            yield from string_values(item)
    elif isinstance(value, list):
        for item in value:
            yield from string_values(item)


def structured_wayfinder(value, tool_block=False):
    if isinstance(value, list):
        return any(structured_wayfinder(item) for item in value)
    if not isinstance(value, dict):
        return False

    kind = str(value.get("type", "")).lower().replace("_", "")
    tool_block = tool_block or kind in ("toolcall", "tooluse", "functioncall")
    if tool_block:
        function = value.get("function")
        call = function if isinstance(function, dict) else value
        name = str(call.get("name") or call.get("tool") or "").lower().rsplit(".", 1)[-1]
        arguments = call.get("arguments", call.get("input", call.get("parameters", call)))
        if isinstance(arguments, str):
            try:
                arguments = json.loads(arguments)
            except (ValueError, TypeError):
                pass
        if worker_metadata(arguments):
            return True
        if isinstance(arguments, dict):
            if name == "skill":
                targets = (arguments.get(key) for key in ("skill", "name", "path"))
                if any(isinstance(target, str) and
                       (target.lower() == "auto-wayfinder" or SKILL_PATH.search(target))
                       for target in targets):
                    return True
            if name == "write":
                destinations = (arguments.get(key) for key in ("path", "target", "to"))
                if any(isinstance(dest, str) and AGENT_PATH.match(dest)
                       for dest in destinations):
                    return True
        elif isinstance(arguments, str):
            if name == "skill" and (arguments.lower() == "auto-wayfinder" or SKILL_PATH.search(arguments)):
                return True
    role = str(value.get("role", "")).lower()
    if role in ("system", "developer") and any(SKILL_URI.search(text) for text in string_values(value)):
        return True
    for key, item in value.items():
        if key.lower().replace("_", "") in ("toolcall", "tooluse", "functioncall"):
            if isinstance(item, list):
                if any(structured_wayfinder(block, tool_block=True) for block in item):
                    return True
            elif structured_wayfinder(item, tool_block=True):
                return True
        elif structured_wayfinder(item):
            return True
    return False


class Collector:
    def __init__(self, omp, codex):
        self.omp, self.codex = omp, codex
        self.groups = []

    def group(self, source, session_id="", path=None, parent="", cwd="", metadata=None):
        group = {"source": source, "id": str(session_id or ""), "path": path,
                 "parent": str(parent or ""), "cwd": str(cwd or ""), "entries": [],
                 "excluded": bool((source != "screen-file" and path and WORKER.fullmatch(path.stem)) or
                                  (cwd and scratch(str(cwd))) or (metadata and worker_metadata(metadata)))}
        self.groups.append(group)
        return group

    @staticmethod
    def inspect(group, value):
        if isinstance(value, dict) and (worker_metadata(value) or structured_wayfinder(value)):
            group["excluded"] = True

    def add(self, group, role, at, text, cwd=None):
        raw_text = str(text or "")
        stripped = LEADING_WRAPPER.sub("", raw_text)
        if (str(role or "").lower() == "user" and INVOCATION.match(stripped)) or (
                str(role or "").lower() in ("assistant", "irc") and WIRE_HEADER.search(raw_text)):
            group["excluded"] = True
        timestamp(at)
        group["entries"].append((str(role or ""), at, raw_text, cwd))

    def transcripts(self):
        db = self.omp / "transcripts.db"
        (files, messages), _ = read_db(db, [
            "SELECT id, path, session_id, cwd FROM files",
            "SELECT file, role, at, text FROM messages",
        ])
        groups = {}
        for file_id, raw_path, session_id, cwd in files:
            raw = Path(str(raw_path)).expanduser() if raw_path else None
            path = Path(os.path.abspath(raw if raw.is_absolute() else self.omp / raw)) if raw else None
            is_link = bool(path and path.is_symlink())
            excluded = bool((raw_path and scratch(raw_path)) or (cwd and scratch(cwd)) or
                            is_link or (path and scratch(path.resolve())))
            if path and not excluded:
                path = normalized(raw_path, self.omp)
            group = self.group("omp-transcript", session_id, path, cwd=cwd)
            group["excluded"] |= excluded
            groups[file_id] = group
        for file_id, role, at, text in messages:
            if file_id in groups:
                self.add(groups[file_id], role, at, text)

    def history(self):
        db = self.omp / "history.db"
        (rows,), titles = read_db(db, [
            "SELECT id, prompt, created_at, cwd, session_id FROM history"
        ], optional_table="session_titles")
        groups = {}
        for row_id, prompt, at, cwd, session_id in rows:
            key = str(session_id) if session_id else f"__anon_omp_{row_id}"
            if key not in groups:
                groups[key] = self.group("omp-history", key, cwd=cwd)
            elif cwd and scratch(str(cwd)):
                groups[key]["excluded"] = True
            self.add(groups[key], "user", at, prompt, cwd=cwd)
        for session_id, title in titles:
            if not session_id:
                continue
            key = str(session_id)
            if key not in groups:
                groups[key] = self.group("omp-history", key)
            if SESSION_TITLE.match(str(title or "")):
                groups[key]["excluded"] = True

    def codex_history(self):
        groups = {}
        for line_no, record in json_records(self.codex / "history.jsonl"):
            session_id = str(record.get("session_id") or f"__anon_codex_{line_no}")
            if session_id not in groups:
                groups[session_id] = self.group("codex-history", session_id)
            group = groups[session_id]
            self.inspect(group, record)
            self.add(group, record.get("role", "user"), record.get("ts"), record.get("text", ""))

    def sessions(self, root, source):
        if scratch(root) or scratch(root.resolve()) or not root.is_dir():
            return
        paths = []
        def walk_error(error):
            raise ValueError(f"cannot scan sessions: {error}")
        for directory, names, files in os.walk(root, followlinks=False, onerror=walk_error):
            names[:] = sorted(name for name in names if name != ".scratch")
            paths.extend(Path(directory) / name for name in files if name.endswith(".jsonl"))
        for path in sorted(paths):
            if path.is_symlink() or scratch(path) or scratch(path.resolve()):
                continue
            group = self.group(source, path=path.resolve())
            for _, record in json_records(path):
                self.inspect(group, record)
                kind = record.get("type")
                payload = record.get("payload")
                parent = parent_link(record)
                if parent:
                    if group["parent"] and group["parent"] != parent:
                        raise ValueError(f"conflicting parent metadata in {path}")
                    group["parent"] = parent
                if kind == "session":
                    group["id"] = str(record.get("id") or group["id"])
                    group["cwd"] = str(record.get("cwd") or group["cwd"])
                    group["excluded"] |= bool(group["cwd"] and scratch(group["cwd"]))
                elif kind == "session_meta" and isinstance(payload, dict):
                    group["id"] = str(payload.get("id") or group["id"])
                    group["excluded"] |= bool(payload.get("cwd") and scratch(str(payload["cwd"])))
                    group["cwd"] = str(payload.get("cwd") or group["cwd"])
                else:
                    message = record.get("message") if kind == "message" else payload
                    if not isinstance(message, dict):
                        message = record if kind in ("message", "text", "response_item") else {}
                        if isinstance(payload, str) and not message.get("text"):
                            message = dict(message, text=payload)
                    role = message.get("role") or record.get("role")
                    text = content_text(message.get("content", message.get("text", message.get("message", ""))))
                    if role is not None or kind in ("message", "text", "response_item"):
                        self.add(group, role, record.get("timestamp", message.get("timestamp")), text)

    @staticmethod
    def screen_json_records(value):
        if isinstance(value, list):
            for item in value:
                yield from Collector.screen_json_records(item)
        elif isinstance(value, dict):
            if "role" in value:
                content = value.get("content", value.get("text", ""))
                def without_roles(item):
                    if isinstance(item, list):
                        return [without_roles(child) for child in item]
                    if isinstance(item, dict):
                        if "role" in item:
                            return ""
                        return {key: without_roles(child) for key, child in item.items()}
                    return item
                yield value["role"], content_text(without_roles(content))
            for item in value.values():
                if isinstance(item, (dict, list)):
                    yield from Collector.screen_json_records(item)

    def screen_dir(self, root, manifest_path=None):
        raw = root.expanduser()
        if raw.is_symlink():
            raise ValueError("invalid screening directory")
        root = raw.resolve()
        if scratch(root) or not root.is_dir():
            raise ValueError("invalid screening directory")
        paths = []
        def walk_error(error):
            raise ValueError("cannot scan screening directory") from error
        for directory, names, files in os.walk(root, followlinks=False, onerror=walk_error):
            names[:] = sorted(name for name in names
                              if name != ".scratch" and not (Path(directory) / name).is_symlink())
            paths.extend(Path(directory) / name for name in files
                         if Path(name).suffix.lower() in (".md", ".txt", ".json"))
        for path in sorted(paths):
            if path.is_symlink() or scratch(path) or (manifest_path and path.resolve() == manifest_path):
                continue
            group = self.group("screen-file", path=path)
            modified = datetime.fromtimestamp(path.stat().st_mtime, timezone.utc)
            text = path.read_text(encoding="utf-8")
            if path.suffix.lower() == ".json":
                value = json.loads(text, object_pairs_hook=unique_json_object)
                records = list(self.screen_json_records(value))
                for role, content in records or [("other", "")]:
                    self.add(group, role, modified.isoformat(), content)
            else:
                self.add(group, "user", modified.isoformat(), text)

    def results(self, cutoff, upper, limit, manifest):
        excluded_ids, excluded_paths = set(), set()
        changed = True
        while changed:
            changed = False
            for group in self.groups:
                path = group["path"]
                parent_path = None
                if group["parent"] and ("/" in group["parent"] or "\\" in group["parent"]):
                    parent_path = normalized(group["parent"], path.parent if path else self.omp)
                linked = (bool(group["parent"]) or
                          (group["id"] and group["id"] in excluded_ids) or
                          (parent_path in excluded_paths) or
                          (path and (path in excluded_paths or any(
                              excluded.with_suffix("") in path.parents for excluded in excluded_paths) or any(
                              session in part for session in excluded_ids for part in path.parent.parts))))
                if linked and not group["excluded"]:
                    group["excluded"] = True
                    changed = True
                if group["excluded"]:
                    if group["id"] and group["id"] not in excluded_ids:
                        excluded_ids.add(group["id"])
                        changed = True
                    if path and path not in excluded_paths:
                        excluded_paths.add(path)
                        changed = True
        def group_key(group, index):
            return (group["source"], group["id"] or
                    (str(group["path"]) if group["path"] else f"__idx_{index}"))

        source_ids = {
            key: f"src-{index:03d}"
            for index, key in enumerate(sorted({
                group_key(group, index) for index, group in enumerate(self.groups) if not group["excluded"]
            }), 1)
        }
        metadata_reasons = {}
        identifiers = set()
        paths = set()
        for group in self.groups:
            if group["id"]:
                identifiers.add(group["id"])
            paths.update(str(value) for value in (group["cwd"], group["path"]) if value)
            for _, _, _, cwd in group["entries"]:
                if cwd:
                    paths.add(str(cwd))
            if group["id"]:
                reasons = metadata_reasons.setdefault(group["id"], set())
                reasons.add(withhold_reason("", group["cwd"], group["path"]))
                reasons.update(withhold_reason("", cwd, None) for _, _, _, cwd in group["entries"] if cwd)
                reasons.discard(None)
        scrub_values = identifiers | paths
        alternatives = [re.escape(value) for value in sorted(scrub_values, key=lambda value: (-len(value), value))]
        scrubber = re.compile("|".join([LOCAL_PATH, *alternatives]))
        withheld = set()
        entries = []
        omp_messages = set()
        for index, group in enumerate(self.groups):
            if group["excluded"]:
                continue
            pem_open = False
            quote = None
            ordered = sorted(
                ((timestamp(at), idx, role, text, cwd) for idx, (role, at, text, cwd) in enumerate(group["entries"])),
                key=lambda item: (item[0] is None, item[0] or 0, item[1]),
            )
            for when, _, role, text, cwd in ordered:
                raw_text = str(text or "")
                if role == "user":
                    raw_text = LEADING_WRAPPER.sub("", raw_text)
                    continuation, quote, pem_open = secret_blocks(raw_text, quote, pem_open)
                if group["source"] != "screen-file" and (when is None or when < cutoff or when >= upper):
                    continue
                if when is None:
                    continue
                source_id = source_ids[group_key(group, index)]
                if role != "user":
                    withheld.add((source_id, group["source"], "non_human_role"))
                    continue
                entry_cwd = group["cwd"] if cwd is None else str(cwd or "")
                metadata = metadata_reasons.get(group["id"], set())
                reason = (("restricted_private_content" if "restricted_private_content" in metadata
                           else min(metadata)) if metadata else None)
                reason = reason or withhold_reason(raw_text, entry_cwd, group["path"])
                if not reason and (continuation or quote):
                    reason = "plaintext_credential"
                if reason:
                    withheld.add((source_id, group["source"], reason))
                    continue
                sanitized = clean(raw_text)
                if group["id"] and group["source"] in ("omp-transcript", "omp-session"):
                    key = (group["id"], iso(when), role, text)
                    if group["source"] == "omp-session" and key in omp_messages:
                        continue
                    if group["source"] == "omp-transcript":
                        omp_messages.add(key)
                sanitized = scrubber.sub(
                    lambda match: "<redacted-id>" if match.group() in identifiers else "<local-path>",
                    sanitized)
                cleared_by = clearance_source(raw_text, sanitized, group, manifest, limit)
                if not cleared_by:
                    withheld.add((source_id, group["source"], "missing_positive_clearance"))
                    continue
                entries.append({"source": group["source"], "source_id": source_id,
                                "timestamp": iso(when), "role": "user",
                                "cleared_by": cleared_by, "text": sanitized})
        entries.sort(key=lambda entry: (entry["timestamp"], entry["source"], entry["source_id"],
                                        entry["role"], entry["text"]))
        withheld_records = [{"source_id": source_id, "source": source, "reason": reason}
                            for source_id, source, reason in sorted(withheld)]
        return len(excluded_ids), entries, withheld_records




def parse_date(value):
    if not re.fullmatch(r"\d{4}-\d{2}-\d{2}", value):
        raise argparse.ArgumentTypeError("date must be YYYY-MM-DD")
    try:
        return date.fromisoformat(value)
    except ValueError as exc:
        raise argparse.ArgumentTypeError("date must be a valid YYYY-MM-DD") from exc


def nonnegative(value):
    try:
        number = int(value)
        if number >= 0:
            return number
    except ValueError:
        pass
    raise argparse.ArgumentTypeError("must be a non-negative integer")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--since", type=parse_date)
    parser.add_argument("--until", type=parse_date, default=datetime.now(timezone.utc).date())
    parser.add_argument("--omp-dir", type=Path, default=Path("~/.omp/agent"))
    parser.add_argument("--codex-dir", type=Path, default=Path("~/.codex"))
    parser.add_argument("--screen-dir", type=Path, action="append", default=[])
    parser.add_argument("--format", choices=("json", "jsonl"), default="json")
    parser.add_argument("--max-chars", type=nonnegative, default=1200)
    parser.add_argument("--approved-manifest", type=Path)
    args = parser.parse_args()
    if args.since is None and not args.screen_dir:
        parser.error("--since or --screen-dir is required")
    if args.since is not None and args.until < args.since:
        parser.error("--until must not precede --since")
    if args.until == date.max:
        parser.error("--until is too late")
    try:
        manifest = read_approved_manifest(args.approved_manifest)
        collector = Collector(args.omp_dir.expanduser(), args.codex_dir.expanduser())
        if args.since is not None:
            collector.transcripts()
            collector.history()
            collector.sessions(collector.omp / "sessions", "omp-session")
            collector.codex_history()
            collector.sessions(collector.codex / "sessions", "codex-session")
        manifest_path = args.approved_manifest.expanduser().resolve() if args.approved_manifest else None
        for root in args.screen_dir:
            collector.screen_dir(root, manifest_path)
        cutoff = datetime.combine(args.since or date.min, datetime.min.time(), tzinfo=timezone.utc)
        upper = datetime.combine(args.until + timedelta(days=1), datetime.min.time(), tzinfo=timezone.utc)
        count, entries, withheld = collector.results(cutoff, upper, args.max_chars, manifest)
    except (OSError, ValueError, UnicodeError, RecursionError, sqlite3.Error):
        print("error: unable to extract logs safely", file=sys.stderr)
        return 1
    if args.format == "json":
        print(json.dumps({"since": args.since.isoformat() if args.since else None, "until": args.until.isoformat(),
                          "excluded_sessions": count, "entries": entries, "withheld": withheld}, ensure_ascii=False))
    else:
        for entry in entries:
            print(json.dumps({"kind": "entry", **entry}, ensure_ascii=False))
        for record in withheld:
            print(json.dumps({"kind": "withheld", **record}, ensure_ascii=False))


if __name__ == "__main__":
    sys.exit(main())
