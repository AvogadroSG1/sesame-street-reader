# Common Mermaid Diagram Patterns

This reference provides reusable patterns for common diagram scenarios.

## Decision Trees

### Simple Yes/No Decision

```mermaid
flowchart TD
    A[Start] --> B{Condition?}
    B -->|Yes| C[Action A]
    B -->|No| D[Action B]
    C --> E[End]
    D --> E
```

### Multi-Level Decision Tree

```mermaid
flowchart TD
    A[Evaluate Request] --> B{Valid Input?}
    B -->|No| C[Return Error]
    B -->|Yes| D{Authorized?}
    D -->|No| E[Return 403]
    D -->|Yes| F{Has Quota?}
    F -->|No| G[Return 429]
    F -->|Yes| H[Process Request]
    H --> I[Return Result]
```

### Decision with Multiple Outcomes

```mermaid
flowchart TD
    A[Order Status] --> B{Payment Status}
    B -->|Pending| C[Wait for Payment]
    B -->|Confirmed| D{Stock Check}
    B -->|Failed| E[Cancel Order]
    D -->|Available| F[Ship Order]
    D -->|Backorder| G[Wait for Stock]
    D -->|Discontinued| H[Refund & Cancel]
```

---

## API Flow Patterns

### REST API Request/Response

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API Gateway
    participant S as Service
    participant D as Database

    C->>A: HTTP Request
    A->>A: Validate Token
    A->>S: Forward Request
    S->>D: Query Data
    D-->>S: Return Data
    S-->>A: Response
    A-->>C: HTTP Response
```

### API with Error Handling

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API
    participant S as Service

    C->>A: POST /users
    A->>A: Validate Input

    alt Validation Failed
        A-->>C: 400 Bad Request
    else Validation Passed
        A->>S: Create User
        alt Creation Failed
            S-->>A: Error
            A-->>C: 500 Server Error
        else Creation Success
            S-->>A: User Created
            A-->>C: 201 Created
        end
    end
```

### Webhook Flow

```mermaid
sequenceDiagram
    participant E as External Service
    participant W as Webhook Endpoint
    participant Q as Queue
    participant P as Processor

    E->>W: POST /webhook
    W->>W: Verify Signature
    W->>Q: Queue Event
    W-->>E: 200 OK

    Note over Q,P: Async Processing
    Q->>P: Dequeue Event
    P->>P: Process Event
    P-->>Q: Acknowledge
```

---

## Authentication Flows

### OAuth 2.0 Authorization Code Flow

```mermaid
sequenceDiagram
    participant U as User
    participant C as Client App
    participant A as Auth Server
    participant R as Resource Server

    U->>C: Click Login
    C->>A: Redirect to /authorize
    A->>U: Show Login Form
    U->>A: Enter Credentials
    A->>C: Redirect with Code
    C->>A: Exchange Code for Token
    A-->>C: Access Token
    C->>R: Request with Token
    R-->>C: Protected Resource
    C-->>U: Display Data
```

### JWT Authentication

```mermaid
sequenceDiagram
    participant C as Client
    participant A as Auth Service
    participant API as API

    C->>A: POST /login (credentials)
    A->>A: Validate Credentials
    A-->>C: JWT Token

    Note over C,API: Subsequent Requests
    C->>API: Request + Bearer Token
    API->>API: Verify JWT
    API-->>C: Response
```

---

## Database Schema Patterns

### E-commerce Schema

```mermaid
erDiagram
    CUSTOMER ||--o{ ORDER : places
    CUSTOMER {
        int id PK
        string email UK
        string name
        datetime created_at
    }

    ORDER ||--|{ ORDER_ITEM : contains
    ORDER {
        int id PK
        int customer_id FK
        datetime order_date
        string status
        decimal total
    }

    PRODUCT ||--o{ ORDER_ITEM : "included in"
    PRODUCT {
        int id PK
        string name
        decimal price
        int stock_qty
    }

    ORDER_ITEM {
        int id PK
        int order_id FK
        int product_id FK
        int quantity
        decimal unit_price
    }
```

### User Management Schema

```mermaid
erDiagram
    USER ||--o{ USER_ROLE : has
    USER {
        int id PK
        string email UK
        string password_hash
        boolean is_active
        datetime last_login
    }

    ROLE ||--o{ USER_ROLE : assigned
    ROLE {
        int id PK
        string name UK
        string description
    }

    USER_ROLE {
        int user_id FK
        int role_id FK
    }

    ROLE ||--o{ ROLE_PERMISSION : includes
    PERMISSION ||--o{ ROLE_PERMISSION : granted
    PERMISSION {
        int id PK
        string name UK
        string resource
        string action
    }

    ROLE_PERMISSION {
        int role_id FK
        int permission_id FK
    }
```

