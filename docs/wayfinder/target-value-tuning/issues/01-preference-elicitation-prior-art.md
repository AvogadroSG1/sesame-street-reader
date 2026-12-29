# Preference elicitation prior art

- Type: research
- Status: resolved
- Blocked by: none

## Question

How do other tools and published studies turn a person's reactions into numeric settings? Cover pairwise choice, rating scales, exemplar documents, and live adjustment. State which methods suit about 15 numeric keys, and how many reactions each needs.

## Answer

No single method places 15 keys. The evidence favours a sequence: seed from liked documents, refine with a few grouped dials, and settle doubts with pairs. Full findings: [prior art research](../../../research/preference-elicitation-prior-art.md).

**Limit.** No study elicits numeric prose-metric targets. Every link to this tool is inference. Several sources rest on abstracts only. The research file marks which.

| Method | Strength | Weakness |
| --- | --- | --- |
| Forced-choice pairs | Most reliable reaction type. | Each pair carries little information, so many rounds. |
| Rating scales and sliders | Familiar. | Raters are inconsistent. Scores flatten near the optimum. Defaults attract answers. |
| Exemplar documents | Costs zero judgments. Sets every key at once. | Reflects what the user has, not what they want. |
| Live adjustment | Works for one or two dimensions per step. | Many independent sliders fail because keys interact. |

- **Budget.** Published flows stop at 10 to 20 reactions. Those flows cover 3 to 12 parameters.
- **Recommendation.** Measure liked documents as the seed. Refine four to six grouped dials, one or two per step, against measured text. Use pairs only to settle doubts.
- **Guards.** Cap the flow near 10 to 15 reactions. Open each dial at the seed value. Write only keys the user confirmed.
- **Exemplar rule.** Take percentiles of the liked documents, not their worst case.
- **Failure modes.** Anchoring on start values, fatigue, and weak judgment of one isolated dimension.
