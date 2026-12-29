# Perceptible Metrics for a Target Value Tuning Flow

**Reader Takeaway:** A reader can plausibly judge eight of the fifteen Target Value keys from short samples. Five more are felt weakly or as a prose-or-structure choice. Five dials cover those thirteen keys. Two keys (`mtld` and the churn transition rate) cannot be judged from samples at all.

*Verification date: 2026-12-29. Method: read the sources below, then ran `cogload --json` on 48 Markdown files in this repo. The Sidecar was not installed, so six metrics were never measured here.*

**Research Question:** Which Target Value keys can a person feel in a short text sample? How long must the sample be? Which keys move together? What values occur in real documents?

## Sources

| Source | Used for |
| --- | --- |
| [`docs/cognitive-load-metrics-reference.md`](../cognitive-load-metrics-reference.md) | Formulas, minimum sizes, tools per metric |
| [`docs/plans/metric-preferences.md`](../plans/metric-preferences.md) | The 15 leaf keys and their domains |
| `internal/preferences/schema.go` | The same 15 keys in code |
| [`docs/usage.md`](../usage.md) | Span levels per key (`D`, `S`, `B`, `T`) |
| [`CONTEXT.md`](../../CONTEXT.md) | Target Value, Cognitive Load Posture |
| `docs/example_bad/*.json` | The only committed Sidecar measurements |

## Limits of This Study

- **No Sidecar.** Six metrics (seven keys) reported `unavailable` on every file. Their ranges below come from two committed JSON files only.
- **Biased corpus.** Most repo docs were already edited with `cognitive-load-writer`. They skew short and plain. Only `docs/legacy_examples/` and `docs/example_bad/example_bad.md` show dense prose.
- **No human test.** Every "can a reader feel it" verdict is inference. No reader was asked.

## The 15 Keys at a Glance

"Pure Go" means the metric always runs. "spaCy" and "GLiNER" are Sidecar models.

| # | Key | Measures, in one line | Engine | Lowest span |
| --- | --- | --- | --- | --- |
| 1 | `mean_sentence_length` | Average Words per Sentence | Pure Go | Section |
| 2 | `flesch_kincaid_grade` | US school grade from Sentence length and syllables per Word | Pure Go | Section |
| 3 | `max_sentence_length` | Words in the single longest Sentence | Pure Go | Sentence |
| 4 | `paragraph_length.mean` | Average Words per paragraph or list item | Pure Go | Document |
| 5 | `paragraph_length.max` | Words in the longest paragraph or list item | Pure Go | Prose Block |
| 6 | `mtld` | How long the text runs before vocabulary starts repeating | Pure Go | Section |
| 7 | `nominalization_density` | Abstract action-nouns (*-tion*, *-ment*, *-ity*) per 100 Words | Pure Go | Prose Block |
| 8 | `mean_t_unit_length` | Words per complete thought (main Clause plus attachments) | spaCy | Section |
| 9 | `clauses_per_t_unit` | Clauses nested inside each complete thought | spaCy | Section |
| 10 | `requirement_action_density` | Separate actions or obligations per Sentence | spaCy | Sentence |
| 11 | `list_as_prose` | Percent of Sentences holding an inline list of three or more items | spaCy | Section |
| 12 | `entity_layer_churn.mean_distinct_entities` | Named systems or actors per paragraph | spaCy + GLiNER | Prose Block |
| 13 | `entity_layer_churn.transition_rate` | How often the main actor changes between Sentences | spaCy + GLiNER | Prose Block |
| 14 | `prose_comparison` | Table-shaped comparisons left as prose, per 100 Words | Pure Go | Prose Block |
| 15 | `diagrammable_prose` | Branching, state changes, and handoffs left as prose, per 100 Words | spaCy + GLiNER | Prose Block |

Sources: one-line meanings and engines from `docs/cognitive-load-metrics-reference.md`. Keys from `internal/preferences/schema.go` lines 16–30. Lowest span from the `.targets` levels table in `docs/usage.md`.

**Count:** eight keys are pure Go. Four need spaCy. Three need spaCy and GLiNER.

## Minimum Sample Size

Some metrics refuse short input. Others accept it but give noisy numbers.

