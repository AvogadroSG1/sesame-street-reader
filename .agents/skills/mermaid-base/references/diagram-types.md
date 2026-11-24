# Mermaid Diagram Types - Complete Reference

This reference covers all 18+ Mermaid diagram types with complete syntax documentation.

## Flowcharts

### Basic Syntax

```mermaid
flowchart TD
    A[Start] --> B[Process]
    B --> C{Decision}
    C -->|Yes| D[Action A]
    C -->|No| E[Action B]
    D --> F[End]
    E --> F
```

### Direction Options

| Code | Direction |
|------|-----------|
| `TD` or `TB` | Top to Bottom |
| `BT` | Bottom to Top |
| `LR` | Left to Right |
| `RL` | Right to Left |

### Node Shapes

```mermaid
flowchart LR
    A[Rectangle] --> B(Rounded)
    B --> C{Diamond}
    C --> D([Stadium])
    D --> E[[Subroutine]]
    E --> F[(Database)]
    F --> G((Circle))
    G --> H>Asymmetric]
    H --> I{{Hexagon}}
    I --> J[/Parallelogram/]
    J --> K[\Parallelogram Alt\]
    K --> L[/Trapezoid\]
    L --> M[\Trapezoid Alt/]
```

| Syntax | Shape |
|--------|-------|
| `[text]` | Rectangle |
| `(text)` | Rounded rectangle |
| `([text])` | Stadium |
| `[[text]]` | Subroutine |
| `[(text)]` | Cylinder/Database |
| `((text))` | Circle |
| `{text}` | Diamond/Rhombus |
| `{{text}}` | Hexagon |
| `>text]` | Asymmetric |
| `[/text/]` | Parallelogram |
| `[\text\]` | Parallelogram (alt) |
| `[/text\]` | Trapezoid |
| `[\text/]` | Trapezoid (alt) |

### Arrow Types

```mermaid
flowchart LR
    A --> B
    B --- C
    C -.-> D
    D ==> E
    E --text--> F
    F -.text.-> G
    G ==text==> H
```

| Syntax | Type |
|--------|------|
| `-->` | Arrow |
| `---` | Line (no arrow) |
| `-.->` | Dotted arrow |
| `==>` | Thick arrow |
| `--text-->` | Arrow with text |
| `-.text.->` | Dotted with text |
| `==text==>` | Thick with text |
| `--o` | Circle end |
| `--x` | Cross end |
| `o--o` | Both ends circle |
| `x--x` | Both ends cross |
| `<-->` | Bidirectional |

### Subgraphs

```mermaid
flowchart TB
    subgraph Group1[First Group]
        A --> B
    end
    subgraph Group2[Second Group]
        C --> D
    end
    B --> C
```

### Styling

```mermaid
flowchart LR
    A --> B --> C
    style A fill:#f9f,stroke:#333,stroke-width:2px
    style B fill:#bbf,stroke:#f66,stroke-width:2px
    classDef greenNode fill:#9f9,stroke:#333
    class C greenNode
```

---

## Sequence Diagrams

### Basic Syntax

```mermaid
sequenceDiagram
    participant A as Alice
    participant B as Bob
    A->>B: Hello Bob
    B-->>A: Hi Alice
```

### Message Types

| Syntax | Description |
|--------|-------------|
| `->` | Solid line |
| `-->` | Dashed line |
| `->>` | Solid line with arrowhead |
| `-->>` | Dashed line with arrowhead |
| `-x` | Solid line with cross |
| `--x` | Dashed line with cross |
| `-)` | Solid line with open arrow |
| `--)` | Dashed line with open arrow |

### Activations

```mermaid
sequenceDiagram
    Alice->>+John: Hello John
    John-->>-Alice: Great!
```

Or explicit:
```mermaid
sequenceDiagram
    Alice->>John: Hello John
    activate John
    John-->>Alice: Great!
    deactivate John
```

### Notes

```mermaid
sequenceDiagram
    participant A
    participant B
    Note left of A: Note on left
    Note right of B: Note on right
    Note over A,B: Note spanning both
```

### Loops and Alternatives

```mermaid
sequenceDiagram
    Alice->>Bob: Hello Bob
    loop Every minute
        Bob->>Alice: Ping
    end

    alt is available
        Bob->>Alice: Available
    else is busy
        Bob->>Alice: Busy
    end

    opt Extra response
        Bob->>Alice: Optional
    end

    par Parallel 1
        Alice->>John: Hello John
    and Parallel 2
        Alice->>Bob: Hello Bob
    end
```

### Breaks and Critical Sections

```mermaid
sequenceDiagram
    critical Establish connection
        Service->>DB: Connect
    option Network timeout
        Service->>Service: Retry
    option Auth failure
        Service->>Admin: Alert
    end

    break when result is invalid
        Service->>Client: Error
    end
```

---

## Class Diagrams

### Basic Syntax

