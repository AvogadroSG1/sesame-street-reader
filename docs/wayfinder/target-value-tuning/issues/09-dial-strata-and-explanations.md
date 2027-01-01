# Dial strata, explanations, and shipped sample

- Type: grilling
- Status: resolved
- Blocked by: [Elicitation approach](05-elicitation-approach.md), [Tuning page prototype](08-tuning-page-prototype.md)

## Question

Define four or five strata for each grouped dial. Give each stratum a neutral label and a representative number. Set each stratum boundary, and state how coupled keys derive from them.

Write a plain-language explanation for each dial. Define a short example reveal that shows what changes as the dial moves. Specify the shipped neutral sample Document so every perceptible metric fires cleanly.

## Answer

Use five labeled stops on each dial. Stops propose rewrite goals after a user moves a dial. They are not preset Target Values, ratings of the reader, or proven boundaries of what readers can notice. The numbers are starting points informed by the [perceptible metrics research](../../../research/perceptible-metrics-for-tuning.md). Sidecar evidence is sparse.

These stops still define the goals. The [MVP walkthrough](../../../plans/target-value-tuning.md#choose-settings) presents A/B choices first. The manual control and technical teaching examples belong in Advanced.

### Stops and goal values

Read each scale from top to bottom. The first numeric column is the primary key. The other columns give its companion goals.

#### Sentence Pacing

| Stop | `mean_sentence_length` (words) | `max_sentence_length` (words) | `mean_t_unit_length` (words) |
| --- | ---: | ---: | ---: |
| Shortest | 7 | 18 | 6 |
| Short | 10 | 26 | 9 |
| Mid-length | 13 | 34 | 12 |
| Long | 17 | 45 | 16 |
| Longest | 22 | 60 | 20 |

#### Block Size

| Stop | `paragraph_length.mean` (words) | `paragraph_length.max` (words) |
| --- | ---: | ---: |
| Smallest | 12 | 38 |
| Small | 16 | 52 |
| Mid-size | 22 | 72 |
| Large | 32 | 100 |
| Largest | 48 | 150 |

#### Word Weight

| Stop | `nominalization_density` (per 100 words) | `flesch_kincaid_grade` (at 13 words per Sentence) |
| --- | ---: | ---: |
| Most everyday | 1.5 | 6 |
| More everyday | 2.5 | 8 |
| Mixed wording | 4 | 10 |
| More formal | 6.5 | 12.5 |
| Most formal | 9.5 | 15 |

#### Packing per Sentence

| Stop | `requirement_action_density` (actions per Sentence) | `clauses_per_t_unit` (Clauses per T-Unit) | `list_as_prose` (% of Sentences) |
| --- | ---: | ---: | ---: |
| Most spread out | 0.70 | 1.10 | 0 |
| More spread out | 0.95 | 1.25 | 8 |
| Mixed packing | 1.25 | 1.45 | 15 |
| More grouped | 1.65 | 1.70 | 25 |
| Most grouped | 2.20 | 2.00 | 40 |

#### Prose or Structure

| Stop | `prose_comparison` (score per 100 words) | `diagrammable_prose` (score per 100 words) | `entity_layer_churn.mean_distinct_entities` (Entities per block) |
| --- | ---: | ---: | ---: |
| Most tables and diagrams | 0 | 0 | 1 |
| More tables and diagrams | 1.5 | 0.8 | 1.5 |
| Mixed formats | 3 | 1.8 | 2.2 |
| More prose | 5 | 2.8 | 3 |
| Most prose | 7.5 | 4 | 4 |

### Starting positions and coupled goals

Use the primary score, not the companions, to locate the starting stop. Use the exact seed when one exists; otherwise use the original's measured primary score. The four boundaries are midpoints. A score on a boundary goes to the higher stop. Scores outside the anchor range land at the nearest end.

[Re-tuning and saving behavior](10-retuning-and-saving.md) defines how saved targets take priority over seeds and how Review proposes exact values.

| Dial | Boundaries in primary units |
| --- | --- |
| Sentence Pacing | 8.5, 11.5, 15, 19.5 |
| Block Size | 14, 19, 27, 40 |
| Word Weight | 2, 3.25, 5.25, 8 |
| Packing per Sentence | 0.825, 1.10, 1.45, 1.925 |
| Prose or Structure | 0.75, 2.25, 4, 6.25 |

- **Keep exact values.** Positioning MUST NOT snap the seed or rewrite its companions. A 10-word mean and a 60-word longest Sentence display as Short without changing either number. If neither source has a valid primary score, show no measured position. A real zero counts; a zero reported only because there was no input to measure does not.
- **Move goals together.** A dial move uses the selected stop's goals for the measurable keys. The two maximum keys use whole numbers. No dial moves another to resolve conflicting goals. Show what the rewrite achieved even when goals pull in different directions.
- **Adjust the grade for pace.** A selected Word Weight goal sets grade to its listed grade plus `0.39 × (pace − 13)`. Use the current Sentence Pacing goal, or the exact starting mean if that dial is untouched. Omit the derived grade if no valid pace exists. A pacing move alone MUST NOT create a Word Weight goal or change an untouched exact grade.
- **Keep excluded keys out.** `mtld` and `entity_layer_churn.transition_rate` do not belong to any dial. The [elicitation decision](05-elicitation-approach.md) covers how they can be offered from liked Documents.

### Teach each dial

Each stop MUST have a short, authored example. Keep the facts fixed across variants. The lesson updates instantly, without an agent rewrite or any change to the real dials. Lessons are available with or without the Sidecar.

| Dial | On-page explanation | What the example reveals |
| --- | --- | --- |
| Sentence Pacing | Change how often a sentence ends and gives you a pause. | Split or join the same booking facts. Highlight sentence ends and mark the longest Sentence. |
| Block Size | Change how much text you read before a paragraph break. | Move the breaks without changing the sentences or their order. Outline the longest Prose Block. |
| Word Weight | Choose between everyday and more formal words for the same idea. | Highlight wording such as “the desk decides” versus “the desk makes a decision.” Keep average Sentence length comparable across variants. |
| Packing per Sentence | Spread actions, conditions, and lists across sentences, or group them together. | Mark the same actions, condition, and three-item list as they move between separate Sentences or bullets and combined prose. |
| Prose or Structure | Read comparisons and handoffs in paragraphs, or show them in tables and diagrams. | Move the room facts and booking branches between prose, a comparison table, and a flow diagram. Group the named actors by role. |

Without spaCy, Packing per Sentence is unavailable for live tuning. Sentence Pacing and Prose or Structure stay usable for their pure-Go keys. Mark missing companion scores unavailable. Fixed examples MUST NOT imply those scores were measured on the user's device.

### Shipped sample: Booking a study room at Maple Library

Ship one fictional Markdown Document, about 260–340 words, in ordinary prose. The topic is neutral; the prose is not a recommended style. Use these facts and cues:

- **Compare rooms.** Give three rooms different seat counts, booking lengths, and equipment. Compare them in prose so a table can replace the comparison.
- **Request a booking.** Ask for a name, date, and group size in one inline list. Use a mix of Sentence and Prose Block lengths. Include some action nouns and several blocks of at least 20 words.
- **Follow the handoff.** The desk takes the request, Room Ledger checks and holds a slot, and the duty host handles arrival. If a room is unavailable, offer another slot. If none fits, close the request. A hold expires if it is not confirmed.

### Release checks for the sample and lessons

- **Original.** Measure with the shipped Sidecar models and built-in vocabulary. All 13 dial keys MUST report an observation. Include a detected Nominalization, a T-Unit with more than one Clause, an Action Unit, an Inline Enumeration, multiple Entities in a block, a prose comparison, and a flow that passes the Diagrammable Prose Density compounding gate.
- **Lessons.** Measure every authored variant. The primary score MUST move in the displayed direction between adjacent stops. The facts MUST stay the same, and the named technique MUST be visible. Companion scores need not match the goal numbers.
- **Structure lesson.** When a table replaces a prose comparison, `prose_comparison` MUST decrease. When a diagram replaces a prose flow, `diagrammable_prose` MUST decrease. Compare the per-100-word scores across the full lesson variants, not raw cue counts. An empty table or diagram does not count.
