# sesame-street-reader

**Find the lines that make your technical docs hard to read. Fix them with evidence, not vibes.**

`sesame-street-reader` measures Markdown prose on your machine. It names the exact line behind each problem:

- Runaway sentences and walls of text.
- Stacked requirements and lists hiding in prose.
- Comparisons and flows that read better as a table or diagram.

A bundled AI writing skill turns those findings into a measured rewrite. No score is treated as a universal writing grade.

## Before and after

One dense architecture doc, rewritten with the `cognitive-load-writer` skill:

<img src="docs/example_bad/ExampleBad.png" alt="Original document: long, dense paragraphs" width="100%">

<img src="docs/example_bad/ExampleBad-Revised.png" alt="Revised document: short sentences and focused bullets" width="100%">

| Metric | Before | After |
| --- | ---: | ---: |
| Mean Sentence Length (words) | 44.47 | 8.49 |
| Flesch-Kincaid Grade Level | 26.25 | 9.45 |
| Max Sentence Length (words) | 85 | 24 |
| Paragraph Length (mean words) | 52.25 | 9.16 |
| List-as-Prose (% of sentences) | 53.19 | 5.45 |
| Markdown tables | 0 | 6 |

*Illustrative project sample ([before](docs/example_bad/example_bad.md), [after](docs/example_bad/example_bad-Revised.md)), not a customer case study. This sample was poorly written, so every metric moved the right way. Most real documents involve trade-offs.*

## Why use it?

- **Find walls of text fast.** Each runaway sentence and oversized paragraph comes with its line number.
- **Unpack stacked requirements.** See sentences that hide several obligations, nested clauses, or comma-chained lists.
- **Spot tables and diagrams hiding in prose.** Find uneven comparisons and branching flows that read better as structure.
- **Set your own targets.** Pick numbers per audience and per folder. Nothing ships with a built-in grade.
- **Keep domain terms stable.** Vocabulary Sets protect fixed terms and system names from false flags.

## Choose a channel

Three channels run the same measurements on your machine.