---

## State Machine Patterns

### Order Lifecycle

```mermaid
stateDiagram-v2
    [*] --> Created: New Order

    Created --> PaymentPending: Submit
    PaymentPending --> PaymentFailed: Payment Error
    PaymentPending --> Confirmed: Payment Success

    PaymentFailed --> PaymentPending: Retry
    PaymentFailed --> Cancelled: Abandon

    Confirmed --> Processing: Begin Fulfillment
    Processing --> Shipped: Ship
    Shipped --> Delivered: Confirm Delivery

    Delivered --> [*]
    Cancelled --> [*]

    note right of Processing
        Inventory reserved
        Picking in progress
    end note
```

### User Account States

```mermaid
stateDiagram-v2
    [*] --> Pending: Registration

    Pending --> Active: Verify Email
    Pending --> Expired: Timeout

    Active --> Suspended: Policy Violation
    Active --> Deactivated: User Request

    Suspended --> Active: Appeal Approved
    Suspended --> Banned: Severe Violation

    Deactivated --> Active: Reactivation

    Banned --> [*]
    Expired --> [*]
```

### Approval Workflow

```mermaid
stateDiagram-v2
    [*] --> Draft

    Draft --> Submitted: Submit for Review

    state Review {
        [*] --> Level1
        Level1 --> Level2: Approve
        Level1 --> Rejected: Reject
        Level2 --> Approved: Approve
        Level2 --> Rejected: Reject
    }

    Submitted --> Review
    Review --> Draft: Needs Changes
    Review --> Published: Approved

    Published --> [*]
```

---

## CI/CD Pipeline Patterns

### Basic Pipeline

```mermaid
flowchart LR
    A[Code Push] --> B[Build]
    B --> C[Test]
    C --> D{Tests Pass?}
    D -->|Yes| E[Deploy to Staging]
    D -->|No| F[Notify Developer]
    E --> G[Integration Tests]
    G --> H{Pass?}
    H -->|Yes| I[Deploy to Production]
    H -->|No| F
```

### Multi-Environment Pipeline

```mermaid
flowchart TD
    subgraph Build["Build Stage"]
        A[Source] --> B[Compile]
        B --> C[Unit Tests]
        C --> D[Build Artifacts]
    end

    subgraph Dev["Development"]
        E[Deploy Dev]
        E --> F[Smoke Tests]
    end

    subgraph Staging["Staging"]
        G[Deploy Staging]
        G --> H[Integration Tests]
        H --> I[Performance Tests]
    end

    subgraph Prod["Production"]
        J[Deploy Blue]
        J --> K[Canary Test]
        K --> L[Full Rollout]
    end

    D --> E
    F --> G
    I --> J
```

### Deployment with Rollback

```mermaid
flowchart TD
    A[New Version] --> B[Create Backup]
    B --> C[Deploy]
    C --> D{Health Check}
    D -->|Pass| E[Route Traffic]
    D -->|Fail| F[Rollback]
    E --> G{Monitoring OK?}
    G -->|Yes| H[Complete]
    G -->|No| F
    F --> I[Restore Backup]
    I --> J[Alert Team]
```

---

## Microservices Architecture

### Service Communication

```mermaid
flowchart TD
    subgraph Frontend
        A[Web App]
        B[Mobile App]
    end

    subgraph Gateway
        C[API Gateway]
    end

    subgraph Services
        D[User Service]
        E[Order Service]
        F[Product Service]
        G[Payment Service]
    end

    subgraph Data
        H[(User DB)]
        I[(Order DB)]
        J[(Product DB)]
    end

    A --> C
    B --> C
    C --> D
    C --> E
    C --> F
    E --> G
    D --> H
    E --> I
    F --> J
```

### Event-Driven Architecture

```mermaid
flowchart LR
    subgraph Producers
        A[Order Service]
        B[Inventory Service]
    end

    subgraph Messaging
        C[Message Broker]
    end

    subgraph Consumers
        D[Notification Service]
        E[Analytics Service]
        F[Shipping Service]
    end

    A -->|OrderCreated| C
    A -->|OrderCancelled| C
    B -->|StockUpdated| C

    C -->|OrderCreated| D
    C -->|OrderCreated| E
    C -->|OrderCreated| F
    C -->|StockUpdated| E
```

