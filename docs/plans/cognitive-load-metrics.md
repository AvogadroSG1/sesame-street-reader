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
| Max Sentence Length | Document | Word count, line, opening words; first wins a tie |
| Mean T-Unit Length | Document, Section | none |
| Clauses per T-Unit | Document, Section | T-unit with the most clauses, with location |
| Nominalization Density | Document, Prose Block of 20+ Words | not yet decided |
| Paragraph Length | Prose Block | longest block, with location |
| MTLD | Document and Section, each only at 100+ eligible Words | none |

The Sentence count is shown beside Mean Sentence Length, and the block count beside
Paragraph Length.

## Output

- Default table: Document values, one row per Section, and the worst block for the
  paragraph-scoped metrics.
- `--json`: every Section and every Prose Block.

## MTLD

- Algorithm: McCarthy & Jarvis (2010). Threshold 0.72, forward and backward passes
  averaged, partial factor of (1 - TTR) / (1 - 0.72) for the leftover segment.
- Two Words are the same type when their lowercased lemmas match, or when both are
  variants of one Canonical Preferred Term.
- Identifiers, Code Spans and numbers take no part. The 100-Word minimum counts only
  Words that take part.
- A Section under the minimum is reported as too short.

## Syntax metrics

- Mean T-Unit Length and Clauses per T-Unit come from a Python sidecar (spaCy dependency
  parse). Without it they are reported as unavailable, with the reason.

## Locked Vocabulary

- A Vocabulary Set is one file from one owner, with three lists: Immutable Terms,
  Canonical Preferred Terms and Identifiers.
- A user's sets (engineering, org) live in user config.
- A docs repo MAY carry its own sets. Each is marked `append` (default) or `override` in
  the file. `override` replaces only the user set of the same name.
- When loaded sets disagree, the run stops and names both files.
- The tool ships a starter engineering set, and a command writes engineering and org
  templates into user config without overwriting existing files.

## Build order

1. Mean Sentence Length
2. Max Sentence Length
3. Paragraph Length
4. MTLD
5. Nominalization Density
6. Mean T-Unit Length
7. Clauses per T-Unit

## Open

- Nominalization Density rules.
- Clause and T-unit rules for the sidecar, and the tolerance against L2SCA.
- Vocabulary Set file format and locations.
- Follow-up work: build the engineering Immutable Terms list; build the org list.
