# Target Value tuning MVP

**Status:** Ready for implementation planning. The [interactive mockup](../../internal/mcpserver/tuning-flow-mockup.html) shows the agreed flow. It does not run live rewrites or write preferences.

## Problem

Readers can tell when writing is hard to follow. They do not always know which edits or settings would help.

The first prototype asked them to configure too much before showing the benefit.

## Solution

Show the benefit first. Let readers compare small examples before they choose settings.

Then let them read a full rewrite and try finding a detail in both versions. Nothing saves until they confirm it.

| Reader | What they need | What the flow offers |
| --- | --- | --- |
| New to tuning | See the benefit before making choices. | Three short examples, then a Beginner walkthrough. |
| Wants more control | Bring examples or refine a setting. | An Advanced walkthrough with optional Documents and manual controls. |
| Returning | Start from saved Target Values. | Open the rewrite workspace and offer the walkthrough again. |

## Entry and welcome

- A direct request to tune counts as opt-in. `setup` and `cognitive-load-writer` MAY offer tuning once per conversation. They MUST wait for acceptance. Follow the [discovery rules](../wayfinder/target-value-tuning/issues/07-discovery-touchpoints.md) and use [one bundled tuning skill](../wayfinder/target-value-tuning/issues/11-tuning-entry-point.md).
- Keep requests to set known values in the existing preferences workflow. Do not open tuning for those requests. Unsupported hosts MUST explain the local browser requirement. Do not offer a text-only tuning flow.
- Start first-time readers at **Configure Sesame Street Reader**. Lead with “Make text easier to follow (and write) without changing what it means.”
- In a panel, say: “We’ll walk you through a few examples, then help you choose how you’d like your writing agent to rewrite future documents.” Put **See the first example** in that panel as the only action.
- Show three cooking examples, one per page: find a detail, compare options, and follow a sequence. Show the Original first. **Show me the rewrite** reveals the rewrite and a short explanation over about three quarters of a second. Wait for **Next example** or **Choose a walkthrough**. The examples require no Document, model setup, or live rewrite.

## Choose settings

After the examples, ask **Which walkthrough do you want?** before the first A/B comparison.

| Path | What readers see | What stays out of the way |
| --- | --- | --- |
| **Beginner** | The shipped sample. One setting at a time: **Prefer A**, **Prefer B**, or **No preference**. | No Document picker, manual values, scores, or closer comparisons. |
| **Advanced** | The same five settings. Use the sample or choose an Original and optional example Documents. Technical teaching examples, closer comparisons, and manual controls are available here. | Document choices, exact values, and measured scores stay behind separate actions or disclosures. |

- **A/B.** Start with authored variants at opposite ends of the scale. Alternate which end appears first across settings. Show both on wide screens. Let readers switch between them on narrow screens.
- **Fine-tune this choice.** In Advanced, compare the picked version with the next stop toward the middle.
- **Choose a value manually.** In Advanced, let the reader pick any stop.

- Use the [five settings and their authored examples](../wayfinder/target-value-tuning/issues/09-dial-strata-and-explanations.md). A Tuning Dial is a grouped control. Its opening stop MUST NOT set a goal. An explicit choice can set goals. **No preference** leaves that setting's starting values alone.
- Use saved personal values first. Liked Documents MAY seed missing keys in Advanced: median for mean keys, P85 for maximum keys. Disliked Documents can flag differences, but MUST NOT set values. Project Config MUST NOT seed personal targets.
- If no saved value or seed applies, use the Original's valid primary score to position the control. Keep the exact value. The existing schema and [zero built-in Target Values](../adr/0005-layered-toml-metric-preferences.md) still apply.
- Resolve Original and example paths through the existing Folder Grant checks. The browser MUST NOT widen those grants.
- Keep the available settings usable when the Sidecar is absent. Mark dependent scores unavailable, not zero. Skip a setting if its primary score is unavailable. Do not imply the authored examples were measured on the reader's device.

## Review the rewrite, then find a detail

The agent MUST start each live rewrite from the untouched Original. Preserve its facts, requirements, and Immutable Terms. Use the selected goals and at most three measure-and-refine passes.

Label scores separately from goals. In Advanced, choosing an earlier try restores its settings and save draft.

