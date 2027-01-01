# Verifying that tuned values transfer

- Type: grilling
- Status: resolved
- Blocked by: [Dial strata, explanations, and shipped sample](09-dial-strata-and-explanations.md), [Re-tuning and saving behavior](10-retuning-and-saving.md)

## Question

How will we tell whether saved Target Values help with a Document the reader did not use to tune? Choose the comparison, what the reader judges, and what evidence would count as success.

Distinguish a numerical match from a rewrite the reader actually prefers. Keep this check separate from measuring the shipped teaching examples.

## Answer

Offer an optional check after saving. Skipping it leaves the save intact. This check is beyond the MVP.

The reader picks a fresh Markdown Document for the kind of reading they tuned for. Exclude the tuning original, liked or disliked examples used in tuning, and shipped samples.

### Compare the original and one rewrite

1. **Check which values apply.** Honor Project Config. If no newly saved values apply, explain why and offer another Document.
2. **Prepare one rewrite.** Start from the untouched original. The Document’s effective Target Values MUST guide the rewrite. Preserve the facts, requirements, and Immutable Terms.
3. **Ask which version the reader would use.** Hide labels and scores. Let them choose either version, no preference, or neither. They may recognize the original.
4. **Reveal the result.** Name both versions and list the newly saved values that applied. Show the measured differences from those targets. Keep unmeasurable scores distinct from zero.

### What counts as evidence

A rewrite the reader prefers counts only if it keeps the source meaning. That is evidence for this Document, not proof that the saved values beat an ordinary rewrite.

Repeated wins on fresh Documents build confidence. No fixed number of wins is required.

A tie, a preference for the original, rejection of both, or a loss of meaning is not a win. A skipped check is not a loss. Hitting the numbers alone never counts as a win and is not a release gate.

Offer a direct return to tuning when the rewrite is not preferred. The check MUST NOT change the original or the saved values. Any new values still require [Review and Confirm](10-retuning-and-saving.md#write-only-after-confirm).

The [MVP find exercise](../../../plans/target-value-tuning.md#review-the-rewrite-then-find-a-detail) happens before saving, on the shipped sample. It checks one rewrite, not transfer. Keep both checks separate from the [sample and lesson release checks](09-dial-strata-and-explanations.md#release-checks-for-the-sample-and-lessons).