| Key | Hard floor in the tool | Practical sample size (inference) |
| --- | --- | --- |
| `mean_sentence_length` | None. `0` with no Sentences. | 5–10 Sentences. See the noise table below. |
| `flesch_kincaid_grade` | None. Unclamped, no minimum Word count. | 5–10 Sentences, about 100 Words. |
| `max_sentence_length` | None. | One Sentence. |
| `paragraph_length.mean` | None. | 3–5 paragraphs. |
| `paragraph_length.max` | None. | One paragraph. |
| `mtld` | 100 eligible Words, else `too_short`. | 300+ Words. A 100-Word sample holds about one factor. |
| `nominalization_density` | 20 Words per Prose Block, else `too_short`. | 40–80 Words. One noun in 40 Words is 2.5 points. |
| `mean_t_unit_length` | None stated. Fragments are left out. | 5–10 Sentences. |
| `clauses_per_t_unit` | None stated. | 5–10 Sentences. |
| `requirement_action_density` | None. `0` with no Sentences. | 1–3 Sentences. |
| `list_as_prose` | None. `0` with no Sentences. | One Sentence to see it. 10+ Sentences for a stable percent. |
| `entity_layer_churn.mean_distinct_entities` | None stated. | One paragraph. |
| `entity_layer_churn.transition_rate` | Two Entity-bearing Sentences per block, else `too short`. | One paragraph of 3+ Sentences that name systems. |
| `prose_comparison` | None. `0` with no Words. | One paragraph or one list. |
| `diagrammable_prose` | A gate: one axis ≥ 2 units, or two axes with total ≥ 3. Else the score is `0`. | One paragraph that describes a flow. |

Source: the "Calculation and edge cases" block for each metric in `docs/cognitive-load-metrics-reference.md`.

### How Noisy Is Mean Sentence Length in a Short Sample?

I cut each measured Document into windows of N Sentences. I compared each window's mean to its Document's mean.

| Window (Sentences) | Windows | Median gap from Document mean | 90th percentile gap |
| --- | --- | --- | --- |
| 3 | 1907 | 26% | 74% |
| 5 | 1137 | 22% | 64% |
| 10 | 552 | 16% | 59% |
| 20 | 261 | 14% | 54% |
| 40 | 112 | 12% | 51% |

**Reading it:** a sample cut from a real Document rarely matches that Document's number. A tuning flow SHOULD write samples to a known value. It SHOULD NOT crop them from real files.

### Two Facts That Shape Sample Design

- **MTLD rarely fits a Section.** Of 743 measured Sections, 578 (78%) reported `too_short` for MTLD.
- **Most Prose Blocks are short.** 66% of 3,418 measured blocks have fewer than 20 Words. They report `too_short` for Nominalization Density.

## Keys That Move Together by Construction

These links follow from the formulas, not from style habits.

| Link | Why | Source |
| --- | --- | --- |
| `flesch_kincaid_grade` ← `mean_sentence_length` | Grade = 0.39 × MSL + 11.8 × syllables per Word − 15.59. One extra Word per Sentence adds 0.39 grade. | Reference, Flesch-Kincaid formula |
| `max_sentence_length` ≥ `mean_sentence_length` | A maximum cannot sit below its mean. | Reference, both formulas |
| `paragraph_length.max` ≥ `paragraph_length.mean` | Same reason. | Reference, Paragraph Length |
| `paragraph_length.max` ≥ `max_sentence_length` | A Prose Block boundary always ends a Sentence. A Sentence cannot outgrow its block. | Reference, MSL definitions |
| `mean_t_unit_length` ↔ `mean_sentence_length` | Both divide Words by a unit count. A Sentence with one main Clause is one T-Unit. They differ on coordinated Sentences and on fragments. | Reference, MLTU |
| `mean_t_unit_length` ← `clauses_per_t_unit` | Each added Clause adds Words to the same T-Unit. | Reference, MLTU levers |
| `requirement_action_density` ← Clause count | Finite and coordinated verbs count as Action Units. More Clauses per Sentence means more Action Units. | Reference, Requirement / Action Density |
| `list_as_prose` → `max_sentence_length` | An inline list of 3+ items lengthens its Sentence. | Reference, Max Sentence Length levers |
| `diagrammable_prose` ← Entities | The EI axis scores directed edges between Entities. | Reference, Diagrammable Prose Density |
| `prose_comparison`, `diagrammable_prose` ← structure | A table in the Section halves `prose_comparison`. A diagram halves `diagrammable_prose`. The prose can stay unchanged. | Reference, both formulas |
| `mtld` ↔ Vocabulary Set | Variants of one Canonical Preferred Term merge into one type. | Reference, MTLD definitions |

### Observed Correlations (48 Documents, Pure-Go Keys Only)

| Pair | Pearson r |
| --- | --- |
| `flesch_kincaid_grade` vs syllables per Word | 0.86 |
| `flesch_kincaid_grade` vs `mean_sentence_length` | 0.82 |
| `paragraph_length.mean` vs `paragraph_length.max` | 0.83 |
| `mean_sentence_length` vs `max_sentence_length` | 0.80 |
| `nominalization_density` vs syllables per Word | 0.70 |
| `mean_sentence_length` vs `paragraph_length.mean` | 0.63 |
| `nominalization_density` vs `flesch_kincaid_grade` | 0.52 |
| `mtld` vs `mean_sentence_length` | 0.48 |
| `mtld` vs `nominalization_density` | 0.14 |
| `prose_comparison` vs `mean_sentence_length` | −0.09 |