```mermaid
classDiagram
    class Animal {
        +String name
        +int age
        +makeSound()
    }
```

### Visibility Modifiers

| Symbol | Meaning |
|--------|---------|
| `+` | Public |
| `-` | Private |
| `#` | Protected |
| `~` | Package/Internal |

### Relationships

```mermaid
classDiagram
    classA <|-- classB : Inheritance
    classC *-- classD : Composition
    classE o-- classF : Aggregation
    classG <-- classH : Association
    classI -- classJ : Link (solid)
    classK <.. classL : Dependency
    classM <|.. classN : Realization
    classO .. classP : Link (dashed)
```

| Syntax | Type |
|--------|------|
| `<\|--` | Inheritance |
| `*--` | Composition |
| `o--` | Aggregation |
| `<--` | Association |
| `--` | Solid Link |
| `<..` | Dependency |
| `<\|..` | Realization |
| `..` | Dashed Link |

### Cardinality

```mermaid
classDiagram
    Customer "1" --> "*" Order
    Order "1" --> "1..*" LineItem
```

### Generic Types

```mermaid
classDiagram
    class List~T~ {
        +add(T item)
        +get(int index) T
    }
```

---

## State Diagrams

### Basic Syntax

```mermaid
stateDiagram-v2
    [*] --> Still
    Still --> [*]
    Still --> Moving
    Moving --> Still
    Moving --> Crash
    Crash --> [*]
```

### Transitions with Labels

```mermaid
stateDiagram-v2
    [*] --> Idle
    Idle --> Processing: start()
    Processing --> Completed: finish()
    Processing --> Failed: error()
    Completed --> [*]
    Failed --> Idle: retry()
```

### Composite States

```mermaid
stateDiagram-v2
    [*] --> First
    state First {
        [*] --> second
        second --> Third
        Third --> [*]
    }
```

### Forks and Joins

```mermaid
stateDiagram-v2
    state fork_state <<fork>>
    [*] --> fork_state
    fork_state --> State2
    fork_state --> State3

    state join_state <<join>>
    State2 --> join_state
    State3 --> join_state
    join_state --> State4
    State4 --> [*]
```

### Choice (Conditional)

```mermaid
stateDiagram-v2
    state if_state <<choice>>
    [*] --> IsPositive
    IsPositive --> if_state
    if_state --> False: if n < 0
    if_state --> True: if n >= 0
```

### Notes

```mermaid
stateDiagram-v2
    [*] --> Active
    Active --> Inactive
    note right of Active : This is a note
    note left of Inactive
        This is a
        multiline note
    end note
```

---

## Entity Relationship Diagrams

### Basic Syntax

```mermaid
erDiagram
    CUSTOMER ||--o{ ORDER : places
    ORDER ||--|{ LINE-ITEM : contains
    PRODUCT ||--o{ LINE-ITEM : "is in"
```

### Cardinality Notation

| Left | Right | Meaning |
|------|-------|---------|
| `\|\|` | `\|\|` | Exactly one |
| `\|o` | `o\|` | Zero or one |
| `}o` | `o{` | Zero or more |
| `}\|` | `\|{` | One or more |

### Attributes

```mermaid
erDiagram
    CUSTOMER {
        int id PK
        string name
        string email UK
    }
    ORDER {
        int id PK
        int customer_id FK
        date created_at
        decimal total
    }
    CUSTOMER ||--o{ ORDER : places
```

Attribute types: `string`, `int`, `float`, `boolean`, `date`, `datetime`
Key markers: `PK` (Primary Key), `FK` (Foreign Key), `UK` (Unique Key)

---

## Gantt Charts

### Basic Syntax

```mermaid
gantt
    title Project Schedule
    dateFormat YYYY-MM-DD

    section Planning
    Requirements    :a1, 2025-01-01, 7d
    Design          :a2, after a1, 10d

    section Development
    Implementation  :b1, after a2, 21d
    Testing         :b2, after b1, 14d

    section Deployment
    Release         :milestone, m1, after b2, 0d
```

### Date Formats

| Format | Example |
|--------|---------|
| `YYYY-MM-DD` | 2025-01-15 |
| `DD-MM-YYYY` | 15-01-2025 |
| `DD/MM/YYYY` | 15/01/2025 |

### Task Syntax

```
Task name : [tags], [id], [start], [duration or end]
```

**Tags:**
- `crit` - Critical task (red)
- `active` - Currently active
- `done` - Completed
- `milestone` - Milestone marker

**Duration:**
- `7d` - 7 days
- `1w` - 1 week
- `after taskId` - After another task

### Exclusions

```mermaid
gantt
    excludes weekends
    excludes 2025-01-01
```

---

## Pie Charts

### Basic Syntax

```mermaid
pie showData
    title Distribution
    "Category A" : 42
    "Category B" : 30
    "Category C" : 28
```

Options:
- `showData` - Display values on chart

