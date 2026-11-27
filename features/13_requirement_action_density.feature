Feature: Requirement / Action Density per Sentence
  Requirement / Action Density counts distinct Action Units per Sentence using
  the en_core_web_trf Sidecar: imperatives, obligation modals, obligation
  predicates, active finite and coordinated verbs, and action complements.
  Bare copular and existential descriptions score 0 unless governed by an
  obligation modal or obligation predicate. Immutable Terms stay unsplit.

  Background:
    Given a file "doc.md" containing:
      """
      # Alpha

      The router is a Go binary. There are three regions.

      The handler must be idempotent. Tokens are required to expire.

      # Beta

      Validate the input, persist the event, and emit a metric.

      The service must verify signatures and emit alerts.
      """

  Scenario: The Document, Sections, Prose Blocks, and Sentences are measured
    Given the sidecar is installed
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.requirement_action_density.status" is "ok"
    And the JSON at "document.requirement_action_density.total" is 7
    And the JSON at "document.requirement_action_density.value" is about 1.17
    And the JSON at "sections.0.requirement_action_density.total" is 2
    And the JSON at "sections.0.requirement_action_density.value" is 0.5
    And the JSON at "sections.1.requirement_action_density.total" is 5
    And the JSON at "sections.1.requirement_action_density.value" is 2.5
    And the JSON at "blocks.0.requirement_action_density.mean" is 0
    And the JSON at "blocks.0.requirement_action_density.max" is 0
    And the JSON at "blocks.0.sentences.0.action_units" is 0
    And the JSON at "blocks.0.sentences.1.action_units" is 0
    And the JSON at "blocks.1.sentences.0.action_units" is 1
    And the JSON at "blocks.1.sentences.1.action_units" is 1
    And the JSON at "blocks.2.requirement_action_density.mean" is 3
    And the JSON at "blocks.2.requirement_action_density.max" is 3
    And the JSON at "blocks.2.sentences.0.action_units" is 3

  Scenario: The Sentence with the most Action Units is pointed out and first wins a tie
    Given the sidecar is installed
    When I run "cogload --json doc.md"
    Then the JSON at "document.requirement_action_density.densest.action_units" is 3
    And the JSON at "document.requirement_action_density.densest.line" is 9
    And the JSON at "document.requirement_action_density.densest.text" is "Validate the input, persist the event, and emit…"

  Scenario: First Sentence in document order wins a tie
    Given the sidecar is installed
    And a file "tie.md" containing:
      """
      Restart the worker and clear the cache.

      Check the queue and drain the buffer.
      """
    When I run "cogload --json tie.md"
    Then the exit code is 0
    And the JSON at "document.requirement_action_density.densest.action_units" is 2
    And the JSON at "document.requirement_action_density.densest.line" is 1
    And the JSON at "document.requirement_action_density.densest.text" is "Restart the worker and clear the cache."

  Scenario: Unguarded coordinated verbs count separately before Immutable Term protection
    Given the sidecar is installed
    And a file "imm_unguarded.md" containing:
      """
      We must build and deploy releases daily.
      """
    When I run "cogload --json imm_unguarded.md"
    Then the exit code is 0
    And the JSON at "blocks.0.sentences.0.action_units" is 2
    And the JSON at "document.requirement_action_density.total" is 2
    And the JSON at "document.requirement_action_density.value" is 2

  Scenario: Immutable Terms do not split into extra Action Units
    Given the sidecar is installed
    And a user config file "vocabulary/org.toml" containing:
      """
      immutable = ["build and deploy"]
      """
    And a file "imm.md" containing:
      """
      We must build and deploy releases daily.
      """
    When I run "cogload --json imm.md"
    Then the exit code is 0
    And the JSON at "blocks.0.sentences.0.action_units" is 1
    And the JSON at "document.requirement_action_density.total" is 1
    And the JSON at "document.requirement_action_density.value" is 1

  Scenario: The table shows Requirement / Action Density and the densest Sentence
    Given the sidecar is installed
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "Requirement / Action Density"
    And stdout contains "1.17"
    And stdout contains "line 9"

  Scenario: Without the sidecar the metric is unavailable while pure-Go metrics run
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 38
    And the JSON at "document.requirement_action_density.status" is "unavailable"
    And the JSON at "document.requirement_action_density.value" does not exist
