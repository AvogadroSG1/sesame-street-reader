#!/usr/bin/env python3
"""Validate OKF v0.3 conformance, link integrity, and router/index parity for python-skills."""

from __future__ import annotations

import os
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
EXPECTED_CATEGORIES = [
    "style-structure",
    "core-language",
    "testing-performance",
    "reliability-operations",
    "config-packaging",
]


def parse_frontmatter(path: Path) -> tuple[dict[str, str] | None, str]:
    text = path.read_text(encoding="utf-8")
    if not text.startswith("---\n"):
        return None, text
    end = text.find("\n---\n", 4)
    if end == -1:
        if text.endswith("\n---"):
            end = len(text) - 4
        else:
            raise ValueError(f"Unclosed YAML frontmatter in {path}")
    fm_block = text[4:end]
    body = text[end + 5 :]
    data: dict[str, str] = {}
    for line in fm_block.splitlines():
        if not line.strip() or line.strip().startswith("#"):
            continue
        if line.startswith(" ") or line.startswith("\t") or line.startswith("-"):
            continue
        if ":" not in line:
            raise ValueError(f"Malformed frontmatter line in {path}: {line!r}")
        k, v = line.split(":", 1)
        k = k.strip()
        if k in data:
            raise ValueError(f"Duplicate frontmatter key {k!r} in {path}")
        data[k] = v.strip().strip('"').strip("'")
    return data, body


def extract_markdown_links(text: str) -> list[str]:
    """Extract Markdown link targets, ignoring fenced code blocks and inline code."""
    links: list[str] = []
    in_fence = False
    fence_char = ""
    for line in text.splitlines():
        stripped = line.lstrip()
        if stripped.startswith("```") or stripped.startswith("~~~"):
            ch = stripped[:3]
            if not in_fence:
                in_fence = True
                fence_char = ch
            elif stripped.startswith(fence_char):
                in_fence = False
            continue
        if in_fence:
            continue
        # Remove inline code spans so code examples aren't treated as links
        cleaned = re.sub(r"`[^`]*`", "", line)
        for m in re.finditer(r"!?\[[^\]]*\]\(([^)\s]+)(?:\s+\"[^\"]*\")?\)", cleaned):
            links.append(m.group(1))
    return links


def extract_category_index_links(text: str) -> list[str]:
    return [t for t in extract_markdown_links(text) if re.match(r"^[a-z0-9-]+/index\.md$", t)]


