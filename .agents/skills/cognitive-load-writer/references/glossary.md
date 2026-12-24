# Context

This glossary is the shared language for the repo.

## How To Use This File

- Add terms when the team settles on a meaning that code, tests, and docs should share.
- Prefer updating an existing term over inventing a near-duplicate.
- Link to ADRs when a term depends on a specific architectural decision.

## Terms

### Walking Skeleton

The smallest end-to-end slice that proves the project boots, its main workflow runs, and at least one real test passes.

### Simple Readability Metrics

The family of classic readability formulas (Flesch, Gunning Fog, SMOG, and the rest) whose values match the Python textstat library exactly.
_Avoid_: textstat metrics, readability formulas

### Cognitive Load Reading and Writing Metrics

The family of thirteen measures of how much a reader must hold in mind, all implemented in `cogload`:

- Mean Sentence Length
- Flesch-Kincaid Grade Level
- Max Sentence Length
- Mean T-Unit Length
- Clauses per T-Unit
- Nominalization Density
- Paragraph Length
- MTLD
- Requirement / Action Density per Sentence
- List-as-Prose / Enumeration Density
- Entity / Layer Churn
- Prose Comparison & Pseudo-Table Density
- Diagrammable Prose Density

These metrics use their own definitions of Sentence and Word, independent of the Simple Readability Metrics. As a result, `cogload`'s Flesch-Kincaid Grade Level measures Markdown Prose Blocks rather than matching `textstat` on raw text. Short form: Cognitive Load Metrics. See `docs/cognitive-load-metrics-reference.md` for each metric's factual definitions, formulas, directional mechanics, and inspection granularity.
_Avoid_: golden metrics, style metrics

### Sentence

In the Cognitive Load Reading and Writing Metrics, a run of prose ending in a period, exclamation mark, or question mark. A period inside an abbreviation, version string, decimal, or Identifier does not end a Sentence. A Sentence has no minimum length.

### Word

In the Cognitive Load Reading and Writing Metrics, one countable unit of prose. A hyphenated compound counts as one Word, and a number counts as one Word. A Code Span or Identifier also counts as one Word, whatever it contains. Spellings listed as variants of one Canonical Preferred Term count as the same single Word.
_Avoid_: token

### Code Span

Inline text marked as code, such as a backticked API path, schema field, or metric name.

### Prose Block

A paragraph or list item. Headings, fenced code blocks, tables, and front matter are not Prose Blocks and are not measured by the Cognitive Load Reading and Writing Metrics.

### Identifier

A name for a technical thing written outside a Code Span, such as a region (`us-east-1`), metric name, API path, or version string. It counts as one Word and is left out of Nominalization Density and MTLD.

### Canonical Preferred Term

The one spelling or name chosen to stand for a group of variants, such as "failover" for "fail over" and "fail-over".

### Vocabulary Set

One named collection of locked vocabulary from a single owner, such as engineering or one organization. Each set holds four lists—Immutable Terms, Canonical Preferred Terms, Identifiers, and Entities—plus an optional ignore list for suppressing false-positive Entity matches.

Vocabulary Sets load from three places:

- The starter set shipped with the tool
- The user's own configuration
- The docs repo being measured

_Avoid_: dictionary, lexicon, word list

### Immutable Term

A word or phrase whose exact meaning is fixed in engineering or in an organization. It must not be reworded and is not counted as a nominalization.
_Avoid_: protected term, locked term

### Document

The complete Markdown input measured by the Cognitive Load Reading and Writing Metrics, made up of one or more Sections.

### Section

The Prose Blocks directly under one heading, up to the next heading of any level. Prose before the first heading is an untitled Section, and a document with no headings is one Section. Sections do not nest, so every Sentence belongs to exactly one.

### Clause

A subject together with a tensed verb, or an imperative (a subjectless bare-verb root whose only auxiliary, if any, is "do"). Infinitive, participle, and gerund phrases are not Clauses. See `docs/adr/0001-python-sidecar-for-syntax-metrics.md`.

