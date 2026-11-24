---
name: mermaid-base
description: Create, update, improve, and experiment with MermaidJS diagrams. This skill should be used when users request diagram creation, diagram modifications, syntax help, or experimentation with different layouts and themes. Covers all 18+ Mermaid diagram types including flowcharts, sequence diagrams, class diagrams, state diagrams, ERDs, Gantt charts, and more.
---

# MermaidJS Diagram Skill

## Purpose

Enable creation, modification, improvement, and experimentation with MermaidJS diagrams across all diagram types. This skill provides syntax expertise, validation workflows, and variation generation for optimal diagram design.

## When to Use

Activate this skill when users request:
- "Create a {flowchart|sequence diagram|class diagram|...} for..."
- "Draw a diagram showing..."
- "Make a Mermaid diagram of..."
- "Fix this Mermaid syntax..."
- "Improve this diagram..."
- "Show me different layouts/themes for this diagram"
- "Validate this Mermaid code"
- "What diagram type should I use for..."

**Trigger keywords:** mermaid, flowchart, sequence diagram, class diagram, state diagram, ERD, entity relationship, Gantt chart, pie chart, git graph, mindmap, timeline, architecture diagram, C4, sankey, quadrant, block diagram, packet diagram

## Diagram Type Selection

Match user intent to appropriate diagram type:

| User Need | Diagram Type | Declaration |
|-----------|--------------|-------------|
| Process flow, decision logic | Flowchart | `flowchart TD` |
| Actor interactions over time | Sequence | `sequenceDiagram` |
| Object-oriented structure | Class | `classDiagram` |
| State transitions, workflows | State | `stateDiagram-v2` |
| Database relationships | ERD | `erDiagram` |
| Project timeline | Gantt | `gantt` |
| Proportions/percentages | Pie | `pie` |
| Priority/impact analysis | Quadrant | `quadrantChart` |
| Requirements tracing | Requirement | `requirementDiagram` |
| Branch/merge history | Git Graph | `gitGraph` |
| Hierarchical brainstorming | Mindmap | `mindmap` |
| Chronological events | Timeline | `timeline` |
| Flow quantities | Sankey | `sankey-beta` |
| Data visualization | XY Chart | `xychart-beta` |
| Layout composition | Block | `block-beta` |
| Network packets | Packet | `packet-beta` |
| System components | Architecture | `architecture-beta` |
| Software architecture | C4 | `C4Context` / `C4Container` |

## Operations

### Create

To create a new diagram:
1. Identify the appropriate diagram type (see table above)
2. Gather requirements: entities, relationships, flow direction
3. Generate diagram with proper syntax
4. Validate before presenting (see Validation section)
5. Offer variations if design choices exist

### Update

To update an existing diagram:
1. Parse existing Mermaid code to understand structure
2. Identify elements to modify, add, or remove
3. Make changes while preserving valid syntax
4. Re-validate after changes

### Improve

To improve a diagram:
1. Analyze for clarity issues:
   - Overcrowded nodes
   - Unclear flow direction
   - Missing labels
   - Inconsistent styling
2. Suggest structural improvements:
   - Subgraphs for grouping
   - Better node naming
   - Appropriate shape usage
   - Color coding for semantic meaning
3. Apply improvements and present comparison

### Experiment (Variations)

To generate diagram variations:
1. **Orientation variants**: Generate TD, LR, RL, BT versions (for flowcharts)
2. **Theme variants**: Generate with default, forest, dark, neutral themes
3. **Layout variants**: Try elk renderer for complex diagrams
4. Present all variations with syntax differences highlighted

## Validation Workflow

### Using the Validation Script

```bash
python3 ~/.claude/skills/mermaid/scripts/mermaid_validate.py <file.mmd>
```

Or validate inline content:
```bash
echo "graph TD; A-->B" | python3 ~/.claude/skills/mermaid/scripts/mermaid_validate.py --stdin
```

Full validation with mmdc (if installed):
```bash
python3 ~/.claude/skills/mermaid/scripts/mermaid_validate.py file.mmd --full
```

### Quick Validation Checklist

Before presenting any diagram, verify:
1. Diagram type declaration is first line
2. No unmatched quotes or brackets
3. Node IDs are valid (alphanumeric, underscores)
4. Arrow syntax matches diagram type
5. Keywords are correctly capitalized

### Common Syntax Rules

**Node IDs:**
- Valid: `A`, `node1`, `my_node`, `MyNode`
- Invalid: `my-node` (hyphen), `123` (starts with number), `node.1` (dot)

