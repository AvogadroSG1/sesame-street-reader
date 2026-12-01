# Mermaid Themes and Styling Reference

## Built-in Themes

Mermaid includes five built-in themes that can be applied to any diagram.

### Available Themes

| Theme | Description | Best For |
|-------|-------------|----------|
| `default` | Standard colors, blue-dominant | General use, documentation |
| `forest` | Green-tinted, nature colors | Environmental, growth topics |
| `dark` | Dark background, light text | Presentations, dark mode UIs |
| `neutral` | Grayscale, minimal color | Professional documents, printing |
| `base` | Minimal styling, customization base | Custom theme development |

### Applying Themes

Use the init directive at the start of any diagram:

```mermaid
%%{init: {'theme': 'forest'}}%%
flowchart LR
    A --> B --> C
```

### Theme Examples

#### Default Theme
```mermaid
%%{init: {'theme': 'default'}}%%
flowchart LR
    A[Start] --> B{Decision}
    B -->|Yes| C[Action]
    B -->|No| D[End]
```

#### Forest Theme
```mermaid
%%{init: {'theme': 'forest'}}%%
flowchart LR
    A[Start] --> B{Decision}
    B -->|Yes| C[Action]
    B -->|No| D[End]
```

#### Dark Theme
```mermaid
%%{init: {'theme': 'dark'}}%%
flowchart LR
    A[Start] --> B{Decision}
    B -->|Yes| C[Action]
    B -->|No| D[End]
```

#### Neutral Theme
```mermaid
%%{init: {'theme': 'neutral'}}%%
flowchart LR
    A[Start] --> B{Decision}
    B -->|Yes| C[Action]
    B -->|No| D[End]
```

---

## Custom Theme Variables

Override specific theme variables using `themeVariables`:

```mermaid
%%{init: {
    'theme': 'base',
    'themeVariables': {
        'primaryColor': '#ff6b6b',
        'primaryTextColor': '#ffffff',
        'primaryBorderColor': '#c92a2a',
        'lineColor': '#868e96',
        'secondaryColor': '#ffd43b',
        'tertiaryColor': '#40c057'
    }
}}%%
flowchart TD
    A[Primary] --> B[Secondary]
    B --> C[Tertiary]
```

### Common Theme Variables

#### General Colors

| Variable | Description | Default |
|----------|-------------|---------|
| `primaryColor` | Main element fill | Theme-dependent |
| `primaryTextColor` | Text on primary elements | Theme-dependent |
| `primaryBorderColor` | Border on primary elements | Theme-dependent |
| `secondaryColor` | Secondary element fill | Theme-dependent |
| `tertiaryColor` | Tertiary element fill | Theme-dependent |
| `lineColor` | Connection lines | Theme-dependent |

#### Background Colors

| Variable | Description |
|----------|-------------|
| `background` | Diagram background |
| `mainBkg` | Main content background |
| `secondBkg` | Secondary areas background |

#### Text Settings

| Variable | Description |
|----------|-------------|
| `textColor` | Default text color |
| `fontFamily` | Font family (e.g., `"Arial, sans-serif"`) |
| `fontSize` | Base font size |

#### Flowchart-Specific

| Variable | Description |
|----------|-------------|
| `nodeBorder` | Node border color |
| `nodeTextColor` | Text inside nodes |
| `clusterBkg` | Subgraph background |
| `clusterBorder` | Subgraph border |

#### Sequence Diagram-Specific

| Variable | Description |
|----------|-------------|
| `actorBkg` | Actor/participant background |
| `actorBorder` | Actor border |
| `actorTextColor` | Actor text |
| `activationBorderColor` | Activation box border |
| `activationBkgColor` | Activation box fill |
| `noteBkgColor` | Note background |
| `noteBorderColor` | Note border |
| `noteTextColor` | Note text |
| `signalColor` | Arrow color |
| `signalTextColor` | Arrow label text |

#### Class Diagram-Specific

| Variable | Description |
|----------|-------------|
| `classText` | Class text color |

#### State Diagram-Specific

| Variable | Description |
|----------|-------------|
| `labelColor` | Label text color |
| `altBackground` | Alternate state background |

#### Gantt-Specific

| Variable | Description |
|----------|-------------|
| `sectionBkgColor` | Section background |
| `taskBkgColor` | Task bar fill |
| `taskBorderColor` | Task bar border |
| `taskTextColor` | Task text |
| `taskTextOutsideColor` | Text outside task |
| `doneTaskBkgColor` | Completed task fill |
| `activeTaskBkgColor` | Active task fill |
| `critBkgColor` | Critical task fill |
| `critBorderColor` | Critical task border |
| `todayLineColor` | Today marker line |

---

## Inline Node Styling

### Style Directive

Apply styles to specific nodes using the `style` directive:

```mermaid
flowchart LR
    A --> B --> C
    style A fill:#f9f,stroke:#333,stroke-width:4px
    style B fill:#bbf,stroke:#f66,stroke-width:2px,color:#fff,stroke-dasharray: 5 5
```

### Style Properties

