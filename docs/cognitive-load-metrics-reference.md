# Cognitive Load Metrics: Reference

This reference defines the thirteen **Cognitive Load Reading and Writing Metrics** implemented by `sesame-street-reader cogload`. Each section covers why the metric matters, how it is computed, how edits move it higher or lower, its supporting tools, and its inspection granularity.

Terms in capitals are defined in [`CONTEXT.md`](../CONTEXT.md). Implementation details and edge-case rules live in:

- [`docs/plans/cognitive-load-metrics.md`](plans/cognitive-load-metrics.md)
- [`docs/plans/cognitive-load-new-metrics.md`](plans/cognitive-load-new-metrics.md)
- [`docs/plans/prose-comparison-density.md`](plans/prose-comparison-density.md)
- [`docs/plans/diagrammable-prose-density.md`](plans/diagrammable-prose-density.md)
- [`docs/adr/0001-python-sidecar-for-syntax-metrics.md`](adr/0001-python-sidecar-for-syntax-metrics.md)
- [`docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`](adr/0002-expand-sidecar-and-gliner-for-new-metrics.md)

This reference is factual and definitional. The tool ships zero built-in Target Values and zero pass/fail gates. See the [Command, Preferences & Vocabulary Reference](usage.md) for optional Target Values.

| **Metric** | **Use it to spot** |
| --- | --- |
| **Mean Sentence Length (MSL)** | Heavy average sentence pacing across a Document or Section. |
| **Flesch-Kincaid Grade Level** | Polysyllabic vocabulary or long Sentences that raise overall reading grade. |
| **Max Sentence Length** | A single runaway Sentence hidden inside a Document-wide average. |
| **Mean T-Unit Length (MLTU)** | Heavy grammatical weight packed inside one minimal complete thought. |
| **Clauses per T-Unit** | Dense Clause embedding or nested conditional logic. |
| **Nominalization Density** | Actions turned into abstract nouns that hide the actor. |
| **Paragraph Length** | Walls of text inside individual Prose Blocks. |
| **MTLD (Lexical Diversity)** | Repetitive phrasing, sudden vocabulary spikes, or synonym drift. |
| **Requirement / Action Density per Sentence** | Multiple obligations or invariants bundled into one Sentence. |
| **List-as-Prose / Enumeration Density** | Inline comma-separated lists of three or more items that hide structure. |
| **Entity / Layer Churn** | Rapid context switching across systems, actors, or layers in one Prose Block. |
| **Prose Comparison & Pseudo-Table Density** | Option trade-offs or repeated attribute specs better shown in a Markdown table. |
| **Diagrammable Prose Density** | Non-linear branching, state lifecycles, or multi-actor handoffs packed into linear prose. |

## Mean Sentence Length (MSL)

**Purpose:** Caps the number of Words held in working memory per Sentence before reaching a main point or constraint.

**Calculation and edge cases:**

- Formula: $\text{Total Words} \div \text{Total Sentences}$.
- Edge case: Reported as `0` when there are no Sentences.

**Editing levers:**

- **Move higher:** Combine short independent Clauses using coordinating conjunctions (_and, but, so_), or attach qualifying conditions into a single Sentence.
- **Move lower:** Split long Sentences at conjunctions or period boundaries into standalone Sentences. Trim filler phrases and redundant modifiers.

**Definitions, tools, and availability:**

- **Definitions:** Sentence boundary rules handle periods in abbreviations (like `e.g.`, `v1.2`, or `p.m.`), decimals, and Identifiers. Prose Block boundaries always end a Sentence.
- **Tools:** Pure-Go Markdown Prose Block parser, Sentence splitter, and Word counter (`internal/cogload`), plus **Vocabulary Set** (`internal/vocabulary`) so Identifiers, Code Spans, and Canonical Preferred Term variants each count as one Word.

**Scope and inspection granularity:**