| Channel | Pick it when | How it runs | Start here |
| --- | --- | --- | --- |
| **CLI** | You work in a terminal, a script, or CI. | You run `sesame-street-reader cogload`. | [Quick start](#quick-start) |
| **Local skill** | Your agent app supports plugins or skills. | Install the plugin in Codex, Claude, or APM. | [Install as a plugin](#install-as-a-plugin) |
| **MCP server** | Your agent app calls typed tools and you want no shell. | A host starts `sesame-street-reader mcp`. Folder Grants limit file access. | [Connect an MCP Host](SETUP.md#9-connect-an-mcp-host-optional) |

The MCP server needs the CLI install or an MCPB Bundle. All three channels download models only through `sidecar install`.

## Quick start

On macOS, use [Homebrew](https://brew.sh/):

```bash
brew tap avogadrosg1/sesame-street-reader
brew install sesame-street-reader
sesame-street-reader --version
```

On Windows x64, use the **Install Script** in PowerShell 7+:

```powershell
irm https://github.com/AvogadroSG1/sesame-street-reader/releases/latest/download/install.ps1 | iex
sesame-street-reader --version
```

Both install the CLI, then download the local models. Expect several GB and a few minutes. Need more? See the [Setup Guide](SETUP.md):

| Need | Setup Guide section |
| --- | --- |
| Scoop, a pinned version, `-Uninstall`, or `gh attestation verify` | [Windows install](SETUP.md#on-windows-x64-with-the-install-script) |
| Smart App Control blocks | [Smart App Control](SETUP.md#smart-app-control) |
| Windows run times | [Windows Latency](SETUP.md#windows-latency) |
| No Homebrew, or custom paths | [Configure and Troubleshoot](SETUP.md#7-configure-and-troubleshoot-local-analysis) |

Then measure any Markdown file:

```bash
sesame-street-reader cogload README.md
sesame-street-reader cogload --json README.md
```

Each run pairs document averages with the exact hotspot line:

```text
METRIC                                         VALUE  BASIS
Mean Sentence Length                           44.47  47 sentences
Max Sentence Length                               85  line 53: Because each cloud team uses familiar managed brokers…
Paragraph Length                               52.25  40 blocks; longest 130 words, line 53: Option A keeps Azure Service Bus or Event…
Clauses per T-Unit                              2.00  70 clauses in 35 T-units; densest 6 clauses, line 11…
List-as-Prose / Enumeration Density            53.19  25 of 47 sentences (38 enumerations); densest 4 enumerations, line 83…
Prose Comparison & Pseudo-Table Density         2.18  score 45.50 (18 markers, 6 slots, 25 spec tokens); 0 tables; worst block 6.00, line 79…
```

The [Command, Preferences & Vocabulary Reference](docs/usage.md) shows the full 13-metric table and every flag.

## Set targets for your readers

There are no built-in targets and no pass/fail gates. You pick the numbers. Set personal defaults once, then override them for an existing folder:

```bash
sesame-street-reader preferences set --user mean_sentence_length=15 max_sentence_length=20
sesame-street-reader preferences set --dir docs/runbooks max_sentence_length=25 paragraph_length.max=60
sesame-street-reader preferences list docs/runbooks
```

`cogload` then compares each metric with its target. The nearer folder wins, one key at a time:

```text
METRIC                 VALUE  TARGET VALUE     DIFF  SOURCE
Mean Sentence Length   44.47          15.0   +29.47  user preferences
Max Sentence Length       85            25      +60  project config
Paragraph Length       52.25        - / 60  - / +70  project config
```

Targets are diagnostic. A missed target never changes the exit code. See [Preferences](docs/usage.md#preferences-init-set-unset-and-list) for every key and the folder cascade.

## Install as a plugin

The repository ships as a portable plugin package. Pick your host below to install it.

Every install bundles `cognitive-load-writer` and four Mermaid skills. It also includes a `setup` skill tuned for Codex.

| System | Obtain the plugin | Connect local measurements | Start using it |
| --- | --- | --- | --- |
| **Codex UI** (ChatGPT desktop) | Individual: run `codex plugin marketplace add AvogadroSG1/sesame-street-reader`, then install **Sesame Street Reader** in **Plugins**. Team admin: **Admin → Plugins → Add → Import marketplace** with `https://github.com/AvogadroSG1/sesame-street-reader`. | Click **Set up** in the plugin UI. The onboarding skill installs the CLI, optional Sidecar, and Codex MCP server. | Start a chat and pick a default prompt, or ask to measure a Markdown file. |
| **Codex CLI** | Run `codex plugin marketplace add AvogadroSG1/sesame-street-reader`. Open `/plugins`, install **Sesame Street Reader**, and restart. | Ask Codex to run setup. Or install the CLI and run `sesame-street-reader mcp register --host codex`. | Ask Codex to diagnose or rewrite any Markdown file. |
| **Claude UI** (Claude Desktop & claude.ai) | **Desktop local tools:** install the `.mcpb` [MCPB Bundle](SETUP.md#install-an-mcpb-bundle) (macOS arm64 or Windows x64) from Releases. **Plugin skills (Desktop & claude.ai):** open **Plugins → Add → Add marketplace**, enter `AvogadroSG1/sesame-street-reader`, and add **Sesame Street Reader**. | `.mcpb` adds the six local MCP tools (`measure_document`, `read_workflow`, etc.). The marketplace adds `/sesame-street-reader:*` skills without a local binary. Pair both on Desktop for slash commands plus local scores. | With `.mcpb`, ask Claude to measure a Markdown file (uses `read_workflow`). With the plugin, invoke `/sesame-street-reader:cognitive-load-writer`. |
| **Claude CLI** (Claude Code) | Run `claude plugin marketplace add AvogadroSG1/sesame-street-reader`, then `claude plugin install sesame-street-reader@sesame-street-reader`. | Install the CLI. For typed tools, follow [Register in Claude Code](SETUP.md#register-in-claude-code). | Start a session (or run `/reload-plugins`) and invoke `/sesame-street-reader:cognitive-load-writer`. |
| **Other systems** (Cursor, Copilot CLI, Pi, Oh My Pi, etc.) | Run `apm install AvogadroSG1/sesame-street-reader`, or load the repo's `plugin.json` / `.claude-plugin/marketplace.json`. | Install the CLI. Or connect the MCP Server via `mcp register` or a manual stdio entry. | Invoke `cognitive-load-writer`, or ask your host to call `read_workflow` over MCP. |

Quick terminal commands for the three main plugin CLIs:

```bash
# Codex CLI and ChatGPT desktop
codex plugin marketplace add AvogadroSG1/sesame-street-reader

# Claude CLI (Claude Code)
claude plugin marketplace add AvogadroSG1/sesame-street-reader
claude plugin install sesame-street-reader@sesame-street-reader

# Generic harnesses via Microsoft APM (Cursor, Copilot, OpenCode, Gemini CLI, etc.)
apm install AvogadroSG1/sesame-street-reader
```

The skill still works without local tools. It gives qualitative UDL advice. It never invents scores.

See [Add the Writing Skill](SETUP.md#5-add-the-writing-skill-optional) for single-skill and local installs. See [Connect an MCP Host](SETUP.md#9-connect-an-mcp-host-optional) for `.mcpb` bundles and Folder Grants.

### What to expect during install (trust & prompts)

All scoring runs locally on your machine. No document text leaves your device for metrics.

| Question or warning | Why you see it | Safe choice |
| --- | --- | --- |
| **Third-party marketplace or org policy** | External GitHub marketplaces are not pre-vetted in the built-in directory. On Team or Enterprise plans, an admin controls which marketplaces and desktop extensions members can add. | Confirm the repo is `AvogadroSG1/sesame-street-reader`. On managed accounts, ask your workspace admin. |
| **Unsigned `.mcpb` bundle or binary** | Release artifacts and `.mcpb` bundles are not code-signed. Managed hosts or Windows Smart App Control may warn or block them. | Verify `.sha256` and GitHub build provenance (`gh attestation verify`). See [Install an MCPB Bundle](SETUP.md#install-an-mcpb-bundle) and [Smart App Control](SETUP.md#smart-app-control). |
| **Codex UI setup questions** | Clicking **Set up** asks two things: 13 metrics (~2.3 GB offline models) vs. 7 pure-Go metrics, and which folders to grant. It also asks before downloading files or editing outside your workspace. | Pick 7 pure-Go metrics for a fast, no-Python install. Grant only the folders you want measured. |
| **Claude UI extension form** | Installing the `.mcpb` bundle asks for Folder Grants (`read_only` / `writable`) and `auto_install` model consent (`ask`, `always`, or `never`). | Pick at least one folder and keep `ask` (default). See [Choose Folder Grants](SETUP.md#choose-folder-grants) and [Choose model consent](SETUP.md#choose-model-consent). |
| **What if I click Deny?** | Every refusal is honored. Nothing installs silently. | Seven pure-Go metrics still run without Python models. The skill still gives qualitative UDL advice with nothing installed. |

## Write with your AI assistant

Once installed, `cognitive-load-writer` pairs local measurements with Universal Design for Learning (UDL) levers.

The skill measures, edits, and measures again. It works in four modes:

| Mode | What it does |
| --- | --- |
| Diagnose | Explains hotspots by line. No rewrite. |
| Fact-preserving rewrite | Lightens prose and keeps every requirement. |
| Persona adaptation | Reshapes a doc for a CPTO, PMM, or Support reader. |
| Draft from scratch | Writes a new doc, then measures and refines it. |

How the skill uses your targets:

- It reads the destination folder's Target Values and Vocabulary Sets before editing.
- It treats configured targets as the goal.
- Its report shows each `Diff` and `Source`.
- It stops after 2–3 passes and lists what is still over target.

Try prompts like these:

> Make this Markdown easier to scan for an engineering reader. Preserve every requirement and show the measured before/after changes.

> Rewrite `docs/runbooks/failover.md` to meet this folder's targets.

> Set up my preferences so runbooks stay scannable for on-call engineers.

For a plain-language setup request, the skill proposes keys and numbers. It confirms the numbers and the scope (`--user` or `--dir`) before it writes anything.

<img src="docs/example_bad/agent-rewrite-output-1.png" alt="Skill report: why the original was hard to read, plus before and after metrics" width="100%">

The CLI reports evidence and never rewrites your Markdown. The skill rewrites only when you ask.

## First measurement over MCP

An MCP Host can call the same measurements as tools. Setup lives in one place: [Connect an MCP Host](SETUP.md#9-connect-an-mcp-host-optional).

```mermaid
flowchart LR
    Host["MCP Host"] -->|stdio| Server["MCP Server"]
    Server -->|"Folder Grants"| Docs["Your Markdown"]
    Server --> Sidecar["Sidecar models"]
```

1. Register the server with the CLI. This command opts in and never starts a download:

```bash
sesame-street-reader mcp register --host codex --read-only "/Team Docs"
```

2. Restart the host. Ask it to measure a file in that folder.
3. The host calls `measure_document`:

```json
{ "name": "measure_document", "arguments": { "path": "/Team Docs/plan.md" } }
```

4. The result holds Document metrics and a page of Section rankings. A missing model marks only its metrics `unavailable`. The result then carries the repair command.

See the [MCP tools reference](docs/usage.md#mcp) for the tools, paging, and recovery. The [Target Value walkthrough](docs/usage.md#tuning-your-reading-and-writing-targets) starts with short examples, then lets you try a rewrite without saving preferences.

## From prose to a clear comparison

Dense comparison prose hides uneven evidence. Here is an illustrative incident-management comparison (these evaluations are sample text, not current product recommendations):

> We believe that we are looking at Rootly for its good AI integrations, simple UI interface, great Slack integrations, even if its process is clunky. Even if Datadog can do AI integrations, and have good APM and OTEL metric collection it doesn't outweigh the costs. Finally, we could try to use PagerDuty, they are great at UI, Slack, and Process; their AI integrations aren't good but they do have a great display for on-call rotations.

Rewritten with a single framing sentence and a six-column table:

We are evaluating three incident-management tools across our core criteria:

| Tool | AI Integrations | UI | Slack | Process | Notable Extras / Notes |
| --- | --- | --- | --- | --- | --- |
| **Rootly** | Good | Simple | Great | Clunky | Not stated |
| **Datadog** | Supported | Not stated | Not stated | Not stated | Good APM and OTEL metric collection; cost outweighs benefits |
| **PagerDuty** | Not good | Great | Great | Great | Great display for on-call rotations |

Laying the options out in a visible grid immediately exposes where evidence is missing (`Not stated`) instead of letting prose smooth over the gaps.

## How it works

1. **Parse Markdown prose cleanly.** The CLI extracts paragraphs and list items while skipping non-prose blocks (code blocks, tables, headings, and front matter). It also loads your layered Vocabulary Sets.
2. **Calculate thirteen diagnostic measures locally.** Seven core metrics run purely in Go. Optional local Python models add syntax, entity, and diagrammability measures.
3. **Inspect hotspots and iterate.** Use line-level extremes and section pacing to target your edits, then measure again to confirm the trade-offs.

Metric availability degrades independently by local model:

| Runtime capability | Metrics unlocked | Missing-model behavior |
| --- | --- | --- |
| **Go binary only** | 7 metrics (mean sentence length, Flesch-Kincaid, max sentence length, paragraph length, MTLD, nominalization density, prose comparison) | Always available |
| **+ spaCy (`en_core_web_trf`)** | + 4 syntax metrics (T-unit length, clauses per T-unit, action density, list-as-prose) | Marks only those 4 `unavailable` with the reason |
| **+ GLiNER (`gliner_medium-v2.1`)** | + 2 entity & diagram metrics (entity/layer churn, diagrammable prose density) | Marks only those 2 `unavailable` with the reason |

Analysis runs locally after setup-time downloads. Bare CLI runs export no telemetry unless OpenTelemetry endpoints are explicitly configured. See [Setup Guide](SETUP.md) for disk estimates, cache paths, and daemon controls.

## We use it on these docs

We audited and revised this repository's maintained documentation with `sesame-street-reader cogload`. See [Documentation Quality Proof](docs/documentation-quality.md) for full corpus coverage, measured before-and-after tables, and caveats. Those measurements document the editing process; they do not prove every reader understands every page better.

## Learn more

| Read this | For |
| --- | --- |
| [Command, Preferences & Vocabulary Reference](docs/usage.md) | `cogload`, `preferences`, `vocabulary`, `analyze`, flags, and exit codes |
| [MCP tools reference](docs/usage.md#mcp) | Writing tools, local browser preview, paging, partial results, and skill mismatches |
| [Connect an MCP Host](SETUP.md#9-connect-an-mcp-host-optional) | Bundles, registration, Folder Grants, model consent, and repair |
| [Cognitive Load Metrics Reference](docs/cognitive-load-metrics-reference.md) | Definitions, formulas, and editing levers for all thirteen metrics |
| [Add the Writing Skill](SETUP.md#5-add-the-writing-skill-optional) | Plugin installs for Codex, Claude, Microsoft APM, and single-skill checkouts |
| [`cognitive-load-writer` skill](skills/cognitive-load-writer/SKILL.md) | Modes and workflow, plus its [Target Values guide](skills/cognitive-load-writer/references/targets-and-preferences.md) |
| [Prepare a Development Checkout](SETUP.md#6-prepare-a-development-checkout) | Contributor setup, test suites, and `AGENTS.md` |

## License & notices

`sesame-street-reader` is licensed under the MIT License; see [`LICENSE`](LICENSE). Third-party software and data licenses for embedded linguistic data and models appear in [`NOTICE`](NOTICE).
