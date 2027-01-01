# Tuning page prototype

- Type: prototype
- Status: resolved
- Blocked by: [05](05-elicitation-approach.md), [06](06-visual-page-delivery.md)

## Question

What should the tuning page look like and how should it behave? Build one rough page for the chosen approach. Peter reacts to it hands-on.

## Prototype

Open the [agreed MVP mockup](../../../../internal/mcpserver/tuning-flow-mockup.html) in a browser. It uses demo data and never writes User Preferences. The [earlier prototype](../../../../internal/mcpserver/tuning-page-prototype.html) is historical.

## Answer

**Show the benefit before asking the reader to configure anything.** Two readers found the early layout overwhelming. The new flow gives each page one job.

1. **Welcome.** Explain what Sesame Street Reader can do for the reader. Put the walkthrough promise and the only next action in one panel.
2. **Examples.** Show three cooking examples one at a time. **Show me the rewrite** reveals each example gently. Leave technical examples for Advanced.
3. **Walkthrough.** Offer Beginner or Advanced before the first setting. Both use A/B choices. Example Documents and manual values belong in Advanced.
4. **Rewrite review.** Show the full rewrite on its own. Do not ask the reader to find a detail here.
5. **Find a detail.** For the library sample, ask the same question on two separate pages: Original first, then the reviewed rewrite. **Show me the passage** scrolls to the answer and highlights it. There is no timer or score.
6. **Decide.** Offer **Looks great!**, **Revisit choices**, or **Refine with my agent**. Only the first leads to Review and Confirm. The handoff is copyable, not sent.

Use the [MVP spec](../../../plans/target-value-tuning.md) for the full flow and acceptance criteria. The [dial strata](09-dial-strata-and-explanations.md) and [saving rules](10-retuning-and-saving.md) still define the goals and write behavior.