- **Primary calculation unit:** Per Document or Section ($\text{Total Words} \div \text{Total Sentences}$).
- **Recommended granularity:** Document and Section level, with Sentence count shown beside each.
- **Why this unit applies:** Averages Word count across all Sentences in the analyzed span to show overall sentence pacing.

## Flesch-Kincaid Grade Level

**Purpose:** Combines Sentence length and Word syllable complexity into a single US school-grade estimate of reading demand. It surfaces prose that is heavy in polysyllabic vocabulary even when Sentences are short.

**Calculation and edge cases:**

- Formula: $0.39 \times (\text{Words} \div \text{Sentences}) + 11.8 \times (\text{Prose Syllables} \div \text{Prose Words}) - 15.59$.
- Average Sentence Length (ASL) uses all Words.
- Average Syllables per Word (ASW) uses only ordinary prose Words (excluding Code Spans, Identifiers, and numbers).
- The value is unclamped, with no minimum word count.
- When there are no Sentences or no prose Words, tables show `n/a` and `--json` omits `flesch_kincaid_grade`.
- Formatted negative-zero values (such as `-0.00`) normalize to zero in tables, while `--json` preserves the signed float.

**Editing levers:**

- **Move higher:** Combine short Sentences into longer ones and use longer, polysyllabic prose Words.
- **Move lower:** Shorten Sentences and replace polysyllabic prose Words with shorter, plainer equivalents.

**Definitions, tools, and availability:**

- **Syllable rules for ordinary prose Words:** Fold diacritics (NFD decomposition stripping combining marks) and normalize curly apostrophes before whole-word CMUdict lookup. On a miss, dotted abbreviations tokenized as ordinary prose Words (such as `e.g.`, `i.e.`, `U.S.`, `a.m.`, `p.m.`) and all-uppercase ASCII initialisms (`API`, `HTTP`, `WWW`) are counted letter by letter (`w`/`W` = 3 syllables, other ASCII letters = 1). Dotted tokens classified as Identifiers remain excluded from ASW. Otherwise, split on whitespace, ASCII hyphens, and Unicode dashes (preserving apostrophes) and apply the same CMUdict, spelled-letter, or Pyphen hyphenation lookup per part, with a minimum of 1 syllable per prose Word.
- **Difference from Simple Readability Metrics:** Unlike the raw-text `textstat` version, `cogload` measures Markdown **Prose Blocks** with `cogload` Sentence/Word rules and prose-only ASW rather than raw text.
- **Tools:** Pure-Go Markdown Prose Block parser, Sentence splitter, and Word counter (`internal/cogload`), **Vocabulary Set** (`internal/vocabulary`), and embedded CMUdict and Pyphen syllable counters (`internal/textstat/syllable`).

**Scope and inspection granularity:**

- **Primary calculation unit:** Per Document or Section (all Words per Sentence for ASL; prose Syllables per prose Word for ASW).
- **Recommended granularity:** Document and Section level. Document `BASIS` shows `<N> words, <M> sentences; <S> syllables in <P> prose words`.
- **Why this unit applies:** Combines Sentence pacing and lexical syllable weight across the analyzed span to compare reading grade across a Document and its Sections.

## Max Sentence Length

**Purpose:** Prevents single runaway Sentences from forcing re-reads and losing track of nested logic.

**Calculation and edge cases:**

- Formula: $\max(\text{Word count of each Sentence in Document})$.
- Tie-break: The first Sentence in document order wins a tie.

**Editing levers:**

- **Move higher:** Merge adjacent short Sentences or append a multi-item condition list onto a single Sentence.
- **Move lower:** Break the single longest Sentence into two or more Sentences, or move list items into structured bullet points.

**Definitions, tools, and availability:**

- **Definitions:** Exact definition of a Word—hyphenated compounds (like `rate-limiting`), numbers, Code Spans, Identifiers, and Canonical Preferred Term variants each count as one Word.
- **Tools:** Pure-Go Sentence splitter and per-Sentence Word counter (`internal/cogload`), plus **Vocabulary Set** and Code Span handling so inline code or Identifiers do not distort counts.

