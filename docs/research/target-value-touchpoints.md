# Where users meet Target Values today

This audit answers one wayfinder ticket: [Where users meet Target Values today](../wayfinder/target-value-tuning/issues/04-current-target-value-touchpoints.md).

**Method.** An agent read the source, tests, skills, and guides on 2026-12-29. It did not run the binary. Output claims come from code and test assertions.

`CLW/` stands for `skills/cognitive-load-writer/`.

## Findings

- **No runtime prompt.** No CLI output and no MCP result tells an unconfigured user that Target Values exist.
- **No method for numbers.** The docs disclaim giving numbers: "You pick the numbers" and "examples, not recommendations".
- **Nearest flow.** The writer skill has a four-step "Plain-Language Setup". It runs only when the user already asks for setup.
- **Meanings live in one place.** Only the metrics reference explains the metrics. CLI output, CLI help, the starter TOML, and the MCP schemas do not link to it.

## Touchpoints

| Touchpoint | Source | Mentions Target Values | Says how to choose | Explains metrics |
| --- | --- | --- | --- | --- |
| README value props | `README.md:37` | Yes | No | No |
| README first run | `README.md:78-97` | No | No | No |
| README "Set targets for your readers" | `README.md:99-118` | Yes | No | No |
| README skill prompts | `README.md:190-192` | Yes | Delegates to the agent | No |
| SETUP "Confirm Your Installation" | `SETUP.md:202-219` | No | No | No |
| Usage guide, output | `docs/usage.md:40`, `:61` | Yes | No | Link only |
| Usage guide, preferences | `docs/usage.md:101-206` | Yes | No, disclaimed at `:199` | No |
| Usage guide, MCP walkthrough | `docs/usage.md:332-365` | Yes | No | No |
| Glossary | `CONTEXT.md:194-214` | Yes | No | Terms only |
| `setup` skill, choices | `skills/setup/SKILL.md:35-42` | No | No | No |
| `setup` skill, verify | `skills/setup/SKILL.md:102` | Read-only check | No | No |
| `setup` skill, handoff | `skills/setup/SKILL.md:107-112` | No | No | No |
| Writer skill | `CLW/SKILL.md:54`, `:69-71`, `:208` | Yes | "Propose keys and numbers", no method | Points to references |
| Writer targets guide | `CLW/references/targets-and-preferences.md:107-121` | Yes | Weak, one line at `:119` | No |
| Writer reader profiles | `CLW/references/reader-profiles.md:13-19` | Yes | Direction only, no numbers | Partial |
| Metrics reference | `docs/cognitive-load-metrics-reference.md:14-30` | One link | No | Yes |
| `cogload --help` | `cmd/cogload.go:43-60` | No | No | No |
| `cogload` table, unconfigured | `cmd/cogload.go:148-164` | No | No | Labels only |
| `cogload --json`, unconfigured | `internal/measure/payload.go:21` | Empty object | No | Key names only |
| `preferences` help | `cmd/preferences.go:24-156` | One-line summaries | No | No |
| `preferences list`, empty | `cmd/preferences.go:213` | Yes, no next step | No | No |
| `preferences init` template | `internal/preferences/write.go:37-61` | Yes | Bounds only | No |

## MCP Server

| Touchpoint | Source | What it says |
| --- | --- | --- |
| Server instructions | `internal/mcpserver/text.go:8` | Check targets before drafting. Treat them as diagnostic. No offer to set them. |
| `measure_document` result | `internal/mcpserver/ranking.go:24` | Explains ranking with and without a target. Does not say how to set one. |
| `list_target_values` | `internal/mcpserver/text.go:67` | Names `update_target_values` and `read_workflow`. |
| `list_target_values`, nothing set | `internal/mcpserver/list_settings.go:61-67` | Returns empty `files` and `targets`. No hint. |
| `update_target_values` | `internal/mcpserver/text.go:81-87` | Gives one example key. The schema lists no keys or meanings. |
| `read_workflow` | `internal/mcpserver/text.go:95` | Serves the metrics reference and targets guide. Its description names neither. |

## Writer skill behaviour

| Case | Behaviour | Source |
| --- | --- | --- |
| Targets set | Adopts them as the goal and reports each difference. | `CLW/SKILL.md:70`, `:117` |
| None set | Asks one or two questions and proposes a posture for this task. Saves nothing. | `CLW/SKILL.md:71` |
| After writing, none set | Shows a posture-neutral table. Makes no offer to save. | `CLW/SKILL.md:197` |
| Guard | Ordinary writing reads Target Values and MUST NOT edit them unless asked. | `CLW/references/targets-and-preferences.md:109` |

An opt-in offer fits the guard. A silent write does not.

## Material that already exists

- **Three quality levels.** `CLW/references/examples.md:16-29` measures one document at three levels.
- **Bad sample.** `docs/usage.md:42-59` shows full values for a bad sample. `docs/example_bad/` holds the revised version.
- **Postures.** `CLW/references/reader-profiles.md:15-19` maps three postures to directions without numbers.

## Gaps

| Feedback | Gap |
| --- | --- |
| "I did not know tuning exists" | The unconfigured `cogload` table has no hint. ADR 0005 keeps that table unchanged, so a hint needs a decision. |
| | `cogload --help` and the empty `preferences list` name no next step. |
| | The `setup` skill never asks about tuning. It targets Codex, so Claude users get no onboarding skill. |
| | The empty `list_target_values` result and the server instructions carry no offer. That wording is decision-owned and has fixtures. |
| | The writer skill never offers tuning when no targets are set. |
| "I do not know what the metrics mean" | CLI output, help, the starter TOML, and the MCP schema carry no meanings and no link. |
| | The key table in `docs/usage.md:156-172` gives types and bounds only. |
| "I do not know which numbers suit me" | No guide offers a method, such as measuring liked documents. |
| | No guide connects a posture to numbers. |
| | "Plain-Language Setup" has no procedure, samples, or preview step. |
| | The asymmetric `mtld` direction is easy to miss in the user-facing key table. |
