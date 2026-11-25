# Plan: Go CLI + TUI for textstat readability metrics (English)

## Context
Build a terminal-only Go tool (no GUI) in `sesame-street-reader` that computes the core English
readability metrics of Python [textstat](https://github.com/textstat/textstat) v0.7.x (MIT) and
**matches textstat's numbers exactly**. It needs no Python at runtime. It ships two surfaces:
1. a scriptable command: text table output by default, plus `--json` and `--metric` selection;
2. an interactive full-screen TUI (Bubble Tea) where pasted or typed text is re-scored live.

Repo today: a Cobra walking skeleton (`main.go`, `cmd/root.go` with `Use: "app"`, placeholder
`cmd/serve.go`/`cmd/config.go`, OTel bootstrap in `cmd/telemetry.go`). `cmd/telemetry_test.go`
(`TestServeCommandRecordsSpanThroughRootHooks`) and `cmd/root_test.go` reference `serve`/`config`.

## Decisions (from user)
- Interface: both a plain command and an interactive TUI.
- Language: English (`en_US`) only.
- Parity: exact match with Python textstat, enforced by golden tests.
- Metrics: the core set (below).
- Output: text table, `--json`, and `--metric a,b,c` selection.
- Remove the `serve`/`config` placeholders and rename the binary/root command from `app` to
  `sesame-street-reader` (the `go install` name). **The user has not confirmed this name yet.**

### Core metrics
`flesch_reading_ease`, `flesch_kincaid_grade`, `gunning_fog`, `smog_index`,
`coleman_liau_index`, `automated_readability_index`, `dale_chall_readability_score`,
`spache_readability`, `linsear_write_formula`, `text_standard` (float, plus the
"Nth and Mth grade" string), `difficult_words`, `reading_time`.
Counts: `syllable_count`, `lexicon_count`, `sentence_count`, `char_count`, `letter_count`,
`polysyllabcount`, `monosyllabcount`.

## textstat internals to port (from source at the reference commit)
- **list_words**: optional split hyphens → remove_punctuation → lower → split on whitespace.
- **remove_punctuation**: when rm_apostrophe is false, first delete `'(?![tsd]|ve|ll|re)`, then
  `[^\w\s']`; when it is true, delete `[^\w\s]`. Go RE2 has no lookahead, so this needs a small
  hand-written scanner.
- **count_sentences**: `\b[^.!?]+[.!?]*`, drop fragments with ≤2 words, result `max(1, n)`
  (0 for empty text).
- **count_syllables (en)**: per lowercase word, use the CMUdict first pronunciation and count
  phones ending in a digit; on a miss, use Pyphen `positions(word)+1` with the `hyph_en_US` dic.
- **difficult word**: not in `easy_words.txt` (2,940 words) and syllables ≥ threshold. Thresholds:
  Dale-Chall 0, Gunning Fog 3 (lang cfg), others 2.
- Formulas: `backend/metrics/_*.py`, including the special cases (Linsear strict_upper 100-word
  window, Dale-Chall +3.6365 when >5%, text_standard = mode of floor/ceil/round over 8 scores).

### Parity pitfalls (MUST handle)
- Python `re` `\w`, `\s` and `\b` are Unicode; Go `\w` and `\b` are ASCII. Use `\p{L}\p{N}_`
  classes, `unicode.IsSpace` and a custom word boundary.
- Python `round()` is banker's rounding, so use `math.RoundToEven`. This is only used in
  text_standard, as integer `round(x)`; textstat's default `round_points=None` means outputs
  are not rounded. `Counter.most_common` breaks ties by first-insertion order, so use an
  ordered slice, not map iteration.
- Floating point: mirror Python's operation order. "Exact" means |go − py| ≤ 1e-9 for floats
  and equality for counts.
- `str.split()` and `str.lower()` semantics: Unicode whitespace and Unicode lowercasing.
- Match the defaults of the public `textstat` module object (e.g. `__rm_apostrophe = True`,
  no rounding).
- CMUdict source must be NLTK's `cmudict` corpus (that is what textstat loads), not upstream
  GitHub cmudict.

## Approach
- `internal/textstat/`: a pure, deep module. Public API: `Analyze(text string) Report` plus
  per-metric funcs. Counts are computed once per text and shared by every metric.
- `internal/textstat/syllable/`:
  - CMUdict reduced to `word\tcount` lines, gzipped and embedded with `//go:embed`.
  - A small Liang-hyphenation implementation that reads the embedded Pyphen `hyph_en_US.dic`
    and reproduces `Pyphen.positions` (defaults left=2, right=2). Hand-port it rather than use
    a TeX-pattern library, so parity is exact.
- `internal/textstat/data/easy_words.txt`, embedded.
- `scripts/gen-syllable-data` (Go `go:generate` program): builds the compact CMUdict file from
  NLTK's `cmudict` file. Committed output; licenses noted in `internal/textstat/data/NOTICE`
  (CMUdict BSD-2, Pyphen dic license to verify, textstat MIT).
- `scripts/golden.py` (dev-only, run via `uvx --python 3.12 --with textstat==0.7.13 --with nltk==<pinned> --with pyphen==<pinned>`;
  the script records those versions and a sha256 of the cmudict file in golden.json): writes
  `internal/textstat/testdata/golden.json` from fixture texts in `testdata/*.txt`, covering
  normal prose, children's text, empty text, contractions, hyphens, Unicode punctuation and
  CMUdict misses.
- CLI (`cmd/analyze.go`): `sesame-street-reader analyze [file...]`, reading stdin when there is
  no file or the argument is `-`.
  - Flags: `--json`, `--metric/-m` (comma list, validated, with shell completion),
    `--precision` (table only, default 2).
  - Exit codes: 0 ok, 1 runtime/IO error, 2 usage error (unknown metric).
  - Runs inside a span from the shared tracer; a counter for analyzed texts comes from the shared
    meter.
- TUI (`cmd/tui.go` + `internal/tui/`): `sesame-street-reader tui [file]`. Bubble Tea with a
  `bubbles/textarea` input pane and a metrics table pane (lipgloss). It re-scores with a
  ~150 ms debounce, honors `--metric`, and uses `ctrl+o` to load a file and `q`/`ctrl+c` to quit.
  Rendering is text only.

## Files
- New: `internal/textstat/{tokenize,counts,metrics,report}.go` + `_test.go`,
  `internal/textstat/syllable/{cmudict,hyphen}.go` + tests, `internal/textstat/data/*`,
  `internal/textstat/testdata/*`, `scripts/golden.py`, `scripts/gen-syllable-data/main.go`,
  `cmd/analyze.go`, `cmd/analyze_test.go`, `cmd/tui.go`, `internal/tui/*.go` + tests.
- Modify: `cmd/root.go` (Use/Short), `cmd/root_test.go`, `cmd/telemetry_test.go` (switch the
  span test from `serve` to `analyze`; the telemetry test MUST remain), `go.mod`/`go.sum`
  (bubbletea, bubbles, lipgloss), `README.md`, `CONTEXT.md` (glossary: Difficult Word,
  Syllable Count, Text Standard).
- Delete: `cmd/serve.go`, `cmd/config.go`, plus the empty `configs/` entries if they are unused.
- Check for references to the old names: `rg -n 'serve|config|\bapp\b'` across `mise.toml`,
  `.config/mise`, `.github/workflows/ci.yml`, README and AGENTS.md; update any hits.
  `OTEL_SERVICE_NAME` already defaults to the repo slug, so it doesn't change.

## Steps (each ≈ one small PR, <300 lines excluding generated data; tracked as `bd` issues)
- [ ] 1. Data + golden harness: gen-syllable-data, embedded CMUdict/hyph/easy words with NOTICE,
      `scripts/golden.py`, fixtures and golden.json.
- [ ] 2. Tokenization + counts (TDD against golden counts): words, sentences, chars, letters,
      syllables (CMUdict + Liang fallback), poly/mono, difficult words.
- [ ] 3. Metrics + `Analyze` report, matching golden values to within 1e-9.
- [ ] 4. `analyze` command: table/JSON/`--metric`, stdin/files, telemetry span and counter;
      remove serve/config and rename the root; update the tests.
- [ ] 5. TUI command (Bubble Tea) with model tests (`Update` driven by key messages, no TTY).
- [ ] 6. Docs: README usage, CONTEXT glossary, ADR for "native port with golden parity".
- [ ] 7. Ship: committing and pushing directly to `main` is explicitly authorized by the user
      for this work only; it overrides AGENTS.md's conservative default for this task.
      - `mise run ci` MUST be green before **every** commit, not just the last one.
      - Commit each step on `main` with a Conventional Commit message and `Co-Authored-By`
        footers for Peter O'Connor and the agent, then `git push origin main`. No branches or
        PRs.
      - Force-push is never allowed. If the push is rejected, `git pull --rebase origin main`.
        If the rebase conflicts or the tests fail afterward, stop and report instead of
        resolving it on my own.
      - Close the `bd` issues, then `bd dolt push` to sync the issue data. Finish with
        `git status` and `git log origin/main -1` confirming the push landed.

## Verification
- `go test ./...`: golden parity tests (every fixture × every metric), unit tests for pitfalls,
  CLI tests through `RootCommand().SetArgs` capturing stdout, and the telemetry span test on
  `analyze`.
- `mise run ci` (fmt, golangci-lint, tests, govulncheck).
- Manual checks:
  - `echo "The cat sat on the mat." | go run . analyze`
  - `go run . analyze --json -m flesch_reading_ease,spache_readability README.md`
  - `go run . tui README.md`
- Cross-check against Python with
  `uvx --with textstat python -c 'import textstat; print(textstat.flesch_reading_ease(open("README.md").read()))'`.

## Risks
- Getting an exact Pyphen port right (dic parsing and the left/right min rules) is the main risk.
  The golden fixtures MUST include CMUdict-miss words.
- The licence of the hyphenation dictionary needs to be confirmed before it is embedded.
