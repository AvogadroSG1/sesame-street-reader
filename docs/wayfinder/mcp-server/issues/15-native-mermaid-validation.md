# Mermaid validation when a native host denies execution

- Type: grilling
- Status: resolved
- Blocked by: 09
- Beads: none

## Question

A host loads `mermaid-base` through the Skills extension. The user declines permission to run `mermaid_validate.py`.

Where should the agent find the [manual validation rule](09-fallback-without-skills-extension.md) if it never calls `read_workflow`? Decide how to convey it while keeping the bundled Mermaid skills unchanged.

## Answer

The writer and the server MUST both give agents this guidance verbatim.

> If the user declines mermaid_validate.py, use another validator only with separate approval for this diagram. If no validator is approved, use the Quick Validation Checklist in mermaid-base/SKILL.md. Report the manual check and say you skipped automated validation.

### Where agents find the rule

- **Writer workflow.** In [diagram-rewrites.md](../../../../skills/cognitive-load-writer/references/diagram-rewrites.md), make the Path A script step conditional on approval. Place the guidance beside that step.
- **Direct skill use.** Append the guidance to the [server instructions](12-tool-descriptions-draft.md#server-instructions). An agent can then see it without calling `read_workflow`.

Keep all four [bundled Mermaid skills](08-served-skill-tools-or-cli.md) unchanged.

### When the host hides instructions

An agent that loads only `mermaid-base` still sees the [Quick Validation Checklist](../../../../skills/mermaid-base/SKILL.md#quick-validation-checklist). The server cannot guarantee that the agent sees the reporting rule. The user’s denial still stands.