---

## User Journey Patterns

### E-commerce Checkout

```mermaid
flowchart LR
    A[Browse Products] --> B[Add to Cart]
    B --> C[View Cart]
    C --> D{Logged In?}
    D -->|No| E[Login/Register]
    E --> F
    D -->|Yes| F[Enter Shipping]
    F --> G[Select Payment]
    G --> H[Review Order]
    H --> I[Place Order]
    I --> J[Confirmation]
```

### User Onboarding

```mermaid
flowchart TD
    A[Sign Up] --> B[Verify Email]
    B --> C[Complete Profile]
    C --> D[Choose Plan]
    D --> E{Free or Paid?}
    E -->|Free| F[Tutorial]
    E -->|Paid| G[Payment]
    G --> F
    F --> H[First Action]
    H --> I[Dashboard]
```

---

## Project Management

### Sprint Flow

```mermaid
flowchart LR
    A[Backlog] --> B[Sprint Planning]
    B --> C[Sprint Backlog]
    C --> D[Development]
    D --> E[Daily Standup]
    E --> D
    D --> F[Sprint Review]
    F --> G[Sprint Retrospective]
    G --> B
    F --> H[Done]
```

### Agile Board States

```mermaid
stateDiagram-v2
    [*] --> Backlog
    Backlog --> ToDo: Sprint Planning
    ToDo --> InProgress: Start Work
    InProgress --> Review: Submit PR
    Review --> InProgress: Changes Requested
    Review --> Testing: Approved
    Testing --> InProgress: Bug Found
    Testing --> Done: Verified
    Done --> [*]
```

---

## Gantt Chart Patterns

### Project Timeline

```mermaid
gantt
    title Product Launch Timeline
    dateFormat YYYY-MM-DD

    section Planning
    Requirements       :done, req, 2025-01-01, 14d
    Design            :done, des, after req, 21d

    section Development
    Backend           :active, back, after des, 42d
    Frontend          :active, front, after des, 35d
    Integration       :int, after back, 14d

    section Testing
    QA Testing        :qa, after int, 21d
    UAT               :uat, after qa, 14d

    section Launch
    Deployment        :dep, after uat, 7d
    Go Live           :milestone, live, after dep, 0d
```

### Sprint Planning

```mermaid
gantt
    title Sprint 23 - Jan 6-19, 2025
    dateFormat YYYY-MM-DD

    section User Stories
    US-101 Login Feature    :us101, 2025-01-06, 3d
    US-102 Dashboard        :us102, after us101, 4d
    US-103 Notifications    :us103, 2025-01-08, 5d

    section Tech Debt
    TD-55 Refactor Auth     :crit, td55, 2025-01-13, 3d

    section Milestones
    Sprint Demo             :milestone, demo, 2025-01-17, 0d
    Sprint End              :milestone, end, 2025-01-19, 0d
```

---

## Class Diagram Patterns

### Repository Pattern

```mermaid
classDiagram
    class IRepository~T~ {
        <<interface>>
        +GetById(id) T
        +GetAll() List~T~
        +Add(entity T)
        +Update(entity T)
        +Delete(id)
    }

    class Repository~T~ {
        -DbContext context
        +GetById(id) T
        +GetAll() List~T~
        +Add(entity T)
        +Update(entity T)
        +Delete(id)
    }

    class UserRepository {
        +GetByEmail(email) User
        +GetActive() List~User~
    }

    IRepository~T~ <|.. Repository~T~
    Repository~T~ <|-- UserRepository
```

### Service Layer Pattern

```mermaid
classDiagram
    class Controller {
        -IService service
        +HandleRequest() Response
    }

    class IService {
        <<interface>>
        +Execute() Result
    }

    class Service {
        -IRepository repo
        -IValidator validator
        +Execute() Result
    }

    class IRepository {
        <<interface>>
        +GetData() Data
    }

    Controller --> IService
    IService <|.. Service
    Service --> IRepository
```

---

## Tips for Creating Patterns

### 1. Start Simple
Begin with the core flow, then add error handling and edge cases.

### 2. Use Subgraphs
Group related nodes to improve readability.

### 3. Consistent Naming
Use clear, descriptive names for nodes (not just A, B, C).

### 4. Direction Matters
- LR (left-right) for processes and timelines
- TD (top-down) for hierarchies and decision trees

### 5. Color Semantically
Use consistent colors for status (green=success, red=error, etc.).