1. **Review your rewrite.** Show the selected full rewrite on its own. Do not put a find prompt or a passage highlight here. If settings changed, ask the reader to refresh or restore the selected try before continuing.
2. **Find it in the original.** On the shipped Maple Library sample, ask “Which room has a projector?” Show only the Original. **Show me the passage** scrolls to and highlights Cedar's exact sentence.
3. **Find it in the rewrite.** Ask the same question. Show only the rewrite the reader just reviewed. The same button highlights the matching sentence, list item, or table row. Readers MAY advance without using either hint. Do not score or time the exercise.

Keep the selected try fixed through both find pages. A change to settings or a switch to another try MUST send the reader back to rewrite review.

Locate the matching fact in the selected try before opening the exercise. If the rewrite lost the fact, explain the problem and offer a new rewrite or a return to settings. Never point the hint at a guessed passage.

For a user-supplied Original, go straight from rewrite review to the decision below. Do not invent a question or substitute a different Document.

- **Passage hint.** Move focus to the answer and gently scroll to it. Use a short glow and a highlight that stays visible. With reduced motion, jump to the answer and keep the static highlight.
- **Example reveal.** Respect reduced motion and keep the desktop controls in place.

## Decide what to do next

| Action | Result | Preference write |
| --- | --- | --- |
| **Looks great!** | Open Review for the selected try. | None. |
| **Revisit choices** | Reopen the same walkthrough with the reader's choices intact. | None. |
| **Refine with my agent** | Offer a copyable chat message with the selected try, the Document name, and the choices made. | None. |

The handoff MUST NOT send a message or include Document text. Offer selectable text if copying is unavailable. The reader decides whether to paste it into chat.

## Review, Confirm, and save

- In Beginner, Review lists only proposed changes from settings the reader chose. The reader MAY deselect individual keys. A neutral walkthrough can end with **No changes to save**. Advanced uses the [proposal, exact-edit, and removal rules](../wayfinder/target-value-tuning/issues/10-retuning-and-saving.md). Advanced MAY review values without a rewrite.
- Confirm MUST show the User Preferences path and the exact additions, replacements, and removals. Only **Save to User Preferences** authorizes the write. The server MUST write all approved changes atomically, preserve unrelated keys, and leave Project Config untouched.
- If an approved key changed since Review, write nothing. Show the conflict and require fresh consent. If no changes are selected, finish without writing. After a successful save, show what changed.

## Delivery and acceptance

Follow [ADR 0008](../adr/0008-serve-target-value-tuning-on-loopback.md) and the [delivery contract](../wayfinder/target-value-tuning/issues/06-visual-page-delivery.md). The mockup is design evidence, not a server implementation or a compatibility claim.

| Given | When | Then |
| --- | --- | --- |
| No personal Target Values | The reader opts in from chat, setup, or writing | The same tuning skill opens the welcome. Declining an offer opens nothing. |
| First-time reader | They step through the examples and choose Beginner | They can finish with no preference and no writes. Advanced controls stay hidden. |
| A try with the shipped Original | The reader goes through both find pages | Both use the same question. The rewrite is the selected try. The hint targets only the answer. |
| A shipped-sample rewrite omits the projector fact | The reader tries to start the find exercise | Explain why it cannot start. Offer another rewrite or a return to settings. |
| An Advanced try with a supplied Original | They finish reading the rewrite | They can choose an outcome without a sample-specific question. |
| A selected try | They revisit choices or copy the handoff | The same choices are available. Nothing is sent or written by the page. |
| Approved changes | The reader confirms, or an approved key changed since Review | Only the approved keys are written on a fresh Confirm. The stale Confirm writes nothing. |
| Expired wait or a missing model | The reader requests a rewrite or opens scores | The page offers chat recovery or marks the dependent scores unavailable. |

- **Browser.** Verify keyboard focus, narrow layouts, and reduced motion.
- **MCP.** Follow the existing skill discovery and preference-write scenarios. Verify the exact save diff.
- **Assets.** Run the [sample and lesson release checks](../wayfinder/target-value-tuning/issues/09-dial-strata-and-explanations.md#release-checks-for-the-sample-and-lessons) against the shipped assets.
- **Compatibility.** Verify each host and platform before claiming support.

## Beyond the MVP

- The [optional fresh-Document check](../wayfinder/target-value-tuning/issues/13-verifying-tuned-values.md) tests transfer after saving. Keep it separate from the find exercise. Transfer results are not a release gate.
- A find exercise for user-supplied Documents needs a reliable way to line up the same fact in both versions. Automatic chat handoff and MCP Apps are separate work.
- No named presets, saved Reading Load Posture, new Target Value keys, or writes to Project Config.

See the [Wayfinder map](../wayfinder/target-value-tuning/map.md) for research and prior decisions.