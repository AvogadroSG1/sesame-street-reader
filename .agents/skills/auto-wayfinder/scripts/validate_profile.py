#!/usr/bin/env python3
"""Validate the OKF profile, its offline corpus, and optionally the Data agent."""

import argparse
from datetime import date
import json
import os
from pathlib import Path
import re
import sys

CATEGORIES = ("decision-heuristics", "architecture-and-systems", "workflow-and-verification")
DATE = re.compile(r"\d{4}-\d{2}-\d{2}")
WINDOW = re.compile(r"\d{4}-\d{2}-\d{2}\.\.\d{4}-\d{2}-\d{2}")
REQUIRED_SCHEMA_FIELDS = {
    "ChartingWorker": {
        "no_fog", "destination", "delivery_posture", "notes", "settled_decisions",
        "initial_tickets", "not_yet_specified", "out_of_scope", "glossary_delta",
        "data_rounds", "review_flags",
    },
    "Ticket<N>Worker": {
        "ticket_id", "ticket_type", "gist", "artifact_paths", "needs_manual_prereq",
        "manual_checklist", "is_ui_prototype", "new_tickets", "graduated_fog",
        "out_of_scope", "invalidated_tickets", "glossary_delta", "data_rounds",
        "review_flags",
    },
    "ToSpecWorker": {
        "spec_path", "test_seams", "glossary_terms_included", "data_rounds", "review_flags",
    },
    "ToTicketsWorker": {"epics", "tickets", "dependencies", "data_rounds", "review_flags"},
    "handoff-plan.json": {
        "effort", "primary_repo_root", "delivery_posture", "draft", "epics",
        "tickets", "dependencies", "review_flags",
    },
    "run-state.json": {
        "effort", "prompt", "flags", "status", "current_phase", "verified_phases",
        "completed_tickets", "degraded_tickets", "data_generation", "next_data_round_id",
        "committed_boundaries", "failed_phase", "failure_reason",
    },
}
LINK = re.compile(r"(?<!!)\[[^\]\n]*\]\(([^)\n]+)\)")
REFERENCE = re.compile(r"^[ \t]{0,3}\[([^\]\n]+)\]:[ \t]*(?:\r?\n[ \t]*)?(<[^>\r\n]*>|[^\s>]+)", re.MULTILINE)
RULES = (
    ("GitHub token", re.compile(r"(?<![A-Za-z0-9])(?:ghp_[A-Za-z0-9]{10,}|github_pat_[A-Za-z0-9_]{10,}|gho_[A-Za-z0-9]{10,})")),
    ("API key", re.compile(r"(?<![A-Za-z0-9])sk-[A-Za-z0-9_-]{10,}")),
    ("Bearer token", re.compile(r"\bbearer\s+[A-Za-z0-9._\-]{8,}", re.IGNORECASE)),
    ("private key", re.compile(r"-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----")),
)
RESTRICTED_PEOPLE = re.compile(r"03-People-Management", re.IGNORECASE)
CADDRESS = frozenset("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._%+-")
CDOMAIN = frozenset("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789.-")
EMAIL_DOMAIN = re.compile(r"\.[A-Za-z]{2,}")
PREFERENCES = re.compile(
    r"sesame-street-reader|StackEng|multi-Mac|lefthook|godog|pytest-bdd|observatory|\bforge\b|\bmise\b|\binstill\b",
    re.IGNORECASE,
)


