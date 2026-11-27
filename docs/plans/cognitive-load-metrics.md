# Cognitive Load Metrics: agreed definitions

Decisions settled so far for the Cognitive Load Reading and Writing Metrics. Terms in
capitals are defined in `CONTEXT.md`. The sidecar decision is in
`docs/adr/0001-python-sidecar-for-syntax-metrics.md`.

## Foundations

- The metrics live in their own package (`cogload`), separate from the Simple Readability
  Metrics, whose textstat parity MUST NOT change.
- Input is Markdown. Only Prose Blocks are measured.
- This version measures only. Target ranges, pass/fail and rewrite advice come later.
  Extremes are reported with their location.
- Link text counts as Words; the URL does not. A bare URL is one Identifier. Image alt
  text, footnote markers and emphasis markers count as nothing.
- The end of a Prose Block always ends a Sentence.
- Identifiers are detected by pattern (underscore, slash, internal dot, mixed letters and
  digits, hyphenated with a digit segment) and by Vocabulary Set.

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

- Default table: Document values, one row per Section, and the worst block for the
  paragraph-scoped metrics.
- `--json`: every Section and every Prose Block.

## Flesch-Kincaid Grade Level

- Formula: `0.39 * (Words / Sentences) + 11.8 * (Syllables / ProseWords) - 15.59`.
- Average sentence length (ASL) uses all Words in Prose Blocks; average syllables per
  word (ASW) uses only ordinary prose Words (`WordKindWord`), excluding Code Spans,
  Identifiers and numbers.
- Syllable counting reuses `internal/textstat/syllable` directly with no new embedded
  data or licences: fold diacritics (NFD decomposition stripping combining marks) and
  normalise curly apostrophes before whole-word CMUdict lookup; on a miss, dotted
  abbreviations tokenised as ordinary prose Words (such as `e.g.`, `i.e.`, `U.S.`,
  `a.m.`, `p.m.`) and all-uppercase ASCII initialisms (length >= 2, e.g. `API`, `HTTP`,
  `WWW`) are counted letter by letter (`w`/`W` = 3 syllables, every other ASCII letter =
  1); otherwise split on whitespace, ASCII hyphens and Unicode dashes (preserving
  apostrophes) and sum CMUdict, spelled-letter or Pyphen hyphenation syllables per part.
  Dotted tokens classified as Identifiers (such as `U.S.A.` or `e.g` without a trailing
  period) remain excluded from ASW. Before ASCII diacritic folding, NFC-checked accented
  homograph overrides (`résumé`/`résumés`, `exposé`/`exposés` -> 3 syllables) handle
  common English loanwords whose unaccented CMUdict entry has a different syllable count;
  other accented prose words fold to their ASCII CMUdict/Pyphen entry (fixing words like
  `naïve` and `café`). Every ordinary prose Word contributes at least 1 syllable.
- Unmeasurable when `Sentences == 0 || ProseWords == 0`: Go API `HasFleschKincaidGrade()`
  returns `false` (`FleschKincaidGrade()` returns `0`), tables render `n/a`, and `--json`
  omits `flesch_kincaid_grade`. Scores are unclamped and have no minimum word count.
- Table formatting normalises negative-zero output (such as `-0`, `-0.0`, `-0.00`) to
  zero (`0`, `0.0`, `0.00`), while `--json` preserves the signed float.
- Output: Document table places `Flesch-Kincaid Grade Level` immediately after
  `Mean Sentence Length` with `BASIS` formatted as
  `<N> words, <M> sentences; <S> syllables in <P> prose words`; Sections table places
  right-aligned `FK GRADE` immediately after `MEAN SENTENCE LENGTH`; `--json` exposes
  `flesch_kincaid_grade` (omitted when unmeasurable), `syllables` and `prose_words` on
  both `document` and every entry in `sections[]`.

## MTLD

- Algorithm: McCarthy & Jarvis (2010). Threshold 0.72, forward and backward passes
  averaged, partial factor of (1 - TTR) / (1 - 0.72) for the leftover segment.
- Two Words are the same type when their lowercased lemmas match, or when both are
  variants of one Canonical Preferred Term.
- Identifiers, Code Spans and numbers take no part. The 100-Word minimum counts only
  Words that take part.
- A Section under the minimum is reported as too short.

## Nominalization Density

