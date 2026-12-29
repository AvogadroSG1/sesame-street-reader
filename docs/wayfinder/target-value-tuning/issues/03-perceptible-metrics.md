# Which metrics a reader can perceive

- Type: research
- Status: resolved
- Blocked by: none

## Question

For each of the 15 Target Value keys, can a reader feel a change in a short sample? State which keys move together, how long a sample each needs, and which need the Sidecar models. Use the metrics reference and measured documents in this repo.

## Answer

Thirteen of the 15 keys fit five dials a reader could judge. Two keys cannot be judged from samples. Full findings: [perceptible metrics research](../../../research/perceptible-metrics-for-tuning.md).

**Limit.** The Sidecar models were not installed. Seven keys have two anchor values only, not a measured spread. Every "can a reader feel it" verdict is inference. No reader was tested.

| Dial | Keys | Needs the Sidecar |
| --- | --- | --- |
| Sentence pacing | `mean_sentence_length`, `max_sentence_length`, `mean_t_unit_length` | One key |
| Block size | `paragraph_length.mean`, `paragraph_length.max` | No |
| Word weight | `flesch_kincaid_grade`, `nominalization_density` | No |
| Packing per Sentence | `clauses_per_t_unit`, `requirement_action_density`, `list_as_prose` | Yes |
| Prose or structure | `prose_comparison`, `diagrammable_prose`, `entity_layer_churn.mean_distinct_entities` | Two keys |

- **Not judgeable.** `mtld` and `entity_layer_churn.transition_rate`. Leave them unset, or derive them from documents the user points at.
- **Derive, do not ask.** Flesch-Kincaid Grade Level, Mean T-Unit Length, and the two max keys follow from other dials.
- **Coupling.** Flesch-Kincaid Grade Level tracks Mean Sentence Length (r = 0.82). A table or diagram in a Section halves two density scores with no prose change.
- **Sample length.** MTLD needs 100 eligible Words. Nominalization Density needs 20 Words per Prose Block.
- **Cropped samples mislead.** A five-Sentence crop misses its Document's Mean Sentence Length by a median 22%. Samples should be written to a known value.
- **Go-only setup.** The first three dials work without the Sidecar and can be measured live.