**Scope and inspection granularity:**

- **Primary calculation unit:** Per individual Sentence ($\max(\text{Words in Sentence}_i)$).
- **Recommended granularity:** Document level (the single longest Sentence across the Document, with Word count, start line, and opening Words).
- **Why this unit applies:** Finds the single longest Sentence so outliers do not hide inside a Document-wide average.

## Mean T-Unit Length (MLTU)

**Purpose:** Measures syntactic packaging across coordinated or subordinated Clauses. It shows how much grammatical weight sits inside one minimal complete thought.

**Calculation and edge cases:**

- Formula: $\text{Total Words in T-Units} \div \text{Total T-Units}$.
- A T-Unit is one main Clause plus any attached or embedded Clauses.
- Verbless fragments and standalone subordinate Clauses are excluded and counted separately.

**Editing levers:**

- **Move higher:** Add subordinate Clauses (_because, although, if, when_) or extend Clauses within the same T-Unit without splitting into new Sentences or coordinated main Clauses.
- **Move lower:** Convert subordinate Clauses into separate Sentences or coordinated independent Clauses (separate T-Units). Remove wordy prepositional chains.

**Definitions, tools, and availability:**

- **Definitions:** A **T-Unit** is one main Clause plus every Clause attached to or embedded in it; it splits only when parts joined by a conjunction or semicolon each have their own subject and tensed verb. A **Clause** is a finite subject + tensed verb, or an imperative.
- **Tools:** Python **Sidecar** (`internal/sidecar/tunits.py`, spaCy `en_core_web_trf` dependency parse), plus **Vocabulary Set** to preserve Immutable Terms during edits. Code Spans and bare URLs are sent as placeholder `CODE`. Reports `unavailable` with reason when absent.

**Scope and inspection granularity:**

- **Primary calculation unit:** Per T-Unit ($\text{Total Words} \div \text{Total T-Units}$ across the target span).
- **Recommended granularity:** Document and Section level, with T-Unit count and excluded fragment count at Document level.
- **Why this unit applies:** Measures average Word weight per minimal terminable unit (one independent Clause plus attached/embedded Clauses).

## Clauses per T-Unit

**Purpose:** Flags dense Clause embedding or nesting that increases parsing load and makes conditional logic harder to trace.

**Calculation and edge cases:**

- Formula: $\text{Total Clauses} \div \text{Total T-Units}$.
- Counts finite Clauses and imperatives only.
- Infinitive, participle, and gerund phrases are not Clauses. Fragments are excluded.

**Editing levers:**

- **Move higher:** Embed more finite Clauses (_relative Clauses, finite adverbial Clauses, complement Clauses_) inside existing T-Units.
- **Move lower:** Unpack nested or stacked finite Clauses into separate Sentences or sequential statements so each T-Unit carries fewer Clauses.

**Definitions, tools, and availability:**

- **Definitions:** Finite Clause (subject + tensed verb) and imperative rules, including subordinating/relative markers (_that, which, because, although, if_). Non-finite phrases are excluded.
- **Tools:** Python **Sidecar** (`internal/sidecar/tunits.py`, spaCy `en_core_web_trf` dependency parse; validated within 6% of L2SCA/NeoSCA), plus **Vocabulary Set** so Immutable Terms and Canonical Preferred Terms are not rephrased into awkward multi-clause workarounds.

**Scope and inspection granularity:**

- **Primary calculation unit:** Per T-Unit ($\text{Total Clauses} \div \text{Total T-Units}$ across the target span).
- **Recommended granularity:** Document and Section level, plus the single densest T-Unit (Document level only, with Clause count, start line, and opening Words).
- **Why this unit applies:** Tracks average Clause nesting per T-Unit, with the Document-level densest T-Unit catching heavily stacked Clauses.

## Nominalization Density

**Purpose:** High nominalization turns actions into abstract nouns and hides who or what performs the action, adding cognitive friction.

**Calculation and edge cases:**

