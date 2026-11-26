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

The family of classic readability formulas (Flesch, Gunning Fog, SMOG and the rest) whose values match the Python textstat library exactly.
_Avoid_: textstat metrics, readability formulas

### Cognitive Load Reading and Writing Metrics

The family of seven measures of how much a reader must hold in mind: Mean Sentence Length, Max Sentence Length, Mean T-Unit Length, Clauses per T-Unit, Nominalization Density, Paragraph Length and MTLD. They use their own definitions of Sentence and Word, independent of the Simple Readability Metrics. Short form: Cognitive Load Metrics. See `docs/cognitive-load-metrics-reference.md` for the factual definitions, formulas, directional mechanics, and inspection granularity of each metric.
_Avoid_: golden metrics, style metrics

### Sentence

In the Cognitive Load Reading and Writing Metrics, a run of prose ending in a period, exclamation mark or question mark. A period inside an abbreviation, version string, decimal or Identifier does not end a Sentence, and a Sentence has no minimum length.

### Word

In the Cognitive Load Reading and Writing Metrics, one countable unit of prose. A hyphenated compound is one Word, a number is one Word, and a Code Span or Identifier is one Word whatever it contains. Spellings listed as variants of one Canonical Preferred Term count as the same single Word.
_Avoid_: token

### Code Span

Inline text marked as code, such as a backticked API path, schema field or metric name.

### Prose Block

A paragraph or list item. Headings, fenced code blocks, tables and front matter are not Prose Blocks and are not measured by the Cognitive Load Reading and Writing Metrics.

### Identifier

A name for a technical thing written outside a Code Span, such as a region (`us-east-1`), metric name, API path or version string. It counts as one Word and is left out of Nominalization Density and MTLD.

### Canonical Preferred Term

The one spelling or name chosen to stand for a group of variants, such as "failover" for "fail over" and "fail-over".

### Vocabulary Set

One named collection of locked vocabulary from a single owner, such as engineering or one organization. It holds three lists: Immutable Terms, Canonical Preferred Terms and Identifiers. Sets come from three places: the starter set shipped with the tool, the user's own configuration, and the docs repo being measured.
_Avoid_: dictionary, lexicon, word list

### Immutable Term

A word or phrase whose exact meaning is fixed in engineering or in an organization, so it must not be reworded and is not counted as a nominalization.
_Avoid_: protected term, locked term

### Document

The complete Markdown input measured by the Cognitive Load Reading and Writing Metrics, made up of one or more Sections.

### Section

The Prose Blocks directly under one heading, up to the next heading of any level. Prose before the first heading is an untitled Section, and a document with no headings is one Section. Sections do not nest, so every Sentence belongs to exactly one.

### Clause

A subject together with a tensed verb, or an imperative (a subjectless bare-verb root whose only auxiliary, if any, is "do"). Infinitive, participle and gerund phrases are not Clauses. See `docs/adr/0001-python-sidecar-for-syntax-metrics.md`.

### T-Unit

One main Clause plus every Clause attached to or embedded in it. Parts of a Sentence joined by a conjunction or semicolon are separate T-Units only when each has its own subject and tensed verb. See `docs/adr/0001-python-sidecar-for-syntax-metrics.md`.

### Sidecar

The local Python subprocess (spaCy `en_core_web_trf`) that parses Sentences for Mean T-Unit Length and Clauses per T-Unit over JSON lines; when absent, those two metrics report as unavailable while the other five still run in Go. See `docs/adr/0001-python-sidecar-for-syntax-metrics.md`.

### Nominalization

A noun formed from a verb or adjective, such as "decision" from "decide". An Immutable Term is never counted as a Nominalization.
