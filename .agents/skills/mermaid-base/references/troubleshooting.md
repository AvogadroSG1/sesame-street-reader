# Mermaid Troubleshooting Guide

## Common Syntax Errors

### Missing Diagram Type Declaration

**Error:** Diagram renders as text or shows parsing error.

**Cause:** First line must declare the diagram type.

**Fix:**
```mermaid
%% WRONG - no diagram type
A --> B

%% CORRECT
flowchart LR
    A --> B
```

### Invalid Node IDs

**Error:** `Parse error on line X`

**Cause:** Node IDs cannot start with numbers or contain special characters.

**Invalid IDs:**
- `123node` (starts with number)
- `my-node` (contains hyphen)
- `node.name` (contains period)

**Valid IDs:**
- `node123`
- `my_node`
- `nodeName`
- `Node_123`

**Fix:**
```mermaid
%% WRONG
flowchart LR
    123 --> my-node

%% CORRECT
flowchart LR
    node123 --> my_node
```

### Unbalanced Brackets

**Error:** `Expecting 'X', got 'Y'`

**Cause:** Missing closing bracket or mismatched bracket types.

**Fix:**
```mermaid
%% WRONG - missing closing bracket
A[Start --> B[End]

%% CORRECT
A[Start] --> B[End]

%% WRONG - mismatched brackets
A(Start] --> B

%% CORRECT
A(Start) --> B
```

### Arrow Without Target

**Error:** `Parse error` or incomplete rendering.

**Cause:** Arrow syntax without a target node.

**Fix:**
```mermaid
%% WRONG
A -->
B

%% CORRECT
A --> B
```

---

## Special Character Handling

### Parentheses in Labels

**Problem:** Parentheses conflict with node shape syntax.

**Fix:** Use quotes or HTML entities.

```mermaid
%% WRONG
A[Process (v1)]

%% CORRECT - quotes
A["Process (v1)"]

%% CORRECT - HTML entity
A[Process &#40;v1&#41;]
```

### Quotes in Labels

**Fix:** Escape with backslash or use opposite quote type.

```mermaid
%% WRONG
A[Say "Hello"]

%% CORRECT
A["Say 'Hello'"]
A[Say \"Hello\"]
```

### Colons in Labels

**Problem:** Colons can conflict with syntax in certain contexts.

**Fix:**
```mermaid
%% WRONG in some contexts
A[Time: 10:00]

%% CORRECT
A["Time: 10:00"]
```

### HTML Entities

| Character | Entity |
|-----------|--------|
| `(` | `&#40;` |
| `)` | `&#41;` |
| `[` | `&#91;` |
| `]` | `&#93;` |
| `{` | `&#123;` |
| `}` | `&#125;` |
| `"` | `&#34;` or `&quot;` |
| `<` | `&#60;` or `&lt;` |
| `>` | `&#62;` or `&gt;` |
| `&` | `&#38;` or `&amp;` |

---

## Rendering Issues

### Diagram Not Rendering

**Possible causes:**
1. Syntax error (check browser console)
2. Mermaid library not loaded
3. Content Security Policy blocking

**Debug steps:**
1. Paste code into https://mermaid.live to test syntax
2. Check browser console for errors
3. Verify Mermaid is initialized

### Diagram Too Large/Small

**Fix:** Adjust the container size or use Mermaid configuration:

```javascript
mermaid.initialize({
    startOnLoad: true,
    maxTextSize: 90000,
    flowchart: {
        useMaxWidth: true,
        htmlLabels: true
    }
});
```

### Fonts Not Rendering Correctly

**Cause:** Font not available in rendering environment.

**Fix:** Use web-safe fonts or specify fallbacks:

```mermaid
%%{init: {
    'themeVariables': {
        'fontFamily': 'Arial, Helvetica, sans-serif'
    }
}}%%
```

### Dark Mode Issues

**Problem:** Diagram has wrong colors in dark mode.

**Fix:** Use dark theme or adjust colors:

```mermaid
%%{init: {'theme': 'dark'}}%%
```

---

## Layout Problems

### Overlapping Nodes

**Cause:** Too many nodes in a single direction.

**Fixes:**
1. Change direction (TD → LR or vice versa)
2. Use subgraphs to group nodes
3. Try ELK renderer for complex diagrams

```mermaid
%%{init: {'flowchart': {'defaultRenderer': 'elk'}}}%%
flowchart TD
    %% ELK provides better auto-layout
```

### Arrows Crossing

**Fixes:**
1. Reorder node definitions
2. Use different direction
3. Add invisible nodes as spacers

```mermaid
flowchart LR
    A --> B
    A --> C
    B --> D
    C --> D
    %% Hidden spacer
    invisible[" "]
    style invisible fill:none,stroke:none
```