- Formula: $(\text{Nominalizations} \div \text{Total Words}) \times 100$.
- Prose Blocks with fewer than 20 Words report `too_short`.

**Editing levers:**

- **Move higher:** Convert action verbs or adjectives into noun forms ending in _-tion, -sion, -ment, -ance, -ence, -ity, -ism, -ness, -al,_ or _-ure_ (for example, _decide_ $\rightarrow$ _decision_, _scale_ $\rightarrow$ _scalability_).
- **Move lower:** Replace Nominalizations with active verbs and explicit actors (for example, _make a decision_ $\rightarrow$ _decide_, _latency reduction_ $\rightarrow$ _reduce latency_).

**Definitions, tools, and availability:**

- **Definitions:** A **Nominalization** is a noun tagged by the POS tagger, ending in a listed suffix or its plural, whose stripped stem is a known verb or adjective. Common plain-noun exceptions and Immutable Terms are excluded.
- **Tools:** Pure-Go POS tagger (`prose`), embedded lemmatizer, and WordNet verb/adjective base lists (`internal/cogload`), plus **Immutable Terms** in the Vocabulary Set (fixed engineering/org terms that still count in total Words but are exempted from Nominalizations).

**Scope and inspection granularity:**

- **Primary calculation unit:** Per 100 Words of prose ($(\text{Nominalizations} \div \text{Total Words}) \times 100$).
- **Recommended granularity:** Document level (plus exempted count, top 5 lemmas, and densest eligible block) and Prose Block level ($\ge 20$ Words; shorter blocks report `too_short`; not reported per Section).
- **Why this unit applies:** Normalizes Nominalization counts by Word count so longer and shorter texts can be compared on equal footing while avoiding noisy rates on short blocks.

## Paragraph Length

**Purpose:** Keeps visual blocks scannable and separates distinct premises, risks, or decisions so the reader does not face a wall of text.

**Calculation and edge cases:**

- Formula: Word count per **Prose Block** (paragraphs and list items).
- Headings, fenced code blocks, tables, and front matter are excluded.
- Document summary reports block count, mean Words per block, and longest block (first wins a tie).

**Editing levers:**

- **Move higher:** Merge separate short paragraphs or list items into one continuous Prose Block without block breaks.
- **Move lower:** Insert blank lines or headings between distinct sub-points, or convert long Prose Blocks into concise paragraphs and bulleted lists.

**Definitions, tools, and availability:**

- **Definitions:** **Prose Block** boundary rules measure paragraphs and list items while excluding headings, fenced code blocks, tables, and front matter.
- **Tools:** Pure-Go Markdown AST block parser (Goldmark) and Word counter (`internal/cogload`).

**Scope and inspection granularity:**

- **Primary calculation unit:** Per Prose Block ($\text{Words in Prose Block}_j$).
- **Recommended granularity:** Prose Block level (every paragraph and list item in `--json`), plus Document summary (block count, mean Words/block, and longest block with start line and opening Words; not reported per Section).
- **Why this unit applies:** Measures each Prose Block independently to flag walls of text before they blend into a Document average.

## MTLD (Lexical Diversity)

**Purpose:** Prevents repetitive phrasing or sudden vocabulary spikes, while highlighting when synonym drift makes technical or organizational writing ambiguous.

**Calculation and edge cases:**

- Method (McCarthy & Jarvis, 2010): Run forward and backward passes computing Type-Token Ratio ($\text{Unique Types} \div \text{Eligible Words}$) until it drops below $0.72$.
- For the leftover segment, compute the partial factor $(1 - \text{TTR}) \div (1 - 0.72)$.
- Average both passes.
- Each Document or Section requires $\ge 100$ eligible Words (excluding Identifiers, Code Spans, and numbers). Shorter units report `too_short`, and all-unique runs report `undefined`.

**Editing levers:**

- **Move higher:** Introduce more distinct eligible Word lemmas across consecutive prose.
- **Move lower:** Reuse consistent **Canonical Preferred Terms** (repeating the exact term rather than cycling synonyms) and narrower repeating vocabulary.

