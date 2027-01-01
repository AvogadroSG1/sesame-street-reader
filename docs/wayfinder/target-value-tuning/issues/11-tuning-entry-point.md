# Tuning entry point

- Type: grilling
- Status: resolved
- Blocked by: [Discovery touchpoints](07-discovery-touchpoints.md)

## Question

Which skill owns tuning: a new skill or an existing one?

Three paths MUST lead to the same flow:

- A direct chat request.
- An offer from the `setup` skill.
- An offer from `cognitive-load-writer`.

The flow MUST work on supported MCP Hosts without the `setup` skill.

## Answer

A dedicated tuning skill MUST own the visual flow. The MCP Server MUST bundle one copy. It MUST expose that copy through native Skills and the `read_workflow` index. A tools-only host MUST be able to find and load it without `setup`.

- A direct request to tune Target Values counts as opt-in. This includes re-tuning saved values.
- `setup` and `cognitive-load-writer` MUST hand off to the same skill only after the user accepts an offer. Neither skill owns the tuning steps.
- A request to set known Target Values stays in the existing preferences workflow. It MUST NOT open the tuning page.
- If the MCP Host cannot run the visual flow, skip offers. For a direct request, explain the limitation without starting text-only tuning.

Tuning can start without a Document. It has its own browser and save steps, separate from setup and writing.