### Long Labels Causing Issues

**Fixes:**
1. Use abbreviations with tooltips (in HTML context)
2. Break into multiple lines
3. Shorten labels and add legend

```mermaid
flowchart LR
    A["Very Long
    Label Here"]
```

---

## Tool Installation

### Installing mermaid-cli (mmdc)

**Prerequisites:** Node.js 16+

```bash
# Install globally
npm install -g @mermaid-js/mermaid-cli

# Verify installation
mmdc --version
```

### Puppeteer Issues

mermaid-cli uses Puppeteer for rendering. If you get Puppeteer errors:

```bash
# macOS
brew install chromium

# Linux (Ubuntu/Debian)
sudo apt-get install chromium-browser

# Set environment variable if needed
export PUPPETEER_SKIP_CHROMIUM_DOWNLOAD=true
export PUPPETEER_EXECUTABLE_PATH=/usr/bin/chromium-browser
```

### Headless Chrome Issues

**Error:** `Failed to launch chrome`

**Fixes:**
1. Install missing dependencies:
```bash
# Linux
sudo apt-get install -y libx11-xcb1 libxcomposite1 libxdamage1 \
    libxi6 libxtst6 libnss3 libcups2 libxss1 libxrandr2 \
    libasound2 libpangocairo-1.0-0 libatk1.0-0 libatk-bridge2.0-0 \
    libgtk-3-0
```

2. Use `--no-sandbox` flag:
```bash
mmdc -i input.mmd -o output.png -p puppeteer-config.json
```

With `puppeteer-config.json`:
```json
{
    "args": ["--no-sandbox"]
}
```

---

## Performance Issues

### Slow Rendering

**Causes:**
1. Too many nodes (>100)
2. Complex styling
3. Large text content

**Fixes:**
1. Split into multiple diagrams
2. Simplify styling
3. Use simpler node shapes
4. Consider static image export for documentation

### Memory Issues

**For large diagrams:**
1. Increase Node.js memory:
```bash
NODE_OPTIONS=--max-old-space-size=4096 mmdc -i large.mmd -o output.png
```

2. Use smaller image dimensions:
```bash
mmdc -i input.mmd -o output.png -w 800 -H 600
```

---

## Sequence Diagram Specific

### Messages Not Showing

**Problem:** Arrow without message text.

**Fix:** Always include message after colon:
```mermaid
sequenceDiagram
    %% WRONG
    A->>B:

    %% CORRECT
    A->>B: Message here
```

### Participant Order

**Problem:** Participants appear in wrong order.

**Fix:** Declare participants explicitly at the start:
```mermaid
sequenceDiagram
    participant A as First
    participant B as Second
    participant C as Third
```

---

## Gantt Chart Specific

### Date Format Issues

**Problem:** Tasks not rendering on correct dates.

**Fix:** Ensure date format matches `dateFormat`:
```mermaid
gantt
    dateFormat YYYY-MM-DD
    %% Dates must match: 2025-01-15
```

### Task Duration

**Valid duration formats:**
- `7d` - 7 days
- `1w` - 1 week
- `after taskId` - After another task

### Critical Path Not Highlighting

**Fix:** Use `crit` tag:
```mermaid
gantt
    Critical Task :crit, task1, 2025-01-01, 7d
```

---

## Validation Script Errors

### Script Not Found

```bash
# Ensure correct path
python3 ~/.claude/skills/mermaid/scripts/mermaid_validate.py --help
```

### Permission Denied

```bash
chmod +x ~/.claude/skills/mermaid/scripts/mermaid_validate.py
```

### Missing Dependencies

The validation script uses only Python standard library. No additional packages required.

For full validation with mmdc:
```bash
# Check if mmdc is installed
which mmdc

# Install if missing
npm install -g @mermaid-js/mermaid-cli
```

---

## Quick Debugging Checklist

1. **Syntax valid?** → Paste into https://mermaid.live
2. **Diagram type declared?** → First line must be `flowchart`, `sequenceDiagram`, etc.
3. **Node IDs valid?** → Letters/underscores only to start
4. **Brackets balanced?** → Check `[]`, `()`, `{}`
5. **Special chars escaped?** → Use quotes or HTML entities
6. **Direction appropriate?** → Try TD, LR, RL, BT
7. **Tool installed?** → Run `mmdc --version`

---

## Getting Help

- **Mermaid Live Editor:** https://mermaid.live - Interactive testing
- **Official Docs:** https://mermaid.js.org - Complete reference
- **GitHub Issues:** https://github.com/mermaid-js/mermaid/issues - Bug reports