def main() -> int:
    errors: list[str] = []

    # 1. Exactly one SKILL.md in non-hidden repo tree (excluding apm_modules/)
    skill_files = [
        p.relative_to(ROOT).as_posix()
        for p in ROOT.rglob("SKILL.md")
        if not any(part.startswith(".") or part == "apm_modules" for part in p.relative_to(ROOT).parts)
    ]
    if skill_files != ["SKILL.md"]:
        errors.append(f"Expected exactly ['SKILL.md'], found: {skill_files}")

    # 2. Root index.md OKF v0.3 frontmatter
    root_index = ROOT / "index.md"
    if not root_index.is_file():
        errors.append("Missing root index.md")
    else:
        try:
            fm, root_index_body = parse_frontmatter(root_index)
            if not fm:
                errors.append("Root index.md missing YAML frontmatter")
            else:
                if fm.get("okf_version") != "0.3":
                    errors.append(f"Root index.md okf_version must be '0.3', got {fm.get('okf_version')!r}")
                for req in ("title", "description"):
                    if not fm.get(req):
                        errors.append(f"Root index.md missing required key {req!r}")
        except ValueError as exc:
            errors.append(str(exc))
            root_index_body = ""

    # 3. SKILL.md frontmatter + SKILL.md <-> root index.md category link parity
    skill_path = ROOT / "SKILL.md"
    if skill_path.is_file():
        try:
            sfm, skill_body = parse_frontmatter(skill_path)
            if not sfm:
                errors.append("Root SKILL.md missing YAML frontmatter")
            else:
                if sfm.get("name") != "python-skills":
                    errors.append(f"Root SKILL.md name must be 'python-skills', got {sfm.get('name')!r}")
                if not sfm.get("description"):
                    errors.append("Root SKILL.md missing required key 'description'")
        except ValueError as exc:
            errors.append(str(exc))
            skill_body = ""
        if root_index.is_file():
            skill_cats = extract_category_index_links(skill_body)
            index_cats = extract_category_index_links(root_index_body)
            expected_cat_links = [f"{c}/index.md" for c in EXPECTED_CATEGORIES]
            if skill_cats != index_cats:
                errors.append(f"Category links drift between SKILL.md ({skill_cats}) and index.md ({index_cats})")
            if index_cats != expected_cat_links:
                errors.append(f"Root index.md category links ({index_cats}) != expected ({expected_cat_links})")

    # 4. Baseline Guide frontmatter
    baseline = ROOT / "python.md"
    try:
        bfm, _ = parse_frontmatter(baseline)
        if not bfm or bfm.get("type") != "Baseline Guide":
            errors.append("python.md must have frontmatter with type: Baseline Guide")
    except ValueError as exc:
        errors.append(str(exc))

    # 5. Category indexes (no frontmatter per OKF v0.3 §8) + Topic Guides (type: Topic Guide)
    guide_count = 0
    for cat in EXPECTED_CATEGORIES:
        cat_dir = ROOT / cat
        cat_index = cat_dir / "index.md"
        if not cat_index.is_file():
            errors.append(f"Missing Category Index: {cat}/index.md")
            continue
        fm, cat_body = parse_frontmatter(cat_index)
        if fm is not None:
            errors.append(f"Subdirectory {cat}/index.md MUST NOT have frontmatter (OKF v0.3 §8)")
        cat_links = set(extract_markdown_links(cat_body))

        topic_dirs = sorted(p for p in cat_dir.iterdir() if p.is_dir() and not p.name.startswith("."))
        for tdir in topic_dirs:
            guide = tdir / "guide.md"
            if not guide.is_file():
                errors.append(f"Missing Topic Guide: {guide.relative_to(ROOT)}")
                continue
            guide_count += 1
            rel_from_cat = f"{tdir.name}/guide.md"
            if rel_from_cat not in cat_links:
                errors.append(f"{cat}/index.md does not link to {rel_from_cat}")
            try:
                gfm, _ = parse_frontmatter(guide)
                if not gfm or gfm.get("type") != "Topic Guide":
                    errors.append(f"{guide.relative_to(ROOT)} missing 'type: Topic Guide'")
                else:
                    for req in ("title", "description", "tags", "status"):
                        if not gfm.get(req):
                            errors.append(f"{guide.relative_to(ROOT)} missing frontmatter key {req!r}")
            except ValueError as exc:
                errors.append(str(exc))

    if guide_count != 14:
        errors.append(f"Expected 14 Topic Guides, found {guide_count}")

    # 6. Check all internal Markdown links and zero leftover upstream references across ALL bundle text files
    md_files: list[Path] = [ROOT / "SKILL.md", ROOT / "index.md", ROOT / "python.md"]
    all_text_files: list[Path] = list(md_files)
    for cat in EXPECTED_CATEGORIES:
        for f in sorted((ROOT / cat).rglob("*")):
            if f.is_file() and not any(part.startswith(".") for part in f.relative_to(ROOT).parts):
                all_text_files.append(f)
                if f.suffix == ".md":
                    md_files.append(f)

    upstream_re = re.compile(r"(?:cc-skills|apm_modules)[^\s/]*")
    for tf in all_text_files:
        try:
            text = tf.read_text(encoding="utf-8")
        except UnicodeDecodeError:
            continue
        m = upstream_re.search(text)
        if m:
            errors.append(f"Leftover upstream reference ({m.group(0)!r}) in {tf.relative_to(ROOT)}")

    for md in md_files:
        text = md.read_text(encoding="utf-8")
        for target in extract_markdown_links(text):
            if target.startswith(("http://", "https://", "mailto:", "#")):
                continue
            clean_target = target.split("#", 1)[0]
            if not clean_target:
                continue
            resolved = (ROOT / clean_target.lstrip("/")) if clean_target.startswith("/") else (md.parent / clean_target)
            if not resolved.resolve().exists():
                errors.append(f"Broken link in {md.relative_to(ROOT)}: {target}")

    if errors:
        print(f"VALIDATION FAILED ({len(errors)} issue(s)):", file=sys.stderr)
        for e in errors:
            print(f"  - {e}", file=sys.stderr)
        return 1

    print(
        f"OKF v0.3 bundle validation PASSED: 1 Router Skill, 1 Root Index, "
        f"{len(EXPECTED_CATEGORIES)} Category Indexes, 1 Baseline Guide, "
        f"{guide_count} Topic Guides, {len(md_files)} Markdown files checked, "
        f"0 broken links, 0 upstream refs."
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