**Definitions, tools, and availability:**

- **Definitions:** **Lemma** vs. **Type**—two Words are the same type when their lowercased lemmas match or when both are variants of one Canonical Preferred Term. Identifiers, Code Spans, and numbers are excluded. The TTR threshold is $0.72$.
- **Tools:** Pure-Go lemmatizer and MTLD calculator (`internal/cogload`), plus **Canonical Preferred Terms** in the Vocabulary Set (merging variants into one type).

**Scope and inspection granularity:**

- **Primary calculation unit:** Per continuous eligible Word sequence (mean segment length where TTR stays at or above $0.72$).
- **Recommended granularity:** Document and Section level (each requiring $\ge 100$ eligible Words).
- **Why this unit applies:** Requires a continuous run of eligible Words to measure lexical variety stability; short spans distort segment runs.

## Requirement / Action Density per Sentence

**Purpose:** A 15–25 Word Sentence can stay syntactically simple while packing 4–6 separate engineering obligations or invariants. This forces readers to unpack each action before evaluating design trade-offs.

**Calculation and edge cases:**

- Formula: $\text{Total Action Units} \div \text{Total Sentences}$ (reported as `0` when there are no Sentences).
- Each Sentence counts distinct imperatives, obligation modals and predicates, active finite/coordinated verbs, and action complements.
- Bare copular/existential descriptions are excluded unless obligated.

**Editing levers:**

- **Move higher:** Chain multiple obligations, error cases, and state updates into one compound Sentence with commas and conjunctions.
- **Move lower:** Split compound requirement Sentences into one requirement per Sentence or bulleted sub-items.

**Definitions, tools, and availability:**

- **Definitions:** An **Action Unit** is an imperative, obligation, active action predicate, or action complement. Immutable Terms are kept unsplit and do not add independent actions.
- **Tools:** `cogload` using the local `en_core_web_trf` Sidecar and the **Vocabulary Set**'s Immutable Terms.

**Scope and inspection granularity:**

- **Primary calculation unit:** Per Sentence (and per Prose Block for mean, maximum, and total Action Units).
- **Recommended granularity:** Sentence level and Prose Block level.
- **Why this unit applies:** Averages hide single "megablock" Sentences where several requirements are bundled together.

## List-as-Prose / Enumeration Density

**Purpose:** Multi-item enumerations written inline as prose (_"Track A, B, C, and D"_) hide structure and make items easy to skip during architectural review.

**Calculation and edge cases:**

- Formula: Percentage of prose Sentences containing one or more Inline Enumerations: $(\text{enumerated Sentences} \div \text{total Sentences}) \times 100$ (`0` when there are no Sentences).
- Also reports enumerated Sentence count, Inline Enumeration count, and the densest Sentence.

**Editing levers:**

- **Move higher:** Merge bulleted items or parallel conditions into comma-separated inline lists inside a Sentence.
- **Move lower:** Convert inline enumerations of 3 or more items into structured bullet points or sub-items.

**Definitions, tools, and availability:**

- **Definitions:** An **Inline enumeration** is a syntactic `conj` chain of three or more parallel nouns, phrases, adjectives, prepositional phrases, or Clauses. Two-item pairings, appositives, relative clauses, parentheticals, and dates do not count. Immutable Terms count as one item.
- **Tools:** The Python Sidecar uses the `en_core_web_trf` dependency parse to detect Inline Enumerations. `cogload` aggregates them across all Prose Blocks, including paragraphs and list items. The metric is unavailable when the Sidecar is unavailable.

**Scope and inspection granularity:**

- **Primary calculation unit:** Per Sentence (aggregated as percentage and counts per Section or Document).
- **Recommended granularity:** Sentence and Prose Block level.
- **Why this unit applies:** Each inline list is a localized scanning bottleneck that needs structural formatting at the point of occurrence.

## Entity / Layer Churn

