# Discovery touchpoints

- Type: grilling
- Status: resolved
- Blocked by: [Where users meet Target Values today](04-current-target-value-touchpoints.md)

## Question

Where does the tool tell a user that tuning exists? Decide which touchpoints offer the flow, and what each says. The offer MUST stay opt-in.

## Answer

| Touchpoint | When | What to say |
| --- | --- | --- |
| `setup` skill | After initial setup connects a supported MCP Host and User Preferences has no Target Values. Skip CLI-only installs and repairs. | “Want to choose your own Target Values? Try tuning with live samples, or skip for now.” |
| `cognitive-load-writer` | After the writing task, when a supported MCP Host is connected and User Preferences has no Target Values. Project Config alone does not count. | “Want to set your own Target Values? Ask me to open tuning.” |
| CLI help | In `cogload --help` and `preferences --help` only. | Point to the usage guide section by its [agreed tuning title](12-tuning-terminology.md#answer). |
| README and SETUP | Link to one section in the usage guide. | “In a supported MCP Host, ask ‘Help me tune my Target Values.’ Nothing saves until you choose Confirm.” |

- The agent MUST offer at most once per conversation across setup and writing.
- The agent MUST check User Preferences before offering. If it cannot confirm there are no personal Target Values, skip the offer. Project Config can hide personal values in the effective list.
- The agent MUST wait for the user to opt in before opening the page. A direct request counts, even if the user already has Target Values.
- Only CLI help changes. The `cogload` table MUST stay as is. The same applies to `preferences list` output and JSON.
