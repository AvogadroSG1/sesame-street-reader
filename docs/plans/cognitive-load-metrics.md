# Cognitive Load Metrics: agreed definitions

Decisions settled so far for the Cognitive Load Reading and Writing Metrics. Terms in
capitals are defined in `CONTEXT.md`. The sidecar decision is in
`docs/adr/0001-python-sidecar-for-syntax-metrics.md`.

## Foundations

- The metrics live in their own package (`cogload`), separate from the Simple Readability
  Metrics. Textstat parity for the Simple Readability Metrics MUST NOT change.
- Input is Markdown. Only Prose Blocks are measured.
- This version measures only; target ranges, pass/fail checks, and rewrite advice come
  later. Extremes are reported with their location.
- Link text counts as Words, while the link URL does not. A bare URL counts as one
  Identifier.
- Excluded Markdown syntax counts as nothing:
  - Image alt text.
  - Footnote markers.
  - Emphasis markers.
- The end of a Prose Block always ends a Sentence.
- Identifiers are detected by Vocabulary Set or by five token patterns:
  - Underscore.
  - Slash.
  - Internal dot.
  - Mixed letters and digits.
  - Hyphenated token with a digit segment.

## Scope of each metric

| Metric | Reported for | Extreme reported |
|---|---|---|
| Mean Sentence Length | Document, Section | none |
| Flesch-Kincaid Grade Level | Document, Section | none |
| Max Sentence Length | Document | Word count, line, opening words; first wins a tie |
| Mean T-Unit Length | Document, Section | none |
| Clauses per T-Unit | Document, Section | T-Unit with the most clauses, with location |
| Nominalization Density | Document, Prose Block of 20+ Words | densest block with line and its nominalizations; most frequent nominalizations in the Document |
| Paragraph Length | Prose Block | longest block, with location |
| MTLD | Document and Section, each only at 100+ eligible Words | none |

The Sentence count is shown beside Mean Sentence Length, and the block count beside
Paragraph Length.

## Output

- Default table: prints Document values, one row per Section, and the worst block for
  paragraph-scoped metrics.
- `--json`: outputs every Section and every Prose Block.

## Flesch-Kincaid Grade Level

Formula: `0.39 * (Words / Sentences) + 11.8 * (Syllables / ProseWords) - 15.59`.

- Average sentence length (ASL) uses all Words in Prose Blocks.
- Average syllables per word (ASW) uses only ordinary prose Words (`WordKindWord`). Code
  Spans, Identifiers, and numbers are excluded from ASW.
- Scores are unclamped and have no minimum word count.
- The metric is unmeasurable when `Sentences == 0 || ProseWords == 0`.

**Syllable counting** reuses `internal/textstat/syllable` directly with no new embedded
data or licences. Each ordinary prose Word is counted in this order:

1. Check NFC accented homograph overrides before ASCII diacritic folding (`résumé`,
   `résumés`, `exposé`, and `exposés` -> 3 syllables). This handles common English
   loanwords whose unaccented CMUdict entry has a different syllable count.
2. Fold diacritics (NFD decomposition stripping combining marks) and normalise curly
   apostrophes. Other accented prose words (such as `naïve` and `café`) fold to their
   ASCII CMUdict/Pyphen entry.
3. Look up the whole word in CMUdict.
4. On a miss, count letter by letter for two ordinary-prose forms: dotted abbreviations
   tokenised as ordinary prose Words (`e.g.`, `i.e.`, `U.S.`, `a.m.`, `p.m.`) and
   all-uppercase ASCII initialisms of length >= 2 (such as `API`, `HTTP`, `WWW`). In
   letter-by-letter counting, `w`/`W` = 3 syllables and every other ASCII letter = 1.
   Dotted tokens classified as Identifiers (such as `U.S.A.` or `e.g` without a trailing
   period) remain excluded from ASW.
5. Otherwise, split on whitespace, ASCII hyphens, and Unicode dashes while preserving
   apostrophes. Sum the CMUdict, spelled-letter, or Pyphen hyphenation syllables per part.
6. Apply a floor of at least 1 syllable per ordinary prose Word.

**Output formatting across surfaces:**

| Surface | Placement & fields | Unmeasurable behavior | Negative-zero handling |
|---|---|---|---|
| Go API | `HasFleschKincaidGrade()` and `FleschKincaidGrade()` | Returns `false` and `0` | Raw float value |
| Document table | Immediately after `Mean Sentence Length`; `BASIS` is `<N> words, <M> sentences; <S> syllables in <P> prose words` | Renders `n/a` | Normalises `-0`, `-0.0`, `-0.00` to `0`, `0.0`, `0.00` |
| Sections table | Right-aligned `FK GRADE` immediately after `MEAN SENTENCE LENGTH` | Renders `n/a` | Normalises `-0`, `-0.0`, `-0.00` to `0`, `0.0`, `0.00` |
| `--json` | `flesch_kincaid_grade`, `syllables`, and `prose_words` on `document` and every entry in `sections[]` | Omits `flesch_kincaid_grade` | Preserves signed float |

## MTLD

- Algorithm: McCarthy & Jarvis (2010). Forward and backward passes use threshold `0.72`
  and are averaged.
- Any leftover segment adds a partial factor of `(1 - TTR) / (1 - 0.72)`.
- Two Words count as the same type when their lowercased lemmas match, or when both are
  variants of one Canonical Preferred Term.
- Identifiers, Code Spans, and numbers take no part. The 100-Word minimum counts only
  Words that take part.
- A Section under the 100-Word minimum is reported as too short.

## Nominalization Density