class Validator:
    def __init__(self, root):
        self.root = root.absolute()
        self.profile = self.root / "profile"
        self.errors = []
        self.cache = {}

    def error(self, path, message):
        self.errors.append(f"{path}: {message}")

    def text(self, path):
        if path not in self.cache:
            try:
                self.cache[path] = path.read_text(encoding="utf-8")
            except (OSError, UnicodeError) as exc:
                self.error(path, f"cannot read file: {exc}")
                self.cache[path] = None
        return self.cache[path]

    @staticmethod
    def uncomment(line):
        quote = None
        escaped = False
        for index, char in enumerate(line):
            if escaped:
                escaped = False
            elif quote == '"' and char == "\\":
                escaped = True
            elif quote and char == quote:
                quote = None
            elif not quote and char in "\"'":
                quote = char
            elif not quote and char == "#" and (index == 0 or line[index - 1].isspace()):
                return line[:index].rstrip()
        return line.rstrip()

    @staticmethod
    def value(raw):
        raw = raw.strip()
        if not raw or raw.lower() in ("null", "~"):
            return None
        if raw.lower() in ("true", "false"):
            return raw.lower() == "true"
        if raw[0] in "\"'":
            pattern = r'"(?:[^"\\]|\\.)*"' if raw[0] == '"' else r"'(?:[^']|'')*'"
            if not re.fullmatch(pattern, raw):
                raise ValueError("malformed or unclosed quoted scalar")
        elif raw[0] in "[{":
            stack = []
            quote = None
            index = 0
            while index < len(raw):
                char = raw[index]
                if quote:
                    if quote == '"' and char == "\\":
                        index += 1
                    elif quote == "'" and char == "'" and index + 1 < len(raw) and raw[index + 1] == "'":
                        index += 1
                    elif char == quote:
                        quote = None
                elif char in "\"'":
                    quote = char
                elif char in "[{":
                    stack.append(char)
                elif char in "]}":
                    if not stack or stack.pop() != {"]": "[", "}": "{"}[char]:
                        raise ValueError("malformed flow collection")
                    if not stack and index != len(raw) - 1:
                        raise ValueError("trailing content after flow collection")
                index += 1
            if quote or stack:
                raise ValueError("unclosed quote or flow collection")
        if len(raw) >= 2 and raw[0] in "\"'" and raw[-1] == raw[0]:
            if raw[0] == "'":
                return raw[1:-1].replace("''", "'")
            escapes = {"n": "\n", "r": "\r", "t": "\t", '"': '"', "\\": "\\"}
            return re.sub(r'\\([nrt"\\])', lambda match: escapes[match.group(1)], raw[1:-1])
        if raw.startswith("[") and raw.endswith("]"):
            body = raw[1:-1]
            if not body.strip():
                return []
            parts = []
            start = 0
            quote = None
            escaped = False
            for index, char in enumerate(body):
                if escaped:
                    escaped = False
                elif quote == '"' and char == "\\":
                    escaped = True
                elif quote and char == quote:
                    quote = None
                elif not quote and char in "\"'":
                    quote = char
                elif not quote and char == ",":
                    parts.append(Validator.value(body[start:index]))
                    start = index + 1
            parts.append(Validator.value(body[start:]))
            return parts
        if raw.startswith("{") and raw.endswith("}"):
            return {"_raw_mapping": raw}
        if re.fullmatch(r"[+-]?\d+", raw):
            return int(raw)
        if re.fullmatch(r"[+-]?(?:\d+\.\d*|\.\d+)(?:[eE][+-]?\d+)?", raw):
            return float(raw)
        return raw

    def frontmatter(self, path, text):
        match = re.match(r"\A---[ \t]*\r?\n(.*?)^---[ \t]*\r?$(?:\n|\Z)", text, re.MULTILINE | re.DOTALL)
        if not match:
            self.error(path, "missing or unterminated YAML frontmatter")
            return {}
        fields = {}
        list_key = None
        for raw_line in match.group(1).splitlines():
            line = self.uncomment(raw_line)
            if not line.strip():
                continue
            item = re.fullmatch(r"[ \t]*-\s+(.+?)\s*", line)
            if item and list_key is not None:
                if fields[list_key] is None:
                    fields[list_key] = []
                try:
                    fields[list_key].append(self.value(item.group(1)))
                except ValueError as exc:
                    self.error(path, f"invalid frontmatter: {exc}")
                continue
            field = re.fullmatch(r"([A-Za-z_][A-Za-z0-9_-]*):\s*(.*?)\s*", line)
            if not field:
                self.error(path, "invalid frontmatter field")
                continue
            key, value = field.groups()
            if key in fields:
                self.error(path, f"duplicate frontmatter key: {key}")
            try:
                fields[key] = self.value(value)
            except ValueError as exc:
                self.error(path, f"invalid frontmatter {key}: {exc}")
                fields[key] = None
            list_key = key if not value else None
        return fields


    def required(self, path, fields, keys):
        for key in keys:
            value = fields.get(key)
            if value is None or value == "" or value == []:
                self.error(path, f"missing or empty frontmatter key: {key}")
            if key in ("description", "title", "name", "model", "type") and not isinstance(value, str):
                self.error(path, f"frontmatter {key} must be a string")

    def exact(self, path, fields, key, expected):
        if not isinstance(fields.get(key), str) or fields[key] != expected:
            self.error(path, f"frontmatter {key} must be {expected}")

    def date(self, path, fields, key, pattern):
        value = fields.get(key)
        try:
            if not isinstance(value, str) or not pattern.fullmatch(value):
                raise ValueError("expected ISO date" if pattern is DATE else "expected ISO date window")
            dates = [date.fromisoformat(part) for part in value.split("..")]
            if len(dates) == 2 and dates[0] > dates[1]:
                raise ValueError("window start is after end")
        except ValueError as exc:
            self.error(path, f"invalid frontmatter {key}: {exc}")

    def lint(self, path, text, agent=False):
        for name, pattern in RULES:
            for match in pattern.finditer(text):
                number = text.count("\n", 0, match.start()) + 1
                self.error(path, f"line {number}: {name}")
        is_refresh = (not agent) and path.resolve() == (self.root / "references" / "profile-refresh.md").resolve()
        for match in RESTRICTED_PEOPLE.finditer(text):
            line_start = text.rfind("\n", 0, match.start()) + 1
            line_end = text.find("\n", match.end())
            line_text = text[line_start:len(text) if line_end == -1 else line_end]
            if is_refresh and "Strictly exclude `03-People-Management`" in line_text:
                continue
            number = text.count("\n", 0, match.start()) + 1
            self.error(path, f"line {number}: restricted people-management reference")
        for number, line in enumerate(text.splitlines(), 1):
            if "@" not in line:
                continue
            parts = line.split("@")
            for left, right in zip(parts, parts[1:]):
                if not left or left[-1] not in CADDRESS:
                    continue
                end = 0
                while end < len(right) and right[end] in CDOMAIN:
                    end += 1
                if end > 1 and EMAIL_DOMAIN.search(right[1:end]):
                    self.error(path, f"line {number}: email address")
                    break

    @staticmethod
    def inside(path, directory):
        try:
            path.relative_to(directory.resolve())
            return True
        except ValueError:
            return False

    @staticmethod
    def without_code(text):
        lines = []
        fence = None
        for line in text.splitlines(keepends=True):
            content = line.rstrip("\r\n")
            if fence:
                if re.fullmatch(r"[ \t]{0,3}" + re.escape(fence[0]) + r"{" + str(len(fence)) + r",}[ \t]*", content):
                    fence = None
                lines.append("\n")
                continue
            opening = re.match(r"^[ \t]{0,3}(`{3,}|~{3,})", content)
            if opening:
                fence = opening.group(1)
                lines.append("\n")
            else:
                lines.append(line)
        return re.sub(r"(?<!`)(`+)(?!`)(?s:.*?)(?<!`)\1(?!`)", "", "".join(lines))

    def schema_structure(self, path, root):
        definitions = root.get("definitions", {})
        valid = True
        def error(message):
            nonlocal valid
            self.error(path, f"invalid json schema: {message}")
            valid = False
        if not isinstance(definitions, dict):
            error("definitions must be an object")
            definitions = {}
        pending = [root]
        while pending:
            node = pending.pop()
            if "required" in node and (not isinstance(node["required"], list) or
                    any(not isinstance(item, str) or not item for item in node["required"])):
                error("required must be a list of non-empty strings")
            if "enum" in node and (not isinstance(node["enum"], list) or not node["enum"]):
                error("enum must be a non-empty list")
            for key in ("properties", "definitions"):
                if key in node:
                    value = node[key]
                    if not isinstance(value, dict) or any(not isinstance(child, dict) for child in value.values()):
                        error(f"{key} must be an object of schema objects")
                    else:
                        pending.extend(value.values())
            if "items" in node:
                if not isinstance(node["items"], dict):
                    error("items must be a schema object")
                else:
                    pending.append(node["items"])
            for key in ("anyOf", "oneOf", "allOf"):
                if key in node:
                    value = node[key]
                    if not isinstance(value, list) or any(not isinstance(child, dict) for child in value):
                        error(f"{key} must be a list of schema objects")
                    else:
                        pending.extend(value)
            if "additionalProperties" in node:
                value = node["additionalProperties"]
                if isinstance(value, dict):
                    pending.append(value)
                elif not isinstance(value, bool):
                    error("additionalProperties must be a boolean or schema object")
            ref = node.get("$ref")
            if isinstance(ref, str) and ref.startswith("#/definitions/"):
                name = ref[len("#/definitions/"):].split("/", 1)[0].replace("~1", "/").replace("~0", "~")
                if name not in definitions:
                    error(f"unknown definition reference: {ref}")
        return valid

    def links(self, path, text, boundary):
        targets = []
        if boundary == self.profile and re.search(r"eval/calibration|skill://auto-wayfinder/eval", text, re.IGNORECASE):
            self.error(path, "profile references eval/calibration")
        text = self.without_code(text)
        inline_entries = [(match.group(1), True) for match in LINK.finditer(text)]
        text_no_defs = REFERENCE.sub("", text)
        used_labels = {
            m.group(1).strip().lower()
            for m in re.finditer(r"\[([^\]\n]+)\](?:\[[^\]\n]*\]|\s*(?!\())", text_no_defs)
        }
        used_labels.update(
            m.group(1).strip().lower()
            for m in re.finditer(r"\]\[([^\]\n]+)\]", text_no_defs)
        )
        ref_entries = [
            (match.group(2), match.group(1).strip().lower() in used_labels)
            for match in REFERENCE.finditer(text)
        ]
        for raw_target, is_navigable in inline_entries + ref_entries:
            raw = raw_target.strip()
            # An angle-bracket destination may contain spaces before its closing bracket.
            if raw.startswith("<") and ">" in raw:
                target = raw[1:raw.index(">")]
            else:
                target = raw.split()[0] if raw else ""
            if not target or target.startswith("#") or re.match(r"^[A-Za-z][A-Za-z0-9+.-]*:", target) or target.startswith("//"):
                continue
            target = target.split("#", 1)[0].split("?", 1)[0]
            if not target:
                continue
            resolved = (path.parent / target).resolve()
            if not self.inside(resolved, boundary):
                self.error(path, f"link escapes {'profile' if boundary == self.profile else 'package'}: {target}")
                continue
            if boundary == self.profile and "eval" in Path(target).parts:
                self.error(path, f"link points to eval/calibration: {target}")
                continue
            if not resolved.is_file():
                self.error(path, f"broken or missing link: {target}")
            elif is_navigable:
                targets.append(resolved)
        return targets

    def validate(self):
        if self.root.is_symlink():
            self.error(self.root, "symlink is not allowed for the package root")
            return False
        if self.profile.is_symlink():
            self.error(self.profile, "symlink is not allowed inside the package")
            return False
        paths = []
        pending = [self.root]
        while pending:
            directory = pending.pop()
            try:
                children = list(directory.iterdir())
            except OSError as exc:
                self.error(directory, f"cannot list directory: {exc}")
                continue
            for path in children:
                paths.append(path)
                if path.is_symlink():
                    self.error(path, "symlink is not allowed inside the package")
                    return False
                if path.is_dir():
                    pending.append(path)
        self.validate_skill(paths)
        self.validate_schemas()
        self.validate_profile()
        self.validate_calibration()
        for path in (path for path in paths if path.suffix == ".md" and (path.is_file() or path.is_symlink())):
            text = self.text(path)
            if text is not None:
                self.lint(path, text)
        return True

    def validate_skill(self, paths):
        skill_files = [path for path in paths if path.name == "SKILL.md"]
        skill = self.root / "SKILL.md"
        if len(skill_files) > 1:
            self.error(self.root, "multiple SKILL.md files")
        for path in skill_files:
            if path != skill:
                self.error(path, "nested SKILL.md is not allowed")
        text = self.text(skill)
        if text is not None:
            fields = self.frontmatter(skill, text)
            self.required(skill, fields, ("name", "description", "disable-model-invocation"))
            self.exact(skill, fields, "name", "auto-wayfinder")
            if fields.get("disable-model-invocation") is not True:
                self.error(skill, "frontmatter disable-model-invocation must be the boolean true")
            description = fields.get("description")
            header = text.split("\n---", 1)[0]
            if re.search(r"^description:[ \t]*[>|][1-9+-]*[ \t]*(?:#.*)?$", header, re.MULTILINE):
                self.error(skill, "frontmatter description must not be a block scalar")
            if not isinstance(description, str) or not description.strip() or "\n" in description or "\r" in description:
                self.error(skill, "frontmatter description must be a non-empty single-line string")
            linked = self.links(skill, text, self.root)
            for name in ("profile-refresh.md", "worker-protocol.md", "schemas.md", "beads-handoff.md", "recovery-and-resumption.md"):
                reference = self.root / "references" / name
                if not reference.is_file():
                    self.error(reference, "required reference is missing")
                if reference.resolve() not in linked:
                    self.error(skill, f"missing Markdown link to references/{name}")

        for name in ("validate_profile.py", "extract_recent_logs.py", "run_prototype_sandbox.py", "prepare_scratch_run.py"):
            script = self.root / "scripts" / name
            if not script.is_file():
                self.error(script, "required script is missing")
            elif not os.access(script, os.X_OK):
                self.error(script, "required script is not executable")

        references = self.root / "references"
        for path in references.glob("*.md"):
            text = self.text(path)
            if text is not None:
                self.links(path, text, self.root)

    def validate_schemas(self):
        schemas = self.root / "references" / "schemas.md"
        text = self.text(schemas)
        if text is None:
            return
        valid_sections = set()
        section_counts = {}
        section = None
        fence = None
        json_block = False
        body = []
        block_count = 0
        for line in text.splitlines():
            if fence is not None:
                if re.fullmatch(r"[ \t]{0,3}" + re.escape(fence[0]) + r"{" + str(len(fence)) + r",}[ \t]*", line):
                    if json_block:
                        block_count += 1
                        try:
                            obj = json.loads("\n".join(body))
                        except (ValueError, TypeError) as exc:
                            self.error(schemas, f"invalid json block {block_count} in section {section}: {exc}")
                        else:
                            structural = isinstance(obj, dict) and self.schema_structure(schemas, obj)
                            if section in REQUIRED_SCHEMA_FIELDS:
                                schema = obj if isinstance(obj, dict) else {}
                                properties = schema.get("properties")
                                required = schema.get("required")
                                valid_shape = (
                                    "$ref" not in schema
                                    and schema.get("type") == "object"
                                    and isinstance(properties, dict)
                                    and isinstance(required, list)
                                    and schema.get("additionalProperties") is False
                                )
                                if not valid_shape:
                                    self.error(schemas, f"section {section} schema must be a non-$ref object with properties, required, and additionalProperties false")
                                missing = sorted(
                                    field for field in REQUIRED_SCHEMA_FIELDS[section]
                                    if not isinstance(properties, dict) or field not in properties
                                    or not isinstance(required, list) or field not in required
                                )
                                if missing:
                                    self.error(schemas, f"section {section} schema missing required field(s): {', '.join(missing)}")
                                nested_ok = True
                                if isinstance(properties, dict) and "data_rounds" in REQUIRED_SCHEMA_FIELDS[section]:
                                    dr_prop = properties.get("data_rounds")
                                    dr_item = dr_prop.get("items") if isinstance(dr_prop, dict) else None
                                    if isinstance(dr_item, dict) and isinstance(dr_item.get("$ref"), str) and dr_item["$ref"].startswith("#/definitions/"):
                                        defs = schema.get("definitions") if isinstance(schema.get("definitions"), dict) else {}
                                        dr_item = defs.get(dr_item["$ref"].split("/")[-1])
                                    dr_req = dr_item.get("required") if isinstance(dr_item, dict) else None
                                    dr_props = dr_item.get("properties") if isinstance(dr_item, dict) else None
                                    dr_missing = sorted(
                                        f for f in ("id", "worker", "round", "questions", "flags", "status", "delivery_posture")
                                        if not isinstance(dr_props, dict) or f not in dr_props
                                        or not isinstance(dr_req, list) or f not in dr_req
                                    )
                                    if dr_missing:
                                        nested_ok = False
                                        self.error(schemas, f"section {section} data_round schema missing required field(s): {', '.join(dr_missing)}")
                                if structural and valid_shape and not missing and nested_ok:
                                    valid_sections.add(section)
                            pending_values = [obj]
                            while pending_values:
                                value = pending_values.pop()
                                if isinstance(value, str):
                                    self.lint(schemas, value)
                                elif isinstance(value, dict):
                                    pending_values.extend(value.keys())
                                    pending_values.extend(value.values())
                                elif isinstance(value, list):
                                    pending_values.extend(value)
                    fence = None
                    json_block = False
                elif json_block:
                    body.append(line)
                continue
            heading = re.fullmatch(r"##[ \t]+(.+?)[ \t]*", line)
            if heading:
                section = heading.group(1)
            opening = re.fullmatch(r"[ \t]{0,3}(`{3,}|~{3,})[ \t]*([^ \t\r\n]*)[^\r\n]*", line)
            if opening:
                fence = opening.group(1)
                json_block = opening.group(2).lower() == "json"
                body = []
                if json_block and section in REQUIRED_SCHEMA_FIELDS:
                    section_counts[section] = section_counts.get(section, 0) + 1
                    if section_counts[section] == 2:
                        self.error(schemas, f"section {section} has duplicate json schema blocks")
        if fence is not None and json_block:
            self.error(schemas, "unterminated json fenced code block")
        if not block_count:
            self.error(schemas, "no json fenced code blocks")
        for section in sorted(REQUIRED_SCHEMA_FIELDS):
            if section not in valid_sections or section_counts.get(section) != 1:
                self.error(schemas, f"section {section} missing valid json schema object")

    def validate_profile(self):

        index = self.profile / "index.md"
        text = self.text(index)
        if text is not None:
            fields = self.frontmatter(index, text)
            self.required(index, fields, ("okf_version", "schema_version", "last_refreshed", "sources_window", "title", "description"))
            self.exact(index, fields, "okf_version", "0.3")
            self.exact(index, fields, "schema_version", "1.0.0")
            self.date(index, fields, "last_refreshed", DATE)
            self.date(index, fields, "sources_window", WINDOW)
            for heading in ("# Baseline", "# Categories"):
                if heading not in text.splitlines():
                    self.error(index, f"missing heading {heading}")
            for target in ("./baseline.md", *(f"./{cat}/index.md" for cat in CATEGORIES)):
                if not any(m.group(1).strip().split()[:1] == [target] for m in LINK.finditer(text)):
                    self.error(index, f"missing link {target}")

        baseline = self.profile / "baseline.md"
        text = self.text(baseline)
        if text is not None:
            fields = self.frontmatter(baseline, text)
            self.required(baseline, fields, ("type", "title", "description", "last_refreshed"))
            self.exact(baseline, fields, "type", "Baseline Guide")
            self.date(baseline, fields, "last_refreshed", DATE)
            for heading in ("## Manual Overrides", "## Workstation & Personal Context"):
                if heading not in text.splitlines():
                    self.error(baseline, f"missing heading {heading}")

        try:
            categories = {p.name for p in self.profile.iterdir() if p.is_dir()}
        except OSError as exc:
            self.error(self.profile, f"cannot list categories: {exc}")
            categories = set()
        if categories != set(CATEGORIES):
            self.error(self.profile, "category directories must be exactly: " + ", ".join(CATEGORIES))

        graph = {}
        for path in self.profile.rglob("*.md"):
            text = self.text(path)
            if text is not None:
                graph[path.resolve()] = self.links(path, text, self.profile)
        for category in CATEGORIES:
            directory = self.profile / category
            category_index = directory / "index.md"
            text = self.text(category_index)
            if text is not None and re.match(r"\A---(?:\s|$)", text):
                self.error(category_index, "category index must not have YAML frontmatter")
            reachable = set()
            pending = [category_index.resolve()]
            while pending:
                current = pending.pop()
                if current in reachable:
                    continue
                reachable.add(current)
                pending.extend(p for p in graph.get(current, ()) if self.inside(p, directory))
            guides = list(directory.rglob("guide.md"))
            if not guides:
                self.error(directory, "category must contain at least one guide.md")
            for guide in guides:
                text = self.text(guide)
                if text is None:
                    continue
                fields = self.frontmatter(guide, text)
                self.required(guide, fields, ("type", "title", "description", "tags", "last_refreshed"))
                self.exact(guide, fields, "type", "Topic Guide")
                self.date(guide, fields, "last_refreshed", DATE)
                if guide.resolve() not in reachable:
                    self.error(guide, "guide is not reachable from category index.md")

    def validate_calibration(self):
        for name in ("cases.md", "held-out.md"):
            path = self.root / "eval" / "calibration" / name
            text = self.text(path)
            if text is None:
                continue
            scenarios = re.split(r"^## [^\r\n]+[ \t]*\r?$", text, flags=re.MULTILINE)[1:]
            if not scenarios:
                self.error(path, "calibration corpus missing scenario headings")
            for number, scenario in enumerate(scenarios, 1):
                questions = re.search(r"^### Questions[ \t]*\r?$", scenario, re.MULTILINE)
                if not questions:
                    self.error(path, f"scenario {number} missing ### Questions")
                    continue
                section = scenario[questions.end():]
                next_sub = re.search(r"^### ", section, re.MULTILINE)
                if next_sub:
                    section = section[:next_sub.start()]
                for marker, label in ((r"Q\d+", "question"), (r"[A-Z]", "option")):
                    bullets = re.finditer(
                        rf"^[ \t]*-\s+\*\*{marker}\b[^\r\n]*?\*\*([^\r\n]*)$",
                        section, re.MULTILINE,
                    )
                    if not any(match.group(1).strip(" :\t\r") for match in bullets):
                        self.error(path, f"scenario {number} missing {label} bullet with text")


    def agent(self, path):
        text = self.text(path)
        if text is None:
            return
        fields = self.frontmatter(path, text)
        self.required(path, fields, ("name", "model", "tools", "structured", "description"))
        self.exact(path, fields, "name", "data")
        self.exact(path, fields, "model", "@plan")
        if fields.get("tools") != ["read", "grep", "glob", "write"]:
            self.error(path, "tools must be exactly [read, grep, glob, write]")
        if fields.get("structured") is not True:
            self.error(path, "structured must be boolean true")
        for marker in ("skill://auto-wayfinder/profile/index.md", "skill://auto-wayfinder/profile/baseline.md", "Data-Round-ID", "Delivery-Posture", "Status", "### Q"):
            if marker not in text:
                self.error(path, f"missing agent protocol marker: {marker}")
        if re.search(r"/(?:Users|home)/", text):
            self.error(path, "hardcoded user home path")
        if PREFERENCES.search(text):
            self.error(path, "protocol-only agent contains duplicated preference")
        self.lint(path, text, agent=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parent.parent, help="skill package root")
    parser.add_argument("--check-agent", nargs="?", const="", default=None, metavar="PATH", help="also validate Data agent")
    args = parser.parse_args()
    validator = Validator(args.root)
    safe_package = validator.validate()
    if args.check_agent is not None and safe_package:
        path = Path(args.check_agent) if args.check_agent else Path(__file__).resolve().parents[4] / "harness_configs/omp/agent/agents/data.md"
        validator.agent(path)
    if validator.errors:
        print("\n".join(validator.errors), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