**Purpose:** Switching across _Knowledge Layer_, _Trust Layer_, _Content Ingestion_, _ChatOps_, _Slack_, _Teams_, and _Platform_ within one Prose Block forces constant context re-indexing.

**Calculation and edge cases:**

- Per Prose Block, count unique named Entities and changes in Primary Entity between adjacent Entity-bearing Sentences.
- Per Section and Document, report mean and maximum distinct Entities per block, total Transitions, and the mean Transition Rate over blocks with at least two Entity-bearing Sentences.
- Blocks with fewer than two Entity-bearing Sentences report `too short` and do not enter the mean rate.

**Editing levers:**

- **Move higher:** Interleave multiple layers, systems, and legacy/target platforms within the same Prose Block.
- **Move lower:** Group statements by owning layer or system first, then show cross-layer interfaces/contracts explicitly.

**Definitions, tools, and availability:**

- **Definitions:** An **Entity** is a named actor, system, architectural layer, or platform. A **Churn Transition** is a change in Primary Entity between adjacent Entity-bearing Sentences, skipping Sentences without Entities. **Primary Entity** is the Entity overlapping the grammatical subject, or the first mentioned Entity when there is no subject match.
- **Tools:** Go merges Vocabulary Set `[entities]` and `entity_ignore` with offline-pinned GLiNER spans; Vocabulary matches take precedence. Entity / Layer Churn is available only when both spaCy and GLiNER are available.

**Scope and inspection granularity:**

- **Primary calculation unit:** Per Prose Block (and per Section and Document).
- **Recommended granularity:** Prose Block level.
- **Why this unit applies:** Paragraphs are the working-memory unit where entity switching creates jarring context jumps.

## Prose Comparison & Pseudo-Table Density

**Purpose:** Flags option trade-offs and multi-attribute specs written as running prose that would be faster to scan in a side-by-side Markdown table.

**Calculation and edge cases:**

- Per Prose Block, compute:
  $$\text{RawScore} = 1.5 \times \text{Comparison Markers} + 1.0 \times \text{Repeated Attribute Slots} + 0.5 \times \text{Spec Tokens}$$
- Multiply $\text{RawScore}$ by the Section table factor ($1.0$ when the Section has zero Markdown tables; $0.5$ when it has $\ge 1$ Markdown table) to obtain $\text{Score}$.
- Normalize to Density per 100 Words: $(\text{Score} \div \text{Words}) \times 100$ (`0` when `Words == 0`).
- Section and Document sum block scores and normalize over their own Words.
- Worst-offender Prose Block and Section are ranked by raw $\text{Score}$ (first wins a tie).

**Editing levers:**

- **Move higher:** Write multi-option comparisons, capability matrices, or repeated component specs as narrative Sentences or sibling bullets with _while/whereas/instead_ and repeated attribute-value pairs rather than Markdown tables.
- **Move lower:** Move side-by-side option comparisons, feature matrices, and recurring attribute specs into Markdown tables, leaving short prose only for framing.

**Definitions, tools, and availability:**

- **Comparison Marker:** Closed longest-match phrase lexicon. In pure Go, temporal _while_ may occasionally match.
- **Repeated Attribute Slot:** A common noun lemma in slot-value shape across $\ge 2$ Sentences in a paragraph or $\ge 2$ sibling list items, scored as $\text{occurrences} - 1$.
- **Spec Token:** Code Spans, CLI flags, `key=value` / `scope:action` tokens, percentages, comparator limits, and numeric+unit tokens. Excludes plain-prose Immutable Terms, Vocabulary Identifiers, bare numbers, and bare acronyms.
- **Tools:** Pure-Go goldmark GFM AST table detector, lexicon matcher, pure-Go POS tagger (`prose/v3`), lemmatizer (`internal/cogload`), and **Vocabulary Set**.

**Scope and inspection granularity:**

- **Primary calculation unit:** Per Prose Block, Section, or Document (Density per 100 Words alongside raw Score).
- **Recommended granularity:** Prose Block and Section level, especially table-free Sections with high raw Score.
- **Why this unit applies:** Side-by-side comparisons and attribute matrices span multiple Sentences or sibling list items inside a Prose Block or Section, so sentence-level averages miss the table opportunity.

