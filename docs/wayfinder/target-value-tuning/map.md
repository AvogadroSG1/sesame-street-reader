# Map: Target Value tuning

This file is the wayfinder map. It is an index, not a store. Each decision lives in one ticket file under [`issues/`](issues/).

## Destination

**MVP design agreed.** The [MVP spec](../../plans/target-value-tuning.md) defines what to build. [ADR 0008](../../adr/0008-serve-target-value-tuning-on-loopback.md) records why it runs in a local browser. The [current mockup](../../../internal/mcpserver/tuning-flow-mockup.html) shows the experience with demo data.

**Required handoff artifact.** Include `internal/mcpserver/tuning-flow-mockup.html` when committing the MVP docs. The file is currently present only in the worktree.

The flow closes three gaps from the first user feedback:

| Gap | What the user says |
| --- | --- |
| Discovery | "I did not know I could tune it." |
| Meaning | "I do not know what these metrics measure." |
| Numbers | "I do not know which values suit me." |

The reader sees the benefit first, tries settings, and decides whether to save, revisit, or return to chat.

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

**Fixed boundaries.**

| Topic | Decision |
| --- | --- |
| Output | Write only User Preferences, using the existing 15-key schema. |
| Surface | The local MCP Server serves the page. The host agent runs live rewrites. |
| Controls | Keep the welcome simple. Offer A/B choices after the tour. Put manual controls in Advanced. |
| Neutrality | Tuning is opt-in. ADR 0005 stands: sample text is allowed, but no targets ship as defaults. |

**Known watch-outs.**

- The local browser is the MVP surface. MCP Apps are not part of this release.
- Six of the thirteen metrics need the Sidecar models. A user on the Go-only setup has seven.
- `update_target_values` already writes User Preferences through the MCP Server.

## Route

```mermaid
flowchart TD
    T01[01 Preference elicitation prior art]:::done
    T02[02 Visual UI on MCP Hosts]:::done
    T03[03 Which metrics a reader can perceive]:::done
    T04[04 Where users meet Target Values today]:::done
    T05[05 Elicitation approach]:::done
    T06[06 Visual page delivery]:::done
    T07[07 Discovery touchpoints]:::done
    T08[08 Tuning page prototype]:::done
    T09[09 Dial strata, explanations, and shipped sample]:::done
    T10[10 Re-tuning and saving behavior]:::done
    T11[11 Tuning entry point]:::done
    T12[12 Names for tuning and its controls]:::done
    T13[13 Verifying that tuned values transfer]:::done
    T01 --> T05
    T03 --> T05
    T02 --> T06
    T04 --> T07
    T05 --> T08
    T06 --> T08
    T05 --> T09
    T08 --> T09
    T05 --> T10
    T06 --> T10
    T08 --> T10
    T07 --> T11
    T09 --> T12
    T09 --> T13
    T10 --> T13
    classDef open fill:#dbeafe,stroke:#2563eb,color:#111
    classDef blocked fill:#fef3c7,stroke:#d97706,color:#111
    classDef done fill:#e5e7eb,stroke:#6b7280,color:#111
```

Blue tickets are ready. Amber tickets are blocked. Grey tickets are resolved. Arrows show blockers.

## Decisions so far

- [Preference elicitation prior art](issues/01-preference-elicitation-prior-art.md): Seed from liked documents, refine with a few grouped dials, settle doubts with pairs. Ratings alone are the weakest method.
- [Visual UI on MCP Hosts](issues/02-visual-ui-on-mcp-hosts.md): A local page reaches the most hosts. MCP Apps has the cleanest return path on fewer hosts.
- [Where users meet Target Values today](issues/04-current-target-value-touchpoints.md): Nothing at run time points an unconfigured user to tuning. No guide gives a method for numbers.
- [Which metrics a reader can perceive](issues/03-perceptible-metrics.md): Thirteen keys fit five dials. Two keys cannot be judged from samples. Cropped samples mislead.
- [Elicitation approach](issues/05-elicitation-approach.md): Choose between versions one setting at a time. Advanced can seed from examples or use manual controls.
- [Visual page delivery](issues/06-visual-page-delivery.md): Serve a local page inside the MCP Server. Bridge rewrites with a wait-and-chat flow, and save on Confirm.
- [Discovery touchpoints](issues/07-discovery-touchpoints.md): Offer in setup and the writer workflow. CLI help and docs point to one guide.
- [Tuning page prototype](issues/08-tuning-page-prototype.md): Value first, then examples, then Beginner or Advanced. Review the rewrite before the two find pages and the three outcomes.
- [Dial strata, explanations, and shipped sample](issues/09-dial-strata-and-explanations.md): Five stops per dial, fixed teaching examples, and one fictional library guide for live tuning.
- [Re-tuning and saving behavior](issues/10-retuning-and-saving.md): Start from saved values and confirm only the changes shown in Review.
- [Tuning entry point](issues/11-tuning-entry-point.md): One bundled skill owns tuning. Direct requests and accepted offers reach the same flow.
- [Names for tuning and its controls](issues/12-tuning-terminology.md): Name the reader-facing flow, the Tuning Dial, and its stops. Keep rewrite goals distinct from saved Target Values.
- [Verifying that tuned values transfer](issues/13-verifying-tuned-values.md): An optional fresh-Document check follows saving. It is separate from the MVP find exercise.

## Implementation handoff

1. Build the welcome, examples, and both walkthroughs from the agreed mockup.
2. Connect the tuning skill and local browser session to live rewrites.
3. Wire rewrite review, the paired find exercise, and the three outcomes.
4. Connect Confirm to the preference writer. Verify the save diff and the flow on the hosts we plan to support.

## Out of scope

- **Built-in preset targets.** ADR 0005 stands.
- **Writing Project Config.** The flow writes User Preferences only.
- **A text-only flow.** Peter chose "visual required". A host that cannot render the page is unsupported for tuning.
- **A CLI-only flow with no agent.** The agent runs the flow.
- **New concepts beyond Target Values.** No named presets and no saved Reading Load Posture.
- **Beyond the first release.** No automatic chat handoff, MCP Apps, or post-save fresh-Document check.