| Property | Description | Example |
|----------|-------------|---------|
| `fill` | Background color | `#ff6b6b` |
| `stroke` | Border color | `#333` |
| `stroke-width` | Border thickness | `2px` |
| `color` | Text color | `#fff` |
| `stroke-dasharray` | Dashed border | `5 5` |
| `opacity` | Transparency | `0.5` |

---

## Class-Based Styling

### Define and Apply Classes

```mermaid
flowchart LR
    A:::success --> B:::warning --> C:::error

    classDef success fill:#40c057,stroke:#2f9e44,color:#fff
    classDef warning fill:#ffd43b,stroke:#fab005,color:#000
    classDef error fill:#ff6b6b,stroke:#fa5252,color:#fff
```

### Apply Class to Multiple Nodes

```mermaid
flowchart LR
    A --> B --> C --> D
    class A,C success
    class B,D warning

    classDef success fill:#40c057,stroke:#2f9e44
    classDef warning fill:#ffd43b,stroke:#fab005
```

### Special Classes

| Class | Effect |
|-------|--------|
| `default` | Modify default node style |

```mermaid
flowchart LR
    A --> B --> C
    classDef default fill:#e7f5ff,stroke:#1971c2
```

---

## Subgraph Styling

```mermaid
flowchart TB
    subgraph one[First Group]
        direction LR
        A --> B
    end
    subgraph two[Second Group]
        direction LR
        C --> D
    end
    one --> two

    style one fill:#e7f5ff,stroke:#1971c2
    style two fill:#fff3bf,stroke:#fab005
```

---

## Link/Arrow Styling

### Style Connections by Index

```mermaid
flowchart LR
    A --> B --> C --> D
    linkStyle 0 stroke:#ff6b6b,stroke-width:4px
    linkStyle 1 stroke:#40c057,stroke-width:2px,stroke-dasharray:5
    linkStyle 2 stroke:#228be6,stroke-width:3px
```

### Style All Links

```mermaid
flowchart LR
    A --> B --> C
    linkStyle default stroke:#868e96,stroke-width:2px
```

---

## Font Configuration

### Set Font Family

```mermaid
%%{init: {
    'theme': 'base',
    'themeVariables': {
        'fontFamily': 'Georgia, serif'
    }
}}%%
flowchart LR
    A[Serif Font] --> B[Example]
```

### Common Font Stacks

| Use Case | Font Stack |
|----------|------------|
| Sans-serif | `"Arial, Helvetica, sans-serif"` |
| Serif | `"Georgia, Times New Roman, serif"` |
| Monospace | `"Consolas, Monaco, monospace"` |
| System | `"-apple-system, BlinkMacSystemFont, Segoe UI, sans-serif"` |

---

## Color Reference

### Recommended Color Palettes

#### Status Colors

| Status | Color | Hex |
|--------|-------|-----|
| Success | Green | `#40c057` |
| Warning | Yellow | `#fab005` |
| Error | Red | `#fa5252` |
| Info | Blue | `#228be6` |
| Neutral | Gray | `#868e96` |

#### Brand-Safe Palette

| Purpose | Light | Dark |
|---------|-------|------|
| Primary | `#4dabf7` | `#1971c2` |
| Secondary | `#f783ac` | `#c2255c` |
| Accent | `#ffd43b` | `#f59f00` |
| Background | `#f8f9fa` | `#212529` |

---

## Accessibility Considerations

### Contrast Requirements

Ensure text has sufficient contrast (WCAG AA = 4.5:1 ratio):

| Background | Use Text Color |
|------------|----------------|
| Dark (`#212529`) | White (`#ffffff`) |
| Light (`#f8f9fa`) | Dark (`#212529`) |
| Medium (`#868e96`) | White or Black based on darkness |

### Color Blindness

Don't rely solely on color to convey meaning:
- Add shapes or icons
- Use patterns (stroke-dasharray)
- Include text labels

```mermaid
flowchart LR
    A[✓ Success] --> B[⚠ Warning] --> C[✗ Error]
    style A fill:#40c057
    style B fill:#fab005
    style C fill:#fa5252
```

---

## Complete Customization Example

```mermaid
%%{init: {
    'theme': 'base',
    'themeVariables': {
        'primaryColor': '#4dabf7',
        'primaryTextColor': '#ffffff',
        'primaryBorderColor': '#1971c2',
        'lineColor': '#495057',
        'secondaryColor': '#e7f5ff',
        'tertiaryColor': '#d0ebff',
        'background': '#ffffff',
        'mainBkg': '#f8f9fa',
        'fontFamily': 'system-ui, -apple-system, sans-serif',
        'fontSize': '14px'
    }
}}%%
flowchart TD
    subgraph API[API Layer]
        A[Request] --> B{Validate}
    end
    subgraph Service[Service Layer]
        B -->|Valid| C[Process]
        B -->|Invalid| D[Reject]
    end
    subgraph Data[Data Layer]
        C --> E[(Database)]
    end

    style API fill:#e7f5ff,stroke:#1971c2
    style Service fill:#fff3bf,stroke:#fab005
    style Data fill:#d3f9d8,stroke:#2f9e44
```