**Text labels:**
- Use brackets for text: `A[Label Text]`
- Escape special chars in labels: `A["Label with (parens)"]`

**Comments:**
- Use `%%` for comments in Mermaid code

## Quick Reference

### Flowcharts

```mermaid
flowchart TD
    A[Start] --> B{Decision}
    B -->|Yes| C[Action 1]
    B -->|No| D[Action 2]
    C --> E[End]
    D --> E
```

**Directions:** `TD` (top-down), `LR` (left-right), `RL`, `BT`

**Node shapes:**
- `[text]` - Rectangle
- `(text)` - Rounded rectangle
- `{text}` - Diamond (decision)
- `([text])` - Stadium
- `[[text]]` - Subroutine
- `[(text)]` - Cylinder (database)
- `((text))` - Circle
- `>text]` - Asymmetric

**Arrow types:**
- `-->` - Arrow
- `---` - Line
- `-.->` - Dotted arrow
- `==>` - Thick arrow
- `--text-->` - Arrow with label

### Sequence Diagrams

```mermaid
sequenceDiagram
    participant A as Alice
    participant B as Bob
    A->>B: Hello
    B-->>A: Hi back
    Note over A,B: Conversation
```

**Arrow types:**
- `->` - Solid line
- `-->` - Dashed line
- `->>` - Solid arrow
- `-->>` - Dashed arrow
- `-x` - Cross end
- `-)` - Open arrow

### Class Diagrams

```mermaid
classDiagram
    class Animal {
        +String name
        +eat()
    }
    Animal <|-- Dog
    Animal <|-- Cat
```

**Relationships:**
- `<|--` - Inheritance
- `*--` - Composition
- `o--` - Aggregation
- `-->` - Association
- `..>` - Dependency
- `..|>` - Realization

### State Diagrams

```mermaid
stateDiagram-v2
    [*] --> Idle
    Idle --> Processing: start
    Processing --> Completed: done
    Completed --> [*]
```

### Entity Relationship Diagrams

```mermaid
erDiagram
    CUSTOMER ||--o{ ORDER : places
    ORDER ||--|{ LINE-ITEM : contains
```

**Cardinality:**
- `||` - Exactly one
- `o|` - Zero or one
- `}|` - One or more
- `o{` - Zero or more

### Gantt Charts

```mermaid
gantt
    title Project Timeline
    dateFormat YYYY-MM-DD
    section Phase 1
    Task 1: 2025-01-01, 7d
    Task 2: after Task 1, 5d
```

### Themes

Apply via directive:
```mermaid
%%{init: {'theme': 'forest'}}%%
flowchart TD
    A --> B
```

**Available themes:** `default`, `forest`, `dark`, `neutral`, `base`

## Detailed References

For comprehensive syntax and examples:
- `references/diagram-types.md` - Full syntax for all 18 diagram types
- `references/themes-and-styling.md` - Theme customization, colors, fonts
- `references/common-patterns.md` - Reusable patterns and best practices
- `references/troubleshooting.md` - Common errors and fixes

## Output Best Practices

1. **Always provide copy-ready code** in fenced code blocks with `mermaid` language
2. **Include diagram type declaration** as first line
3. **Use meaningful node IDs** that reflect content
4. **Add labels** to edges when relationships need clarification
5. **Group related nodes** using subgraphs when complexity warrants
6. **Suggest preview** at https://mermaid.live for interactive testing

## Example Workflows

### Create Flowchart

**User**: "Create a flowchart for user login"

**Response**:
1. Identify diagram type: Flowchart (decision-based process)
2. Generate diagram:

```mermaid
flowchart TD
    A([Start]) --> B[Enter Credentials]
    B --> C{Valid?}
    C -->|Yes| D[Grant Access]
    C -->|No| E[Show Error]
    E --> B
    D --> F([End])
```

3. Offer variations: "Would you like to see this with left-to-right layout or with a different theme?"

### Experiment with Variations

**User**: "Show me different layouts for this diagram"

**Response**:
Generate and present:
1. **Top-Down (TD)** - default vertical flow
2. **Left-Right (LR)** - horizontal flow, good for processes
3. **Forest theme** - softer green-tinted colors
4. **Dark theme** - dark background for presentations

Each variation includes:
- Complete Mermaid code
- When this layout works best
- Preview link: https://mermaid.live

### Fix Syntax Error

**User**: "Fix this: graph TD; A--B"

**Response**:
1. Validate: Missing arrow head, `--` creates a line but likely meant arrow
2. Corrected syntax:

```mermaid
graph TD
    A --> B
```

3. Explanation: Use `-->` for arrows, `---` for lines without arrows
