# Re-tuning and saving behavior

- Type: grilling
- Status: resolved
- Blocked by: [Elicitation approach](05-elicitation-approach.md), [Visual page delivery](06-visual-page-delivery.md), [Tuning page prototype](08-tuning-page-prototype.md)

## Question

How does a user with existing User Preferences re-enter the tuning flow? Where do dials open when targets already exist?

How does saving merge new values with existing keys? How can a user clear untouched keys? Define the Confirm screen's final consent step before the tuning page writes User Preferences directly.

What does Review show when the user likes a rewrite but no keys are checked? Decide what values it proposes and how the user can select them. Decide whether the user can edit exact values before Confirm.

## Answer

### Start with what the user has

- Use the same entry point for first tuning and re-tuning.
- Returning readers with **Target Values** in **User Preferences** open at the rewrite workspace. Offer **Teach again** to restart the welcome and walkthrough. Keep Document choices available in Advanced.
- Prefer saved values per key. Liked Documents seed only missing keys. **Project Config** MUST NOT seed personal targets.
- Without a saved value or seed, position the dial from the original's valid primary score. The stop MUST NOT round or replace exact starting values.

### Show what accepting will save

In Beginner, Review follows the rewrite. It proposes only changes from settings the reader chose. No preference leaves the current values alone.

In Advanced, Review works with the Original or any selected rewrite. Show exact values on request and label measured scores separately. Use these defaults:

| Source | First tuning | Re-tuning |
| --- | --- | --- |
| Goal from a moved dial or seed from liked Documents | Selected | Selected |
| Saved target not changed by this try | — | Keep |
| Valid measured score with no goal, seed, or saved target | Selected | Offered unchecked |
| MTLD or transition rate from eligible liked Documents | Offered unchecked | Offered unchecked |

- **A dial move sets the goal.** If the goal was 10 words and the rewrite measured 12.4, propose 10. An opening stop alone MUST NOT set a target.
- **Uncheck to keep.** An unchecked proposal leaves the current value alone. Keep unchecked proposals visible so users can select them again.
- **Remove to clear.** Offer **Remove saved target** per key, even for an untouched dial. Removing a personal target leaves **Project Config** alone.
- **Edit exact values.** Offer an expandable editor. Validate values against the existing schema. Edits change the proposed target, not the text or its scores.
- **Keep each try's draft.** Switching back to a try restores its selections, exact edits, and removals.

### Write only after Confirm

- **Before saving.** Show the destination file and each addition, replacement, or removal. **Save to User Preferences** is the final consent action.
- **No changes.** Say **No changes to save** and let the user finish without writing.
- **Conflict.** If a selected key no longer matches the prior state shown, write nothing. Show what changed and require fresh consent.
- **Success.** Write all approved changes atomically to **User Preferences**. Preserve every other key, including unrelated edits made since Review. Show what was saved or removed.
