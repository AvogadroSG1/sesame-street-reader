#!/usr/bin/env python3
# /// script
# requires-python = ">=3.12"
# dependencies = [
#     "textstat==0.7.13",
#     "nltk==3.10.4",
#     "pyphen==0.18.1",
# ]
# ///
"""Regenerate internal/textstat/testdata/golden.json from the Python textstat reference.

Dev-only. Run from the repository root (the pinned dependencies above are resolved by uv):

    NLTK_DATA=<dir with corpora/cmudict> uv run scripts/golden.py

The script records the reference versions and the sha256 of the NLTK cmudict file it
used, so a stale golden file can be spotted in review. It reads each fixture as raw
UTF-8 (no newline translation) so the Go tests see the same bytes.
"""

import glob
import hashlib
import json
import os
import platform
from importlib.metadata import version

# pyright: reportMissingImports=false
# nltk and textstat are pinned in the PEP 723 header above and resolved by `uv run`;
# the language server's environment does not install them.
import nltk
from textstat import textstat

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TESTDATA = os.path.join(ROOT, "internal", "textstat", "testdata")
OUTPUT = os.path.join(TESTDATA, "golden.json")


def sha256_of(path):
    digest = hashlib.sha256()
    try:
        with open(path, "rb") as handle:
            for chunk in iter(lambda: handle.read(1 << 16), b""):
                digest.update(chunk)
    except OSError as err:
        raise SystemExit(f"cannot hash {path}: {err}") from err
    return digest.hexdigest()


def read_fixture(path):
    try:
        with open(path, encoding="utf-8", newline="") as handle:
            return handle.read()
    except (OSError, UnicodeDecodeError) as err:
        raise SystemExit(f"cannot read fixture {path}: {err}") from err


def metrics_for(text):
    textstat.set_lang("en_US")
    try:
        return _metrics(text)
    except (ValueError, ZeroDivisionError) as err:
        raise SystemExit(f"textstat failed: {err}") from err


def _metrics(text):
    return {
        "flesch_reading_ease": textstat.flesch_reading_ease(text),
        "flesch_kincaid_grade": textstat.flesch_kincaid_grade(text),
        "gunning_fog": textstat.gunning_fog(text),
        "smog_index": textstat.smog_index(text),
        "coleman_liau_index": textstat.coleman_liau_index(text),
        "automated_readability_index": textstat.automated_readability_index(text),
        "dale_chall_readability_score": textstat.dale_chall_readability_score(text),
        "spache_readability": textstat.spache_readability(text),
        "linsear_write_formula": textstat.linsear_write_formula(text),
        "text_standard_float": textstat.text_standard(text, float_output=True),
        "text_standard": textstat.text_standard(text),
        "difficult_words": textstat.difficult_words(text),
        "reading_time": textstat.reading_time(text),
        "syllable_count": textstat.syllable_count(text),
        "lexicon_count": textstat.lexicon_count(text),
        "sentence_count": textstat.sentence_count(text),
        "char_count": textstat.char_count(text),
        "letter_count": textstat.letter_count(text),
        "polysyllabcount": textstat.polysyllabcount(text),
        "monosyllabcount": textstat.monosyllabcount(text),
    }


def main():
    try:
        cmudict_path = nltk.data.find("corpora/cmudict/cmudict")
    except LookupError as err:
        raise SystemExit(
            "NLTK cmudict corpus missing; run `python -m nltk.downloader cmudict`"
        ) from err
    golden = {
        "generator": {
            "python": platform.python_version(),
            "textstat": version("textstat"),
            "nltk": version("nltk"),
            "pyphen": version("pyphen"),
            "cmudict_sha256": sha256_of(cmudict_path),
            "lang": "en_US",
        },
        "cases": {},
    }
    for path in sorted(glob.glob(os.path.join(TESTDATA, "*.txt"))):
        name = os.path.basename(path)
        golden["cases"][name] = metrics_for(read_fixture(path))

    try:
        with open(OUTPUT, "w", encoding="utf-8") as handle:
            json.dump(golden, handle, indent=2, ensure_ascii=False, sort_keys=True)
            handle.write("\n")
    except OSError as err:
        raise SystemExit(f"cannot write {OUTPUT}: {err}") from err
    print(f"wrote {OUTPUT} ({len(golden['cases'])} fixtures)")


if __name__ == "__main__":
    main()
