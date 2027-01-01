# Elicitation approach

- Type: grilling
- Status: resolved
- Blocked by: [01](01-preference-elicitation-prior-art.md), [03](03-perceptible-metrics.md)

## Question

Which approach takes the user from reactions to Target Values? Choose among critique samples, point at documents, and explain and dial, or combine them. State what the user does at each step.

## Answer

Combine A/B choices with live rewrites. Offer example Documents and manual controls in Advanced. Do not require a rating scale.

| Step | What the user does | What the flow does |
| --- | --- | --- |
| 1. Choose a starting point | Beginner uses the shipped sample. Advanced can choose an Original and optional liked or disliked Documents. | Measures each supplied Document. Seeds mean keys at the median and maximum keys at P85 from liked Documents. |
| 2. Choose settings and rewrite | Compares two versions per setting. Advanced can try closer comparisons or choose a stop. | Rewrites from the untouched Original using `cognitive-load-writer` guidance. Uses at most three measure-and-refine passes. |
| 3. Decide and review | Reads the rewrite, then chooses whether to review changes, revisit settings, or return to chat. | Binds Review to the selected try. Writes only approved changes after Confirm. |

- **Base Document.** Use a user Document or shipped sample. Restart every Rewrite from that untouched original.
- **Cold start.** Without example Documents, position the controls from valid scores on the Original. A position is not a recommendation.
- **Disliked contrast.** Disliked Documents flag dials with the biggest gap from liked ones. They never set targets directly.
- **Five Tuning Dials.** Each has five stops. Advanced can show exact keys.
- **Goal framing.** Target Values are goals, not gates. Advanced distinguishes goals from measured scores.
- **Comparison.** Review shows the selected rewrite on its own. Advanced can select an earlier try and restore its settings.
- **Confirm scope.** Use the [proposal and consent rules](10-retuning-and-saving.md). Beginner proposes only explicit choices. Advanced can review values without a rewrite.
- **Unjudgeable keys.** Leave `mtld` and `entity_layer_churn.transition_rate` unset by default. Long liked Documents offer them unchecked.
- **Go-only setup.** Pure-Go keys stay active. Sidecar-only dials show as unavailable and point to `sidecar install`.
- **Flow.** The [MVP spec](../../../plans/target-value-tuning.md) owns the order of screens and the reader-facing actions.
