# Map: Target Value tuning

This file is the wayfinder map. It is an index, not a store. Each decision lives in one ticket file under [`issues/`](issues/).

## Destination

A decision-complete spec in `docs/plans/`, plus an ADR if a trade-off earns one. The spec defines an opt-in tuning flow. An agent runs it with a visual page. It ends with Target Values in the user's User Preferences.

The flow closes three gaps from the first user feedback:

| Gap | What the user says |
| --- | --- |
| Discovery | "I did not know I could tune it." |
| Meaning | "I do not know what these metrics measure." |
| Numbers | "I do not know which values suit me." |

Implementation is a separate effort.

## Notes

**Domain.** Use the terms in `CONTEXT.md`. Any Markdown this effort writes MUST pass `sesame-street-reader cogload` and the `cognitive-load-writer` skill.

**Tracker.** This folder is the tracker of record for this map. It needs no Beads access.

| Operation | How |
| --- | --- |
| Find the frontier | Scan `issues/` for `Status: open` files whose `Blocked by` files are all `resolved`. Lowest number wins. |
| Claim | Set `Status: claimed` and save before any work. |
| Resolve | Append the answer under `## Answer`. Set `Status: resolved`. Add one line to **Decisions so far** below. |
| Ask the human | Always use the question tool, never free prose. |

**Research.** Findings go in `docs/research/`. The ticket links to them.

**Settled while charting** (by Peter, 2026-12-29):

| Topic | Decision |
| --- | --- |
| Destination | A spec plus an ADR. No implementation on this map. |
| Output | Target Values in User Preferences, in the existing 15-key schema. |
| Surface | An agent runs the flow in an MCP Host. The agent builds the visual page. |
| Visual page | Required. Sliders and live samples are the product. |
| Neutrality | ADR 0005 stands. The flow is opt-in and ships no preset targets. It may ship sample text. |
| Order | Research how others elicit preferences before any prototype. |

**Candidate approaches.** Peter named three. Research and one grilling ticket choose among them.

| Approach | How the user reaches numbers |
| --- | --- |
| Critique samples | The user rates small samples on a scale. |
| Point at documents | The user names documents or folders they like or dislike. The tool measures them. |
| Explain and dial | The flow explains one metric. The user moves its value and sees new samples. |

**Known watch-outs.**

- The MCP server map ruled MCP apps UI widgets out of scope. This map reopens visual UI for tuning only.
- Six of the thirteen metrics need the Sidecar models. A user on the Go-only setup has seven.
- `update_target_values` already writes User Preferences through the MCP Server.

## Route

```mermaid
flowchart TD
    T01[01 Preference elicitation prior art]:::done
    T02[02 Visual UI on MCP Hosts]:::done
    T03[03 Which metrics a reader can perceive]:::done
    T04[04 Where users meet Target Values today]:::done
    T05[05 Elicitation approach]:::open
    T06[06 Visual page delivery]:::open
    T07[07 Discovery touchpoints]:::open
    T08[08 Tuning page prototype]:::blocked
    T01 --> T05
    T03 --> T05
    T02 --> T06
    T04 --> T07
    T05 --> T08
    T06 --> T08
    classDef open fill:#dbeafe,stroke:#2563eb,color:#111
    classDef blocked fill:#fef3c7,stroke:#d97706,color:#111
    classDef done fill:#e5e7eb,stroke:#6b7280,color:#111
```

Blue tickets are on the frontier. Amber tickets are blocked. Grey tickets are resolved. Arrows show blockers.

## Decisions so far

- [Preference elicitation prior art](issues/01-preference-elicitation-prior-art.md): Seed from liked documents, refine with a few grouped dials, settle doubts with pairs. Ratings alone are the weakest method.
- [Visual UI on MCP Hosts](issues/02-visual-ui-on-mcp-hosts.md): A local page reaches the most hosts. MCP Apps has the cleanest return path on fewer hosts.
- [Where users meet Target Values today](issues/04-current-target-value-touchpoints.md): Nothing at run time points an unconfigured user to tuning. No guide gives a method for numbers.
- [Which metrics a reader can perceive](issues/03-perceptible-metrics.md): Thirteen keys fit five dials. Two keys cannot be judged from samples. Cropped samples mislead.

## Not yet specified

- **Sample source.** Samples could come from the agent, from shipped text, or from the user's own documents. This waits on the elicitation approach.
- **Metric explanations.** The flow must teach each metric in plain words. Depth and order are unknown.
- **Metric coverage.** The flow may cover all 15 keys or lead with a few. It also needs a rule for the Go-only setup.
- **Reactions to numbers.** Some rule must turn ratings or liked documents into Target Values.
- **Entry point.** The flow could be a new skill, a step in the `setup` skill, or both.
- **Saving.** The flow needs a consent step before it writes, and a way to tune again later.
- **Terms.** The flow needs a name in `CONTEXT.md`.
- **Verification.** Something must show that tuned values match what the user likes.
- **ADR.** Whether any decision here earns one is not yet clear.

## Out of scope

- **Built-in preset targets.** ADR 0005 stands.
- **Writing Project Config.** The flow writes User Preferences only.
- **A text-only flow.** Peter chose "visual required". A host that cannot render the page is unsupported for tuning.
- **A CLI-only flow with no agent.** The agent runs the flow.
- **New concepts beyond Target Values.** No named presets and no saved Reading Load Posture.
- **Building the flow.** This map ends at the spec.
