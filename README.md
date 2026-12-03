# sesame-street-reader

Find the sentences and structures that make technical documents hard to read. `sesame-street-reader` measures Markdown prose locally and gives you concrete evidence for your next edit without treating any score as a universal writing grade.

## See what gets in the way

Running `sesame-street-reader cogload docs/example_bad/example_bad.md` on an illustrative project sample flags reading bottlenecks immediately. It pairs document-wide averages with the exact line holding the longest sentence or densest obligation stack.

```text
Document: 2090 words, 47 sentences

METRIC                                         VALUE  BASIS
Mean Sentence Length                           44.47  47 sentences
Flesch-Kincaid Grade Level                     26.25  2090 words, 47 sentences; 4109 syllables in 1979 prose words
Max Sentence Length                               85  line 53: Because each cloud team uses familiar managed brokers…
Paragraph Length                               52.25  40 blocks; longest 130 words, line 53: Option A keeps Azure Service Bus or Event…
MTLD                                          191.37  1979 eligible words
Nominalization Density                          2.25  47 of 2090 words; 12 exempt; top: portability (7), deployment (5), failure (4)…
Mean T-Unit Length                             38.40  35 T-units; 20 fragments left out
Clauses per T-Unit                              2.00  70 clauses in 35 T-units; densest 6 clauses, line 11…
Requirement / Action Density                    2.21  104 action units; densest 8 action units, line 53…
List-as-Prose / Enumeration Density            53.19  25 of 47 sentences (38 enumerations); densest 4 enumerations, line 83…
Entity / Layer Churn                     3.83 / 1.00  6 transitions; mean 3.83 distinct entities (max 10, line 5…)
Prose Comparison & Pseudo-Table Density         2.18  score 45.50 (18 markers, 6 slots, 25 spec tokens); 0 tables; worst block 6.00, line 79…
Diagrammable Prose Density                      1.82  CF: 9, ST: 0, EI: 18; 0 diagrams; 10 diagram-free sections; worst section 14.00, line 75…
```

*Illustrative project sample (`docs/example_bad/example_bad.md`), not a customer case study.*

## Why use it?

- **Locate long sentences and walls of text.** Spot runaway sentences and oversized paragraphs by exact line number before readers lose the thread.
- **Unpack stacked requirements and inline lists.** Surface sentences that hide multiple obligations, nested clauses, or comma-chained lists inside running prose.
- **Expose comparisons and non-linear flows that need structure.** Identify prose that compares options unevenly or weaves branching logic and multi-system handoffs better shown in a table or diagram.
- **Keep domain vocabulary consistent.** Lock fixed domain terms and system names in TOML Vocabulary Sets so the tool flags drift instead of your real terminology.
- **Choose optional Target Values.** Layer User Preferences with folder-level Project Config overrides. There are no built-in targets or pass/fail gates.

## Try it on your docs

Start here to choose a full local install or a lightweight Go-only CLI: **[Set up sesame-street-reader](SETUP.md)**.

Once `sesame-street-reader` is on your `PATH`, measure any Markdown file from your repository root:

```bash
sesame-street-reader cogload README.md
sesame-street-reader cogload --json README.md
```

See the [Command, Preferences & Vocabulary Reference](docs/usage.md) for `preferences`, Vocabulary Sets, and Simple Readability Metrics (`analyze`).

## From prose to a clear comparison

Dense comparison prose hides uneven evidence. Here is an illustrative incident-management comparison (these evaluations are sample text, not current product recommendations):

> We believe that we are looking at Rootly for its good AI integrations, simple UI interface, great Slack integrations, even if its process is clunky. Even if Datadog can do AI integrations, and have good APM and OTEL metric collection it doesn't outweigh the costs. Finally, we could try to use PagerDuty, they are great at UI, Slack, and Process; their AI integrations aren't good but they do have a great display for on-call rotations.

Rewritten with a single framing sentence and a six-column table:

We are evaluating three incident-management tools across our core criteria:

| Tool | AI Integrations | UI | Slack | Process | Notable Extras / Notes |
| --- | --- | --- | --- | --- | --- |
| **Rootly** | Good | Simple | Great | Clunky | Not stated |
| **Datadog** | Supported | Not stated | Not stated | Not stated | Good APM and OTEL metric collection; cost outweighs benefits |
| **PagerDuty** | Not good | Great | Great | Great | Great display for on-call rotations |

Laying the options out in a visible grid immediately exposes where evidence is missing (`Not stated`) instead of letting prose smooth over the gaps.

## How it works

1. **Parse Markdown prose cleanly.** The CLI extracts paragraphs and list items while skipping non-prose blocks (code blocks, tables, headings, and front matter). It also loads your layered Vocabulary Sets.
2. **Calculate thirteen diagnostic measures locally.** Seven core metrics run purely in Go. Optional local Python models add syntax, entity, and diagrammability measures.
3. **Inspect hotspots and iterate.** Use line-level extremes and section pacing to target your edits, then measure again to confirm the trade-offs.

Metric availability degrades independently by local model:

| Runtime capability | Metrics unlocked | Missing-model behavior |
| --- | --- | --- |
| **Go binary only** | 7 metrics (mean sentence length, Flesch-Kincaid, max sentence length, paragraph length, MTLD, nominalization density, prose comparison) | Always available |
| **+ spaCy (`en_core_web_trf`)** | + 4 syntax metrics (T-unit length, clauses per T-unit, action density, list-as-prose) | Marks only those 4 `unavailable` with the reason |
| **+ GLiNER (`gliner_medium-v2.1`)** | + 2 entity & diagram metrics (entity/layer churn, diagrammable prose density) | Marks only those 2 `unavailable` with the reason |

Analysis runs locally after setup-time downloads. Bare CLI runs export no telemetry unless OpenTelemetry endpoints are explicitly configured. See [Setup Guide](SETUP.md) for disk estimates, cache paths, and daemon controls.

## Write with your AI assistant

`sesame-street-reader` includes the `cognitive-load-writer` agent skill, which pairs CLI measurements with Universal Design for Learning editing levers to diagnose, simplify, or adapt documents for specific readers. The CLI itself only reports evidence and never rewrites your files automatically.

After installing the skill (see [Add the Writing Skill](SETUP.md#5-add-the-writing-skill-optional)), try a prompt like:

> Make this Markdown easier to scan for an engineering reader. Preserve every requirement and show the measured before/after changes.

## We use it on these docs

We audited and revised this repository's maintained documentation with `sesame-street-reader cogload`. See [Documentation Quality Proof](docs/documentation-quality.md) for full corpus coverage, measured before-and-after tables, and caveats. Those measurements document the editing process; they do not prove every reader understands every page better.

## Learn more

- [Command, Preferences & Vocabulary Reference](docs/usage.md) — `cogload`, `preferences`, `vocabulary`, `analyze`, flags, and exit codes.
- [Cognitive Load Metrics Reference](docs/cognitive-load-metrics-reference.md) — definitions, formulas, and editing levers for all thirteen metrics.
- [Prepare a Development Checkout](SETUP.md#6-prepare-a-development-checkout) — contributor setup, test suites, and `AGENTS.md`.

## License & notices

`sesame-street-reader` is licensed under the MIT License; see [`LICENSE`](LICENSE). Third-party software and data licenses for embedded linguistic data and models appear in [`NOTICE`](NOTICE).
