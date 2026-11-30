Feature: Diagrammable Prose Density
  Diagrammable Prose Density measures how densely prose packs non-linear
  Control-Flow Branching & Loops, State Transitions, and Directed Entity
  Interactions into linear prose, with flat-Section diagram attenuation
  (0.5x when a Section contains at least one diagram) and strict ADR 0002
  spacy && gliner capability degradation.

  # Hand-derived expected values (spec §3.1–§3.3):
  # Sentence 1 (13 words): "If the request fails, retry up to three times; otherwise, redirect to login."
  #   - "If ... fails" (advcl conditional): 1 unit, weight 1.0
  #   - "retry" (retry/loop cue):           1 unit, weight 1.5
  #   - "otherwise" (fallback branch):      1 unit, weight 1.0
  #   Subtotal: 3 CF units, raw_score = 3.5
  # Sentence 2 (7 words): "When orders arrive, dispatch jobs in parallel."
  #   - "When ... arrive" (advcl cond):     1 unit, weight 1.0
  #   - "in parallel" (parallel fork cue):  1 unit, weight 1.5
  #   Subtotal: 2 CF units, raw_score = 2.5
  # Block total: 20 words, 5 CF units (passes >= 2 gate), raw_score = 6.0,
  #   score = 6.0 (0 diagrams), value = (6.0 / 20) * 100 = 30.0.
  Scenario: Branching control flow scores exact weighted density and identifies worst offenders
    Given the sidecar is installed
    And a file "flow.md" containing:
      """
      # Retry & Failover Flow

      If the request fails, retry up to three times; otherwise, redirect to login. When orders arrive, dispatch jobs in parallel.
      """
    When I run "cogload --json flow.md"
    Then the exit code is 0
    And the JSON at "document.diagrammable_prose.status" is "ok"
    And the JSON at "document.diagrammable_prose.control_flow_units" is 5
    And the JSON at "document.diagrammable_prose.state_transition_units" is 0
    And the JSON at "document.diagrammable_prose.entity_interaction_units" is 0
    And the JSON at "document.diagrammable_prose.raw_score" is 6
    And the JSON at "document.diagrammable_prose.score" is 6
    And the JSON at "document.diagrammable_prose.value" is 30
    And the JSON at "document.diagrammable_prose.diagrams" is 0
    And the JSON at "document.diagrammable_prose.diagram_free_sections" is 1
    And the JSON at "document.diagrammable_prose.densest_section.title" is "Retry & Failover Flow"
    And the JSON at "document.diagrammable_prose.densest_block.line" is 3
    And the JSON at "sections.0.diagrammable_prose.status" is "ok"
    And the JSON at "sections.0.diagrammable_prose.value" is 30
    And the JSON at "blocks.0.diagrammable_prose.status" is "ok"
    And the JSON at "blocks.0.diagrammable_prose.value" is 30

  # Hand-derived per section (13 words each, 3 CF units, raw_score = 3.5):
  #   Section 0 (Mermaid, 1 diagram):  score = 1.75, value = (1.75/13)*100 = 13.46
  #   Section 1 (no diagram, 0):       score = 3.50, value = (3.50/13)*100 = 26.92
  #   Section 2 (badge trap, 0):       score = 3.50, value = (3.50/13)*100 = 26.92
  #   Document: raw_score = 10.5, score = 8.75, diagrams = 1, diagram_free_sections = 2
  Scenario: Existing diagram attenuates only its own flat section by 0.5x while badge traps stay 1.0x
    Given the sidecar is installed
    And a file "attenuation.md" containing:
      """
      # With Mermaid

      If the request fails, retry up to three times; otherwise, redirect to login.

      ```mermaid
      flowchart LR
        A --> B
      ```

      # Without Diagram

      If the request fails, retry up to three times; otherwise, redirect to login.

      # With Badge Trap

      ![CI](https://img.shields.io/badge/ci-passing-brightgreen)

      If the request fails, retry up to three times; otherwise, redirect to login.
      """
    When I run "cogload --json attenuation.md"
    Then the exit code is 0
    And the JSON at "document.diagrammable_prose.status" is "ok"
    And the JSON at "document.diagrammable_prose.raw_score" is 10.5
    And the JSON at "document.diagrammable_prose.score" is 8.75
    And the JSON at "document.diagrammable_prose.diagrams" is 1
    And the JSON at "document.diagrammable_prose.diagram_free_sections" is 2
    And the JSON at "sections.0.diagrammable_prose.diagrams" is 1
    And the JSON at "sections.0.diagrammable_prose.raw_score" is 3.5
    And the JSON at "sections.0.diagrammable_prose.score" is 1.75
    And the JSON at "sections.0.diagrammable_prose.value" is about 13.46
    And the JSON at "sections.1.diagrammable_prose.diagrams" is 0
    And the JSON at "sections.1.diagrammable_prose.raw_score" is 3.5
    And the JSON at "sections.1.diagrammable_prose.score" is 3.5
    And the JSON at "sections.1.diagrammable_prose.value" is about 26.92
    And the JSON at "sections.2.diagrammable_prose.diagrams" is 0
    And the JSON at "sections.2.diagrammable_prose.raw_score" is 3.5
    And the JSON at "sections.2.diagrammable_prose.score" is 3.5
    And the JSON at "sections.2.diagrammable_prose.value" is about 26.92

  Scenario: Flat stateless attribute rules and isolated single shallow if clauses score zero
    Given the sidecar is installed
    And a file "disjoint.md" containing:
      """
      # Plan Quotas

      If tier is Free, limit is 100. If tier is Pro, limit is 1000. If tier is Enterprise, limit is 10000.

      # JSON Flag

      If you pass `--json`, the output is formatted as JSON.
      """
    When I run "cogload --json disjoint.md"
    Then the exit code is 0
    And the JSON at "document.diagrammable_prose.status" is "ok"
    And the JSON at "document.diagrammable_prose.score" is 0
    And the JSON at "document.diagrammable_prose.value" is 0
    And the JSON at "document.diagrammable_prose.densest_block" does not exist
    And the JSON at "document.diagrammable_prose.densest_section" does not exist

  Scenario: CLI table output shows Diagrammable Prose Density row and section column
    Given the sidecar is installed
    And a file "table.md" containing:
      """
      # Retry Policy

      If the request fails, retry up to three times; otherwise, redirect to login.
      """
    When I run "cogload table.md"
    Then the exit code is 0
    And stdout contains "Diagrammable Prose Density"
    And stdout contains "CF: 3, ST: 0, EI: 0; 0 diagrams; 1 diagram-free section"
    And stdout contains "DIAGRAMMABLE"

  Scenario: Missing GLiNER marks Diagrammable Prose Density unavailable while spaCy metrics run
    Given the sidecar is installed
    And the environment variable "SESAME_MODEL_CACHE" is ""
    And the environment variable "HF_HOME" is "/nonexistent/hf-cache"
    And the environment variable "HF_HUB_CACHE" is "/nonexistent/hf-cache"
    And the environment variable "HUGGINGFACE_HUB_CACHE" is "/nonexistent/hf-cache"
    And a file "flow.md" containing:
      """
      # Retry Policy

      If the request fails, retry up to three times; otherwise, redirect to login.
      """
    When I run "cogload --json flow.md"
    Then the exit code is 0
    And the JSON at "document.mean_t_unit_length.status" is "ok"
    And the JSON at "document.diagrammable_prose.status" is "unavailable"
    And the JSON at "document.diagrammable_prose.value" does not exist
    And the JSON at "sections.0.diagrammable_prose.status" is "unavailable"
    And the JSON at "blocks.0.diagrammable_prose.status" is "unavailable"

  Scenario: Without the sidecar Diagrammable Prose Density is unavailable while pure-Go metrics run
    Given a file "flow.md" containing:
      """
      # Retry Policy

      If the request fails, retry up to three times; otherwise, redirect to login.
      """
    When I run "cogload --json flow.md"
    Then the exit code is 0
    And the JSON at "document.words" is 13
    And the JSON at "document.diagrammable_prose.status" is "unavailable"
    And the JSON at "document.diagrammable_prose.value" does not exist

  # Hand-derived expected values (spec §3.1):
  #   - "transitions from `CLOSED` to `OPEN`"    -> 1 from-to (1.5)
  #   - "moves from `OPEN` to `HALF_OPEN`"       -> 1 from-to (1.5)
  #   - "returns from `HALF_OPEN` to `CLOSED`"   -> 1 from-to (1.5)
  #   - cyclic state return (`CLOSED` re-entered) -> 1 cyclic bonus (+1.0)
  #   Total: 4 ST units, 0 CF units, raw_score = 5.5, score = 5.5 (0 diagrams).
  Scenario: Cyclic state machine scores from-to transitions and cyclic return bonus
    Given the sidecar is installed
    And a file "state_machine.md" containing:
      """
      # Circuit Breaker Lifecycle

      The breaker transitions from `CLOSED` to `OPEN`. After cooldown, it moves from `OPEN` to `HALF_OPEN`. After probing, it returns from `HALF_OPEN` to `CLOSED`.
      """
    When I run "cogload --json state_machine.md"
    Then the exit code is 0
    And the JSON at "document.diagrammable_prose.status" is "ok"
    And the JSON at "document.diagrammable_prose.state_transition_units" is 4
    And the JSON at "document.diagrammable_prose.control_flow_units" is 0
    And the JSON at "document.diagrammable_prose.raw_score" is 5.5
    And the JSON at "document.diagrammable_prose.score" is 5.5

  Scenario: Numeric ranges from X to Y are excluded from State Transitions
    Given the sidecar is installed
    And a file "numeric.md" containing:
      """
      # Scaling Limits

      Latency dropped from 10ms to 200ms while replicas scaled from 3 to 5 instances.
      """
    When I run "cogload --json numeric.md"
    Then the exit code is 0
    And the JSON at "document.diagrammable_prose.status" is "ok"
    And the JSON at "document.diagrammable_prose.state_transition_units" is 0
    And the JSON at "document.diagrammable_prose.score" is 0

  Scenario: Linear UI instructions with enter/reset/move/exit do not trigger State Transitions
    Given the sidecar is installed
    And a file "ui_steps.md" containing:
      """
      # Account Recovery

      - Open the login page and enter your password.
      - If you forgot it, reset your token from the settings menu.
      - Move the backup key into your vault and exit the wizard.
      """
    When I run "cogload --json ui_steps.md"
    Then the exit code is 0
    And the JSON at "document.diagrammable_prose.status" is "ok"
    And the JSON at "document.diagrammable_prose.state_transition_units" is 0
    And the JSON at "document.diagrammable_prose.score" is 0

  # Hand-derived expected values (spec §3.1):
  #   - "While the release is in `CANARY`"   -> 1 EARS state guard (1.0)
  #   - "promotes from `CANARY` to `ACTIVE`" -> 1 from-to (1.5)
  #   - "If errors spike, abort."            -> 1 CF cond (1.0)
  #   Total: CF = 1, ST = 2 (total 3, passes compounding gate), raw_score = 3.5.
  Scenario: EARS state guard combines with from-to transition and control flow
    Given the sidecar is installed
    And a file "ears_state.md" containing:
      """
      # Rollout Guard

      While the release is in `CANARY`, the controller promotes from `CANARY` to `ACTIVE`. If errors spike, abort.
      """
    When I run "cogload --json ears_state.md"
    Then the exit code is 0
    And the JSON at "document.diagrammable_prose.status" is "ok"
    And the JSON at "document.diagrammable_prose.state_transition_units" is 2
    And the JSON at "document.diagrammable_prose.control_flow_units" is 1
    And the JSON at "document.diagrammable_prose.raw_score" is 3.5
    And the JSON at "document.diagrammable_prose.score" is 3.5

  # Hand-derived expected values (spec §3.1):
  #   - "Web Client sends the payload to API Gateway."     -> 1 edge (1.5)
  #   - "API Gateway forwards the request to Auth Service." -> 1 edge (1.5)
  #   - O->S relay handoff (API Gateway -> API Gateway)    -> 1 relay (+1.5)
  #   - Linear chain A->B->C has no fan-in/fan-out node (degree < 2), so no fan bonus.
  #   Total: 3 EI units, 0 CF, 0 ST, raw_score = 4.5, score = 4.5.
  Scenario: Multi-actor handoff scores directed edges and relay hop while bare entity listing scores zero
    Given the sidecar is installed
    And a user config file "vocabulary/services.toml" containing:
      """
      [entities]
      "Web Client" = []
      "API Gateway" = []
      "Auth Service" = []
      """
    And a file "handoff.md" containing:
      """
      # Request Handoff

      Web Client sends the payload to API Gateway. API Gateway forwards the request to Auth Service.

      # Technology Stack

      Our stack uses Web Client, API Gateway, and Auth Service.
      """
    When I run "cogload --json handoff.md"
    Then the exit code is 0
    And the JSON at "document.diagrammable_prose.status" is "ok"
    And the JSON at "sections.0.diagrammable_prose.entity_interaction_units" is 3
    And the JSON at "sections.0.diagrammable_prose.control_flow_units" is 0
    And the JSON at "sections.0.diagrammable_prose.state_transition_units" is 0
    And the JSON at "sections.0.diagrammable_prose.raw_score" is 4.5
    And the JSON at "sections.0.diagrammable_prose.score" is 4.5
    And the JSON at "sections.1.diagrammable_prose.entity_interaction_units" is 0
    And the JSON at "sections.1.diagrammable_prose.score" is 0

  # Hand-derived expected values (spec §3.1–§3.2):
  #   Section 0 (Hybrid past-tense postmortem):
  #     - "When errors spiked"                            -> 1 CF cond (1.0)
  #     - "API Gateway routed traffic to Auth Service"    -> 1 EI edge (1.5)
  #     - "transitioned from `CLOSED` to `OPEN`"          -> 1 ST from-to (1.5)
  #     Cross-axis gate: 3 distinct axes >= 2, total 3 >= 3 -> PASSES!
  #     Total: CF=1, ST=1, EI=1, raw_score = 4.0, score = 4.0.
  #   Section 1 (Isolated shallow pair: 1 CF + 1 EI = 2 < 3) -> GATED OUT (score = 0).
  Scenario: Hybrid past-tense postmortem activates via 3-axis compounding while isolated shallow pair scores zero
    Given the sidecar is installed
    And a user config file "vocabulary/services.toml" containing:
      """
      [entities]
      "API Gateway" = []
      "Auth Service" = []
      """
    And a file "hybrid.md" containing:
      """
      # Incident Postmortem

      When errors spiked, API Gateway routed traffic to Auth Service and transitioned from `CLOSED` to `OPEN`.

      # Isolated Single Pair

      If you pass `--json`, API Gateway calls Auth Service.
      """
    When I run "cogload --json hybrid.md"
    Then the exit code is 0
    And the JSON at "document.diagrammable_prose.status" is "ok"
    And the JSON at "sections.0.diagrammable_prose.control_flow_units" is 1
    And the JSON at "sections.0.diagrammable_prose.state_transition_units" is 1
    And the JSON at "sections.0.diagrammable_prose.entity_interaction_units" is 1
    And the JSON at "sections.0.diagrammable_prose.raw_score" is 4
    And the JSON at "sections.0.diagrammable_prose.score" is 4
    And the JSON at "sections.1.diagrammable_prose.raw_score" is 0
    And the JSON at "sections.1.diagrammable_prose.score" is 0

  # Hand-derived expected values (spec §3.1, using only spec-listed verbs):
  #   - "The User sends credentials to Web App." -> edge User->Web App (1.5), role actor (from GLiNER label)
  #   - "Web App notifies the User."             -> edge Web App->User (1.5), relay Web App (+1.5), role system (turn 1)
  #   - "The User calls Web App again."          -> duplicate edge (0), relay User (+1.5), role actor (turn 2 -> +1.0 alternation bonus)
  #   Total: 2 distinct edges (3.0) + 2 relay hops (3.0) + 1 actor<->system alternation beyond first (1.0) = 5 EI units, raw_score = 7.0.
  Scenario: Human actor and system turn alternation awards alternation bonus
    Given the sidecar is installed
    And a user config file "vocabulary/services.toml" containing:
      """
      [entities]
      "User" = []
      "Web App" = []
      """
    And a file "actor_system.md" containing:
      """
      # Interactive Sign-In

      The User sends credentials to Web App. Web App notifies the User. The User calls Web App again.
      """
    When I run "cogload --json actor_system.md"
    Then the exit code is 0
    And the JSON at "document.diagrammable_prose.status" is "ok"
    And the JSON at "sections.0.diagrammable_prose.entity_interaction_units" is 5
    And the JSON at "sections.0.diagrammable_prose.raw_score" is 7
    And the JSON at "sections.0.diagrammable_prose.score" is 7

  Scenario: Ordinary how-to prose stays zero while multi-actor handoff activates without a Vocabulary Set
    Given the sidecar is installed
    And a file "ordinary.md" containing:
      """
      # Retry Single Loop

      The client retries with exponential backoff until the server responds.

      # Flag Default

      If you pass `--json`, the output is JSON; otherwise it defaults to text.

      # Merge Policy

      Do not merge until CI passes. Keep the branch open until the reviewer approves.

      # Branch Switching

      Switch to `main` and pull the latest changes. Then change to `docs` and run the build.

      # Cloud Migration

      We moved the service from Heroku to AWS. Then we changed the database from MySQL to Postgres.

      # Linear Temporal Sequence

      When the build finishes, the artifacts are uploaded. When the upload completes, a notification is sent.

      # Checkout Flow

      The Browser sends the request to the API Gateway. The API Gateway forwards it to the Order Service. The Order Service writes the order to Postgres.
      """
    When I run "cogload --json ordinary.md"
    Then the exit code is 0
    And the JSON at "sections.0.diagrammable_prose.score" is 0
    And the JSON at "sections.1.diagrammable_prose.score" is 0
    And the JSON at "sections.2.diagrammable_prose.score" is 0
    And the JSON at "sections.3.diagrammable_prose.score" is 0
    And the JSON at "sections.4.diagrammable_prose.score" is 0
    And the JSON at "sections.5.diagrammable_prose.score" is 0
    And the JSON at "sections.6.diagrammable_prose.entity_interaction_units" is 3
    And the JSON at "sections.6.diagrammable_prose.raw_score" is 4.5
