# Where users meet Target Values today

- Type: research
- Status: resolved
- Blocked by: none

## Question

Where does a new user first meet the tool, and does each place mention Target Values? Cover the `setup` skill, the `cognitive-load-writer` skill, unconfigured `cogload` output, the MCP Server instructions and tool descriptions, and the user guides.

## Answer

Target Values are documented, but nothing at run time points to them. Full findings: [touchpoint audit](../../../research/target-value-touchpoints.md).

| Gap | Finding |
| --- | --- |
| Discovery | No CLI output and no MCP result tells an unconfigured user that tuning exists. |
| Meaning | Only the metrics reference explains the metrics. Nothing at run time links to it. |
| Numbers | No guide gives a method. The docs say "You pick the numbers". |

- **Natural offer points.** The `setup` skill handoff, the writer skill when no targets are set, the empty `preferences list`, and the empty `list_target_values` result.
- **Constraints.** ADR 0005 keeps the unconfigured `cogload` table unchanged. The MCP Server wording is decision-owned and has fixtures.
- **Host gap.** The `setup` skill targets Codex. Claude users get no onboarding skill.
- **Reusable material.** The writer skill already holds one document measured at three quality levels.