**Reading it:** `nominalization_density` has no formula link to grade. It still tracks syllables per Word, because *-tion* and *-ity* nouns are long. `prose_comparison` is independent of sentence pacing.

## Typical Range Observed

### Pure-Go Keys, Measured Here

Corpus: 48 files. Root `*.md`, `docs/*.md`, `docs/plans/*.md`, `docs/adr/*.md`, `docs/research/*.md`, `docs/agents/*.md`, `docs/legacy_examples/*.md`, and `docs/example_bad/*.md`. Sizes run from 37 to 4,627 Words (median 938).

| Key | n | Min | P25 | Median | P75 | Max |
| --- | --- | --- | --- | --- | --- | --- |
| `mean_sentence_length` | 48 | 2.85 | 8.46 | 10.22 | 12.41 | 44.47 |
| `flesch_kincaid_grade` | 48 | 3.46 | 6.80 | 9.53 | 12.62 | 26.25 |
| `max_sentence_length` | 48 | 10 | 22 | 28.5 | 34.75 | 85 |
| `paragraph_length.mean` | 48 | 2.85 | 13.95 | 16.13 | 18.86 | 67.39 |
| `paragraph_length.max` | 48 | 10 | 40 | 54 | 71.5 | 186 |
| `mtld` | 47 | 37.79 | 72.41 | 94.98 | 116.05 | 191.37 |
| `nominalization_density` | 48 | 0.64 | 1.65 | 2.75 | 4.24 | 11.21 |
| `prose_comparison` | 48 | 0.16 | 1.47 | 3.32 | 5.63 | 9.38 |

Notes on the extremes:

- **Minimums** for the first five rows come from `docs/adr/0000-template.md`, a 37-Word template. Treat them as a floor, not a style.
- **Maximums** for Sentence keys and `mtld` come from `docs/example_bad/example_bad.md`.
- **Maximums** for Paragraph Length come from `docs/legacy_examples/always_bad.md`.
- **`nominalization_density`** peaks in `docs/legacy_examples/pmm.md`. The six legacy examples sit at 6.7–11.2. Repo docs sit near 1–4.
- **Individual units:** the median Sentence has 9 Words (P75 14, max 85). The median Prose Block has 15 Words (P75 24, max 186).

### Sidecar Keys, From Two Committed Files Only

No Sidecar ran here. These values come from `docs/example_bad/example_bad.json` and `docs/example_bad/example_bad-Revised.json`. Two points are anchors, not a range.

| Key | Dense original | Revised |
| --- | --- | --- |
| `mean_t_unit_length` | 38.40 | 11.09 |
| `clauses_per_t_unit` | 2.00 | 1.19 |
| `requirement_action_density` | 2.21 | 0.79 |
| `list_as_prose` | 53.19 | 5.45 |
| `entity_layer_churn.mean_distinct_entities` | 3.83 | 0.73 |
| `entity_layer_churn.transition_rate` | 1.00 | 1.00 |
| `diagrammable_prose` | 1.82 | Not in the committed file |

The `diagrammable_prose` value comes from the sample table in `docs/usage.md`. The committed JSON files predate that metric.

**Watch `transition_rate`.** It reads 1.00 in both files. The revised file has one Transition in total. The rate averages only blocks with two or more Entity-bearing Sentences, so a few blocks decide it.

## Can a Reader Feel It? (Inference)

Everything in this section is the author's inference. It is not measured.

| Key | Feel it in a short sample? | Why |
| --- | --- | --- |
| `mean_sentence_length` | **Yes** | Pacing is obvious. Compare 8, 14, and 22 Words per Sentence. |
| `max_sentence_length` | **Yes** | One runaway Sentence is easy to spot. |
| `paragraph_length.mean` | **Yes** | Block size is visible before reading. |
| `paragraph_length.max` | **Yes** | One wall of text is visible at a glance. |
| `requirement_action_density` | **Yes** | "Do A, then B, and log C" reads as crowded. |
| `list_as_prose` | **Yes** | The fix is visible: an inline list against bullets. |
| `nominalization_density` | **Yes, with a pair** | "Make a decision" against "decide" is clear side by side. |
| `clauses_per_t_unit` | **Yes, with a pair** | Nested "if … which … because" reads as tangled. Readers will not name it. |
| `flesch_kincaid_grade` | **Partly** | Felt as "plain against formal". Hard to separate from Sentence length. |
| `mean_t_unit_length` | **Weakly** | Feels the same as Sentence length to a lay reader. |
| `entity_layer_churn.mean_distinct_entities` | **Weakly** | Needs a domain with named systems the reader knows. |
| `prose_comparison` | **Yes, but as a choice** | The reader judges "prose or table". That is a preference, not a slider. |
| `diagrammable_prose` | **Yes, but as a choice** | The reader judges "prose or diagram". Same shape. |
| `mtld` | **No** | It needs 100+ Words and a reader cannot sense the number. |
| `entity_layer_churn.transition_rate` | **No** | A 0–1 rate that few blocks decide. No reader intuition maps to it. |