- Computed in Go. A Word is a nominalization when all three hold: the part-of-speech
  tagger (prose) marks it a noun; it ends in -tion, -sion, -ment, -ance, -ence, -ity,
  -ism, -ness, -al or -ure, or the plural of one; and removing the suffix gives a known
  verb or adjective.
- An Immutable Term is never a nominalization but still counts in total Words. The
  report shows how many Words were exempted.
- Density = nominalizations / total Words x 100.
- A built-in list of common plain nouns that fit the pattern (such as `documentation`,
  `organization`, `security`, `environment`) never counts. The list was reviewed and
  accepted by the project owner on 2026-11-26.

## Syntax metrics

- Mean T-Unit Length and Clauses per T-Unit come from a Python sidecar (spaCy dependency
  parse, transformer model `en_core_web_trf` on CPU-only PyTorch). Without it they are reported as unavailable, with the reason.
- A clause is finite: a subject plus a tensed verb. Infinitive, participle and gerund
  phrases are not clauses.
- A Sentence splits into more than one T-Unit only where parts joined by and, but, or,
  so or a semicolon each have their own subject and tensed verb. "We tested the build
  and shipped it" is one T-Unit; "We tested the build, and the team shipped it" is two.
- A clause placed before the main clause with no conjunction or semicolon, such as
  quoted or reported speech ("It works," she said.), stays inside the same T-Unit.
- An imperative counts as one Clause and one T-Unit. A bare-verb root with no subject is
  an imperative when its only auxiliary is "do", so "Don't restart the service." and
  "Do not delete the logs." count; "To restart the service." does not.
- A Clause with no T-Unit head above it is not counted. A Sentence is a fragment only when
  none of its roots yields a T-Unit head.
- The densest T-Unit is reported on the line where that T-Unit starts, which can be later
  than the line where its Sentence starts.
- A verbless fragment, or a subordinate clause standing alone ("Because the disk was
  full."), is not a T-Unit and its Words are not counted. The report shows how many
  Sentences were left out.
- Code Spans and bare URLs are sent to the parser as the placeholder word CODE.
- The sidecar is found through `SESAME_SIDECAR_PYTHON`, which mise sets. Sentences are
  sent in batches of 500 to one process, started only when there is something to parse.
- Measured on 58 hand-checked engineering sentences before the last rule fixes: 50
  correct, 5 wrong by rule (4 since fixed), 3 wrong because the parser misread a word.
- Reference: L2SCA, compared on full-sentence samples of 300+ words with no fragments.
  Tolerance: each metric on each sample must be within 6% of the reference;
  `mise run compare:l2sca` fails when one is not.

## Locked Vocabulary

- A Vocabulary Set is one file from one owner, with three lists: Immutable Terms,
  Canonical Preferred Terms and Identifiers.
- Sets load in three layers, lowest first: the built-in starter `engineering` set shipped
  in the tool, a user's sets (engineering, org) in user config, and sets a docs repo MAY
  carry.
- A set in a higher layer with the same name as one below is marked `append` (default)
  or `override` in the file. `override` replaces every lower set of that name, the
  built-in one included; sets with other names are untouched.
- When loaded sets disagree, the run stops and names both files.
- Files are TOML, one per set: `sesame-street-reader/vocabulary/` in the user config
  directory, and `.sesame-street-reader/vocabulary/` at a docs repo root.
- Immutable Terms and Canonical Preferred Terms match whole words, ignoring case,
  including plurals, and may be multi-word. Identifiers match exactly, case included.
- `vocabulary init` writes engineering and org templates into user config without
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
- Verification uses `mise run ci` (format, lint, unit + BDD tests with coverage, and
  `govulncheck`), `mise run bdd` (`go test ./features/`), and `mise run test:sidecar`
  (pytest against `en_core_web_trf`). GitHub Actions CI runs `mise run setup` first so
  the sidecar contracts have the Python environment.
- `mise run setup` installs everything needed to run, including the
  transformer model; `mise run setup:l2sca` installs the comparison reference only:
  NeoSCA 0.0.55 (a fork of L2SCA) in `.tools/l2sca/.venv`, with the Stanford Parser and
  Tregex it runs on, installed from hash-pinned requirements and archives checked against
  pinned SHA-256 sums. It uses the Java on PATH, or installs Temurin 21 with mise when no
  Java is on PATH. `mise run compare:l2sca` runs the comparison on `testdata/l2sca/`; add
  `-- --write` to replace `docs/plans/l2sca-comparison.md` with the report.
