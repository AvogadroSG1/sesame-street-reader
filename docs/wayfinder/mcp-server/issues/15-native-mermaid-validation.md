# Mermaid validation when a native host denies execution

- Type: grilling
- Status: open
- Blocked by: 09
- Beads: none

## Question

A host loads `mermaid-base` through the Skills extension. The user declines permission to run `mermaid_validate.py`.

Where should the agent find the [manual validation rule](09-fallback-without-skills-extension.md) if it never calls `read_workflow`? Decide how to convey it while keeping the bundled Mermaid skills unchanged.