## Proposed Dials (Inference)

Five dials cover thirteen keys. Each dial is one judgement a person can make.

```mermaid
flowchart LR
    D1["Dial 1<br/>Sentence pacing"] --> K1["mean_sentence_length<br/>max_sentence_length<br/>mean_t_unit_length"]
    D2["Dial 2<br/>Block size"] --> K2["paragraph_length.mean<br/>paragraph_length.max"]
    D3["Dial 3<br/>Word weight"] --> K3["flesch_kincaid_grade<br/>nominalization_density"]
    D4["Dial 4<br/>Packing per Sentence"] --> K4["clauses_per_t_unit<br/>requirement_action_density<br/>list_as_prose"]
    D5["Dial 5<br/>Prose or structure"] --> K5["prose_comparison<br/>diagrammable_prose<br/>mean_distinct_entities"]
```

| Dial | Question to the reader | Keys set | Sample needed | Sidecar? |
| --- | --- | --- | --- | --- |
| 1. Sentence pacing | "Are these Sentences too long, too short, or right?" | `mean_sentence_length`, `max_sentence_length`, `mean_t_unit_length` | 5–8 Sentences | Only for the third key |
| 2. Block size | "Is this paragraph too big to scan?" | `paragraph_length.mean`, `paragraph_length.max` | 3–5 paragraphs | No |
| 3. Word weight | "Are these Words too formal or abstract?" | `flesch_kincaid_grade`, `nominalization_density` | 60–100 Words | No |
| 4. Packing per Sentence | "Does each Sentence try to say too much?" | `clauses_per_t_unit`, `requirement_action_density`, `list_as_prose` | 3–6 Sentences | Yes, all three |
| 5. Prose or structure | "Would you rather see this as a table or diagram?" | `prose_comparison`, `diagrammable_prose`, `entity_layer_churn.mean_distinct_entities` | One paragraph plus its table or diagram twin | Only `prose_comparison` is pure Go |

### Design Notes per Dial

- **Dial 1 derives values.** Ask for the mean. Derive `max_sentence_length` from a ratio. In this corpus the median max is about 2.8 times the median mean (28.5 against 10.22).
- **Dial 2 follows the same pattern.** The median max is about 3.3 times the median mean (54 against 16.13).
- **Dial 3 must hold Dial 1 fixed.** Grade moves 0.39 per Word of Sentence length. Vary only Word choice in the samples. Then compute the grade target from both dials.
- **Dial 4 is dark without the Sidecar.** A user can still pick values. `cogload` will show `-` in `DIFF` until the Sidecar is installed (`docs/plans/metric-preferences.md`, unmeasurable states).
- **Dial 5 is closer to a toggle.** Low targets mean "push me to tables and diagrams". A three-step choice may serve better than a slider.

### Minimum Viable Flow Without the Sidecar

Dials 1, 2, and 3 use only pure-Go keys, apart from `mean_t_unit_length`. They cover six of eight pure-Go keys. They can be measured live on every regenerated sample.

## Keys a Person Probably Cannot Judge From Samples

| Key | Why not | Suggested handling (inference) |
| --- | --- | --- |
| `mtld` | Needs 100 eligible Words to compute and more to stabilise. The number has no felt meaning. Higher is not simply better: the reference flags both repetition and synonym drift. | Leave unset, or derive from documents the user points at. |
| `entity_layer_churn.transition_rate` | Bounded 0–1. Computed only over blocks with two Entity-bearing Sentences. Read 1.00 on both a dense and a revised file. | Leave unset. |
| `mean_t_unit_length` | Not separable from Sentence length by feel. | Derive from Dial 1. Do not ask. |
| `flesch_kincaid_grade` | A composite. A reader feels its two inputs, not the grade. | Compute from Dials 1 and 3. Do not ask directly. |
| `max_sentence_length`, `paragraph_length.max` | Judgeable, but a single outlier sample teaches little. | Derive from the mean with a ratio. Let the user adjust. |

## Open Questions

1. **Sidecar ranges are unknown.** Run the 48-file corpus on a machine with the Sidecar to fill the second range table.
2. **Are the dials independent to a reader?** Dials 1 and 4 may feel like one thing. Only a reader test can tell.
3. **Can generated samples hit a requested value?** The window study shows cropped text misses. Nobody has tested a writing agent against a target here.
4. **Is this corpus the right reference?** It reflects one author's edited docs. A user's own documents may sit elsewhere.