### T-Unit

One main Clause plus every Clause attached to or embedded in it. Parts of a Sentence joined by a conjunction or semicolon are separate T-Units only when each has its own subject and tensed verb. See `docs/adr/0001-python-sidecar-for-syntax-metrics.md`.

### Sidecar

The local Python process that parses Sentences for the syntax- and entity-based Cognitive Load Metrics over JSON lines. It runs as a shared daemon or as a private Sidecar:

- **Shared daemon.** On Unix, `cogload` and the MCP Server share one auto-managed per-user background daemon over a local `AF_UNIX` socket. It uses a 10-minute idle timeout and supports the `SESAME_SIDECAR_NO_DAEMON=1` opt-out.
- **Private Sidecar.** A direct stdio child that belongs to one process. The MCP Server keeps one private Sidecar for up to 10 idle minutes. Windows always uses it, with no background daemon. On Unix, it is the fallback when the daemon is off or unavailable.

The CLI stops its private Sidecar when the command ends. Windows commands start one each run.

When a required model is absent, the metrics that depend on it report as unavailable while the remaining metrics still run. See `docs/adr/0001-python-sidecar-for-syntax-metrics.md`, `docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`, `docs/adr/0003-sidecar-unix-socket-daemon.md`, `docs/adr/0006-self-provisioning-sidecar-and-homebrew-formula.md`, and `docs/adr/0007-local-mcp-server.md`.

### MCP Host

The application that connects to an MCP Server and controls which tools and skills the agent may use. Examples are Codex, Pi, Oh My Pi, and a host that opens an MCPB Bundle.

### MCP Server

The local process that serves the writing tools and bundled skills over stdio. It is the `sesame-street-reader mcp` command. The MCP Host starts it, and nothing else writes to its stdout. See `docs/adr/0007-local-mcp-server.md` and `docs/plans/mcp-server.md`.

### MCPB Bundle

A platform-specific Release Artifact that packages the MCP Server, its launch settings, and `uv`. It exists for macOS arm64 and Windows x64. Models stay outside it.

### Folder Grant

A launch-time permission that controls where the MCP Server may read or write:

- **Read-only.** Allows reads within one project subtree.
- **Writable.** Allows reads and writes within one project subtree. The most specific grant wins.
- **Writable anywhere.** `--writable-anywhere` or `SESAME_MCP_WRITABLE_ANYWHERE=true` allows reads and Project Config writes in any existing folder.

Tool arguments cannot widen a Folder Grant.

### Nominalization

A noun formed from a verb or adjective, such as "decision" from "decide". An Immutable Term is never counted as a Nominalization.

### Entity

A named actor, system, architectural layer, or platform referenced in prose (such as "Knowledge Layer", "Slack", or "Platform"). An Entity may be declared with aliases in a Vocabulary Set. Unlike a Canonical Preferred Term, an Entity may also appear as an Immutable Term or an Identifier.

### Action Unit

One distinct obligation or action predicate in a Sentence:

- An imperative
- A modal obligation
- An active finite or coordinated verb
- An action complement

A bare copular or existential description is not an Action Unit unless governed by an obligation modal or obligation predicate.

### Inline Enumeration

A coordination chain of three or more parallel items (nouns, phrases, or coordinated verbs or clauses) written inline within a single Sentence. Two-item pairings and Immutable Terms are not Inline Enumerations.

### Churn Transition

A change in primary Entity between two consecutive Entity-bearing Sentences within the same Prose Block. A Sentence with no Entities is skipped rather than breaking adjacency.

### Comparison Marker

A contrastive or comparative prose cue from the closed lexicon, such as "whereas", "while", "instead of", "rather than", "vs.", "compared to", or "on the other hand". Markers match longest-first as whole Words and exclude Code Spans, URLs, and Immutable Terms.

### Repeated Attribute Slot

A common noun lemma appearing in a slot-value shape:

- Immediately followed by `:`, `=`, a copula/assignment verb, a number, or a Spec Token
- Or as the key of an inline `key=value` token