---

## Git Graphs

### Basic Syntax

```mermaid
gitGraph
    commit id: "Initial"
    commit id: "Feature A"
    branch develop
    checkout develop
    commit id: "Dev work"
    checkout main
    commit id: "Hotfix"
    checkout develop
    commit id: "More dev"
    checkout main
    merge develop id: "Merge develop"
```

### Commands

| Command | Description |
|---------|-------------|
| `commit` | Add a commit |
| `commit id: "msg"` | Commit with message |
| `branch name` | Create branch |
| `checkout name` | Switch to branch |
| `merge name` | Merge branch |
| `cherry-pick id: "msg"` | Cherry pick |

---

## Mindmaps

### Basic Syntax

```mermaid
mindmap
    root((Central Topic))
        Branch 1
            Sub-topic 1
            Sub-topic 2
        Branch 2
            Sub-topic 3
                Detail A
                Detail B
        Branch 3
```

### Node Shapes

```mermaid
mindmap
    root[Square Root]
        (Rounded)
        ((Circle))
        ))Cloud((
        {{Hexagon}}
```

---

## Timeline

### Basic Syntax

```mermaid
timeline
    title History of AI
    section 1950s
        1950 : Turing Test proposed
        1956 : AI term coined at Dartmouth
    section 1960s
        1966 : ELIZA chatbot created
    section 2020s
        2022 : ChatGPT released
        2023 : GPT-4 launched
```

---

## Quadrant Charts

```mermaid
quadrantChart
    title Prioritization Matrix
    x-axis Low Effort --> High Effort
    y-axis Low Impact --> High Impact
    quadrant-1 Do First
    quadrant-2 Schedule
    quadrant-3 Delegate
    quadrant-4 Eliminate
    Task A: [0.8, 0.9]
    Task B: [0.2, 0.8]
    Task C: [0.7, 0.3]
```

---

## Sankey Diagrams (Beta)

```mermaid
sankey-beta

Agricultural 'waste',Bio-conversion,124.729
Bio-conversion,Liquid,0.597
Bio-conversion,Solid,280.322
Electricity grid,Over generation / exports,104.453
```

---

## XY Charts (Beta)

### Line Chart

```mermaid
xychart-beta
    title "Sales Trend"
    x-axis [Jan, Feb, Mar, Apr, May]
    y-axis "Revenue ($K)" 0 --> 100
    line [30, 45, 60, 55, 80]
```

### Bar Chart

```mermaid
xychart-beta
    title "Monthly Sales"
    x-axis [Jan, Feb, Mar, Apr, May]
    y-axis "Units" 0 --> 500
    bar [150, 200, 180, 250, 300]
```

---

## Block Diagrams (Beta)

```mermaid
block-beta
    columns 3

    doc>"Document"]:3
    space down1<[" "]>(down) space

    block:e:3
        l["Left"]
        m("Middle")
        r["Right"]
    end
```

---

## Architecture Diagrams (Beta)

```mermaid
architecture-beta
    group api(cloud)[API]
    group db(database)[Database]

    service web(server)[Web Server] in api
    service cache(disk)[Cache] in api
    service postgres(database)[PostgreSQL] in db

    web:R --> L:cache
    web:B --> T:postgres
```

---

## C4 Diagrams

### C4 Context

```mermaid
C4Context
    title System Context

    Person(user, "User", "End user of the system")
    System(system, "System", "The system being described")
    System_Ext(ext, "External System", "External dependency")

    Rel(user, system, "Uses")
    Rel(system, ext, "Calls")
```

### C4 Container

```mermaid
C4Container
    title Container Diagram

    Container(web, "Web App", "React", "Frontend")
    Container(api, "API", "Node.js", "Backend")
    ContainerDb(db, "Database", "PostgreSQL", "Data storage")

    Rel(web, api, "Calls", "HTTPS")
    Rel(api, db, "Reads/Writes", "SQL")
```

### C4 Component

```mermaid
C4Component
    title Component Diagram

    Component(ctrl, "Controller", "Handles requests")
    Component(svc, "Service", "Business logic")
    Component(repo, "Repository", "Data access")

    Rel(ctrl, svc, "Uses")
    Rel(svc, repo, "Uses")
```

---

## Requirement Diagrams

```mermaid
requirementDiagram

    requirement test_req {
        id: 1
        text: The system shall test
        risk: high
        verifymethod: test
    }

    functionalRequirement test_req2 {
        id: 1.1
        text: The system shall do X
        risk: medium
        verifymethod: analysis
    }

    element test_entity {
        type: simulation
    }

    test_req - traces -> test_req2
    test_req - contains -> test_entity
```

### Relationship Types

- `contains` - Containment
- `copies` - Copy relationship
- `derives` - Derivation
- `satisfies` - Satisfaction
- `verifies` - Verification
- `refines` - Refinement
- `traces` - Traceability