- Computed in Go.
- A Word is a nominalization only when all three conditions hold:
  - The part-of-speech tagger (`prose`) marks it as a noun.
  - It ends in `-tion`, `-sion`, `-ment`, `-ance`, `-ence`, `-ity`, `-ism`, `-ness`,
    `-al`, or `-ure`, or the plural of one.
  - Removing the suffix gives a known verb or adjective.
- An Immutable Term is never a nominalization, but it still counts in total Words. The
  report shows how many Words were exempted.
- Formula: `Density = nominalizations / total Words x 100`.
- A built-in list of common plain nouns that fit the pattern (such as `documentation`,
  `organization`, `security`, `environment`) never counts. The project owner reviewed and
  accepted this list on 2026-11-26.

## Syntax metrics

- Mean T-Unit Length and Clauses per T-Unit come from a Python sidecar running spaCy
  dependency parsing (`en_core_web_trf` on CPU-only PyTorch). Without the sidecar, they
  report as unavailable with the reason.
- A clause is finite: a subject plus a tensed verb. Infinitive, participle, and gerund
  phrases are not clauses.
- A Sentence splits into multiple T-Units only when parts joined by `and`, `but`, `or`,
  `so`, or a semicolon each have their own subject and tensed verb:
  - `"We tested the build and shipped it"` is one T-Unit.
  - `"We tested the build, and the team shipped it"` is two T-Units.
- A clause placed before the main clause with no conjunction or semicolon stays inside
  the same T-Unit. For example, quoted or reported speech (`"It works," she said.`) is
  one T-Unit.
- An imperative counts as one Clause and one T-Unit. A bare-verb root with no subject is
  an imperative when its only auxiliary is `"do"`:
  - `"Don't restart the service."` and `"Do not delete the logs."` count.
  - `"To restart the service."` does not count.
- A Clause with no T-Unit head above it is not counted. A Sentence is a fragment only
  when none of its roots yields a T-Unit head.
- The densest T-Unit is reported on the line where that T-Unit starts. That line can be
  later than the line where its Sentence starts.
- A verbless fragment, or a subordinate clause standing alone (`"Because the disk was
  full."`), is not a T-Unit and its Words are not counted. The report shows how many
  Sentences were left out.
- Code Spans and bare URLs are sent to the parser as the placeholder word `CODE`.
- The sidecar is found through `SESAME_SIDECAR_PYTHON`, which `mise` sets. Sentences are
  sent in batches of 500 to one process, started only when there is something to parse.
- Measured on 58 hand-checked engineering sentences before the last rule fixes: 50 were
  correct, 5 were wrong by rule (4 since fixed), and 3 were wrong because the parser
  misread a word.
- Reference: L2SCA, compared on full-sentence samples of 300+ words with no fragments.
  Each metric on each sample must be within 6% of the reference, and
  `mise run compare:l2sca` fails when any sample is not.

## Locked Vocabulary

- A Vocabulary Set is one TOML file from one owner. It holds three lists: Immutable
  Terms, Canonical Preferred Terms, and Identifiers.
- Sets load in three layers, lowest first:
  1. The built-in starter `engineering` set shipped in the tool.
  2. User sets (`engineering`, `org`) in `sesame-street-reader/vocabulary/` inside the
     user config directory.
  3. Repo sets that a docs repo MAY carry in `.sesame-street-reader/vocabulary/` at the
     docs repo root.
- A higher-layer set with the same name as a lower set is marked `append` (default) or
  `override`. `override` replaces every lower set of that name, including the built-in
  set. Sets with other names are untouched.
- When loaded sets disagree, the run stops and names both files.
- Immutable Terms and Canonical Preferred Terms match whole words, ignore case, include
  plurals, and may be multi-word. Identifiers match exactly, including case.
- `vocabulary init` writes `engineering` and `org` templates into user config without
  overwriting existing files. `vocabulary list` shows the sets that would load.

## Build order

1. Mean Sentence Length
2. Max Sentence Length
3. Paragraph Length
4. MTLD
5. Nominalization Density
6. Mean T-Unit Length
7. Clauses per T-Unit

## Status

All thirteen pieces are built and their twelve acceptance contracts pass.

## Open

- Follow-up work: expand the built-in engineering Immutable Terms list; build the org list.

## How the work is run

- Command: `sesame-street-reader cogload <file>`, separate from `analyze`.
- Each piece of work has a bead (exported in `docs/plans/cognitive-load-beads.jsonl`,
  importable into any beads database) and a Gherkin contract in `features/`, run by
  godog against the built command (`go test ./features/`).
- GitHub Actions CI runs `mise run setup` first so the sidecar contracts have the Python
  environment.

| Command | Purpose | Details / prerequisites |
|---|---|---|
| `mise run setup` | Install local runtime dependencies | Installs everything needed to run, including the transformer model. |
| `mise run ci` | Run full verification | Runs format, lint, unit + BDD tests with coverage, and `govulncheck`. |
| `mise run bdd` | Run acceptance contracts | Runs `go test ./features/`. |
| `mise run test:sidecar` | Test the Python sidecar | Runs pytest against `en_core_web_trf`. |
| `mise run setup:l2sca` | Install the L2SCA comparison reference only | Installs NeoSCA 0.0.55 (a fork of L2SCA) in `.tools/l2sca/.venv` with Stanford Parser and Tregex from hash-pinned requirements and SHA-256-verified archives. Uses Java on `PATH`, or installs Temurin 21 via `mise` if absent. |
| `mise run compare:l2sca` | Compare syntax metrics against L2SCA | Runs on `testdata/l2sca/`. Add `-- --write` to replace `docs/plans/l2sca-comparison.md` with the report. |