To count, the lemma must repeat across two or more distinct Sentences in a paragraph Prose Block, or across two or more sibling list-item Prose Blocks in the same Markdown list. Immutable Terms, Identifiers, declared Entities, and generic meta-nouns are excluded.

### Spec Token

A structured technical specification token in prose:

- An inline Code Span
- A prose CLI flag (`--flag`)
- A `key=value` or colon-scoped permission/config token (`read:org`)
- A numeric limit, percentage, comparator threshold, or numeric-unit token (`200ms`, `99.9%`, `<= 50`)

Plain-prose Immutable Terms, Vocabulary Identifiers, bare prose numbers, and bare uppercase acronyms are excluded.

### Diagrammable Prose Density

A Cognitive Load Reading and Writing Metric that measures how densely a Prose Block (or sibling list items in the same Markdown list) packs non-linear, high-element-interactivity relational structures into linear prose. It tracks three axes: Control-Flow Branching & Loops, State Transitions, and Directed Entity Interactions.

The metric requires structural compounding rather than isolated cues. It stays disjoint from flat enumerations, stateless attribute/value comparisons, and bare entity listings.
_Avoid_: missing diagram score, visual score

### Reading Load Posture

The level of working-memory demand a reader wants from a Document right now (for example, scannable prose versus dense technical prose). The tool ships zero built-in Target Values and prescribes no single posture. Optional User Preferences and Project Config targets act as diagnostic guides that yield to any live posture request.
_Avoid_: difficulty level, reading level

### Audience Persona

The role and decision context of the reader a Document is written for (such as engineering implementer, executive/CPTO, product marketing, or support/operations). It governs what information is included, omitted, or reframed, independently of Reading Load Posture.
_Avoid_: target demographic, user type

### User Preferences

A user's personal configuration of Target Values for the Cognitive Load Reading and Writing Metrics, applied as the base layer before any Project Config overrides. See `docs/adr/0005-layered-toml-metric-preferences.md`.
_Avoid_: default targets, global profile

### Project Config

A folder-scoped configuration of Target Values for the Cognitive Load Reading and Writing Metrics. Ancestor folders cascade from outermost project directory down to the document's folder, overriding lower layers metric-by-metric. See `docs/adr/0005-layered-toml-metric-preferences.md`.
_Avoid_: repo preferences, folder profile

### Target Value

An optional numeric goal for one Cognitive Load Reading and Writing Metric (or composite sub-metric) set in User Preferences or Project Config. Target Values are purely diagnostic, with zero built-in defaults and no pass/fail exit gating. Each configured target reports a signed `Measured - Target` difference and its winning source. See `docs/adr/0005-layered-toml-metric-preferences.md`.
_Avoid_: threshold, limit, gate, rule, budget

### Calibration Session

A bounded, interactive onboarding or tuning flow that accepts either user-provided Documents or Curated Samples, previews proposed Target Values derived from the resulting Calibration Evidence, and offers an explicit save to User Preferences.

### Calibration Evidence

Available Cognitive Load Reading and Writing Metric measurements paired with a reader's stated fit for the current Reading Load Posture. Calibration Evidence informs proposed Target Values and is not persisted as universal quality bands.

### Curated Sample

A compact, bundled Markdown excerpt crafted to highlight specific Cognitive Load Reading and Writing Metric characteristics so a reader can calibrate Target Values without supplying their own Documents or relying on prescribed Target Values.

### Release Artifact

The prebuilt archive attached to a GitHub Release containing the compiled CLI binary and its required runtime companions (for example, `sesame-street-reader_windows_amd64.zip`). Distinct from companion release assets such as checksum files, build-provenance attestations, and an Install Script.
_Avoid_: release asset, installer zip, binary archive

### Install Script

A user-facing release-asset script that downloads, verifies, and installs the Release Artifact and provisions the Sidecar (such as `scripts/install.ps1` on Windows x64). Distinct from local source-checkout scripts such as `scripts/install.sh`.
_Avoid_: bootstrap script, setup script
