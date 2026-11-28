# Cognitive Load Metrics: Prose Comparison & Pseudo-Table Density

Specification for the twelfth **Cognitive Load Reading and Writing Metric** in `sesame-street-reader cogload`: **Prose Comparison & Pseudo-Table Density**.

Canonical domain terms are defined in [`CONTEXT.md`](../../CONTEXT.md).

---

## Agreed Rules & Formula

The metric is strictly **local, offline, deterministic, pure-Go, and quantitative** (always available without the Python Sidecar, no pass/fail thresholds or exit codes).

### 1. Components

Each Prose Block measures three components:

1. **Comparison Markers** (weight `1.5`):
   - Case-insensitive whole-word/phrase matches from the closed lexicon, matched longest-first so multi-word markers count once:
     `on the other hand`, `in contrast to`, `as opposed to`, `instead of`, `rather than`, `compared to`, `compared with`, `in contrast`, `by contrast`, `whereas`, `while`, `instead`, `unlike`, `versus`, `vs.`, `vs`, `alternatively`, `conversely`.
   - Code Spans, URLs, Identifiers, and Immutable Terms are excluded.
   - *Known pure-Go limit*: temporal uses of `while` (e.g., *"while the server restarts"*) match as Comparison Markers because the metric does not run a dependency parser.

2. **Repeated Attribute Slots** (weight `1.0`):
   - A candidate noun is a common noun lemma (`NN` or `NNS` from the pure-Go `prose/v3` POS tagger, lemmatized; explicit `Label:` / `Label =` punctuation also accepts `NNP`/`NNPS` to cover sentence-initial slot labels like `Auth: OAuth` or `SLA: 99.9%`), excluding `Immutable Terms`, `Identifiers`, declared Vocabulary `Entities`, and ultra-generic meta-nouns (`thing`, `way`, `time`, `case`, `example`, `part`, `one`).
   - To avoid flagging ordinary single-topic prose repetition, a noun counts as an attribute slot only when it appears in a **slot-value shape**:
     - immediately followed by `:` or `=`, or
     - immediately followed (without clause-breaking punctuation) by a copula/assignment verb (`is`, `are`, `uses`, `requires`, `supports`), a number, or a Spec Token, or
     - as the key of an inline `key=value` token (e.g. `timeout=5s`).
   - **Repetition scope**:
     - Within a `paragraph` Prose Block: distinct Sentences containing the same slot lemma; contributes `occurrences - 1` when `occurrences >= 2`.
     - Across sibling `list_item` Prose Blocks in the same Markdown list: distinct sibling list items containing the same slot lemma; contributes `occurrences - 1` when `occurrences >= 2`, attributed to each repeating sibling item's first Prose Block so block totals sum cleanly to Section and Document totals.

3. **Spec Tokens** (weight `0.5`):
   - Matches any of four categories, excluding plain-prose `Immutable Terms` and Vocabulary `Identifiers`:
     1. Inline **Code Spans** (e.g. `` `401` ``, `` `--timeout` ``)
     2. Prose **CLI flags** (`--timeout`, `--dry-run`)
     3. Prose **`key=value`** or **colon-scoped permission/config tokens** (`max_retries=3`, `read:org`)
     4. Prose **numeric limits, percentages, thresholds, or numeric+unit tokens** (`99.9%`, `<= 50`, `<200`, `200ms`, `10MB`, `3x`)
   - Bare prose numbers (e.g. `2 options`) and bare `ALL_CAPS` acronyms (e.g. `HTTP`, `SLA`) are excluded.

### 2. Table-Presence Attenuation & Scoring

- **Markdown table detection**: `goldmark`'s GFM AST (`*extast.Table`) counts Markdown tables per **Section** (`section.Tables`) and across the Document (`document.Tables`).
- **Table factor**:
  - `1.0` when the Section contains **0** Markdown tables.
  - `0.5` when the Section contains **$\ge 1$** Markdown table.
- **Per Prose Block**:
  - `RawScore = 1.5 * comparison_markers + 1.0 * repeated_attribute_slots + 0.5 * spec_tokens`
  - `Score = RawScore * section_table_factor`
  - `Value (Density) = (Score / Words) * 100` (`0` when `Words == 0`)
- **Per Section & Document**:
  - Sum `ComparisonMarkers`, `RepeatedAttributeSlots`, `SpecTokens`, `RawScore`, and `Score` across constituent Prose Blocks.
  - `Value (Density) = (Score / Words) * 100` (`0` when `Words == 0`).
  - Document also tracks `TableFreeSections` (prose-bearing Sections with 0 tables) and identifies `DensestBlock` and `DensestSection` ranked by **raw `Score`** (first wins a tie; `nil`/omitted when no block or section has `Score > 0`).