## Diagrammable Prose Density

**Purpose:** High-element-interactivity non-linear relational structure (branching/loops, state lifecycles, multi-actor handoffs, directed topology) packed into linear prose forces readers to reconstruct a spatial mental model in working memory.

**Calculation and edge cases:**

Per Prose Block (and sibling `list_item` Prose Blocks in the same Markdown list when $\ge 2$ distinct list items contribute), sum three orthogonal axes:

- **Control-Flow Branching & Loops (`CF`):** disambiguated conditional `advcl` (`1.0`), nesting beyond 1 (`+1.0`), explicit fallback (`1.0`), retry/loop (`1.5`), and parallel fork/join (`1.5`).
- **State Transitions (`ST`):** non-numeric `from X to Y` (`1.5`), `to/into <STATE>` (`1.5`), EARS `while <state>` guard (`1.0`), state-anchored lifecycle predicate (`1.0`), and cyclic state-return bonus (`+1.0`).
- **Directed Entity Interactions (`EI`):** distinct directed entity edge (`1.5`), sentence-boundary `O->S` relay hop (`+1.5`), human-actor ↔ system turn alternation beyond first (`+1.0`), and topology fan-in/fan-out bonus (`+1.5` for $\ge 3$ entities across $\ge 2$ edges).

Then apply the gating, attenuation, and normalization rules:

- **Structural compounding gate:** Any single axis $\ge 2$ units, OR $\ge 2$ distinct axes each $\ge 1$ unit with total $\ge 3$ units; otherwise $\text{RawScore} = 0$.
- **Flat-Section diagram factor:** Multiply by $1.0$ when `Section.Diagrams == 0`, or $0.5$ when `Section.Diagrams >= 1`.
- **Density normalization:** $(\text{Score} \div \text{Words}) \times 100$ (`0` when `Words == 0`).
- **Aggregation and ranking:** Section and Document sum constituent block units/scores and normalize over their own Words. Worst-offender `densest_block` and `densest_section` rank by attenuated `Score` when `Score > 0` (first wins a tie; omitted when no block or section has `Score > 0`).
- **Availability:** Requires both `spacy` and `gliner` capabilities (reports `unavailable` with reason if either is absent).

**Editing levers:**

- **Move higher:** Describe multi-branch decision trees, retry loops, state lifecycles, or multi-actor handoff chains purely in running prose or sibling list items without a diagram in the Section.
- **Move lower:** Add a recognized diagram (such as a Mermaid fence, SVG, or non-badge image) to the same Section, which halves the Section's density when the measured prose is unchanged. Separately, simplify or remove dense branching, state-transition, or multi-actor prose (noting that removing prose also reduces the Word denominator).

**Definitions, tools, and availability:**

- **Definitions:** **Diagrammable Prose Density** tracks three orthogonal axes—Control-Flow Branching & Loops, State Transitions, and Directed Entity Interactions—subject to the structural compounding gate and flat-Section diagram attenuation factor. It is disjoint from flat enumerations, stateless attribute comparisons, and bare Entity listings.
- **Tools:** Pure-Go goldmark diagram detector (Mermaid, Graphviz, PlantUML, D2, SVG, and Markdown/HTML images), Python **Sidecar** (`en_core_web_trf` dependency parse + offline-pinned GLiNER), and **Vocabulary Set** Entities.

**Scope and inspection granularity:**

- **Primary calculation unit:** Per Prose Block, Section, or Document (Density per 100 Words alongside attenuated Score and per-axis unit counts).
- **Recommended granularity:** Prose Block and Section level, especially diagram-free Sections with high attenuated Score.
- **Why this unit applies:** Non-linear control flow, state lifecycles, and multi-actor handoffs compound across multiple Sentences or sibling list items within a Prose Block or Section, so sentence-level averages miss the diagram opportunity.
