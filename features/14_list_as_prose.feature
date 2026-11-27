Feature: List-as-Prose / Enumeration Density
  List-as-Prose / Enumeration Density detects Inline Enumerations (syntactic
  coordination chains of three or more parallel items) across all Prose Blocks
  using the en_core_web_trf Sidecar. Two-item pairings, appositives,
  parentheticals, dates, and Immutable Terms do not count.

  Background:
    Given a file "doc.md" containing:
      """
      # Alpha

      The router handles input and output cleanly. The gateway, a core proxy, forwards requests. Track latency, throughput, and errors.

      # Beta

      - Validate input, persist events, emit metrics, and alert operators.

      The API supports JSON, XML, and YAML for logs, traces, and metrics.
      """

  Scenario: Document, Sections, Prose Blocks, and Sentences are measured
    Given the sidecar is installed
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.list_as_prose.status" is "ok"
    And the JSON at "document.list_as_prose.enumerated_sentences" is 3
    And the JSON at "document.list_as_prose.inline_enumerations" is 4
    And the JSON at "document.list_as_prose.value" is 60
    And the JSON at "sections.0.list_as_prose.enumerated_sentences" is 1
    And the JSON at "sections.0.list_as_prose.inline_enumerations" is 1
    And the JSON at "sections.0.list_as_prose.value" is about 33.33
    And the JSON at "sections.1.list_as_prose.enumerated_sentences" is 2
    And the JSON at "sections.1.list_as_prose.inline_enumerations" is 3
    And the JSON at "sections.1.list_as_prose.value" is 100
    And the JSON at "blocks.0.list_as_prose.enumerated_sentences" is 1
    And the JSON at "blocks.0.list_as_prose.inline_enumerations" is 1
    And the JSON at "blocks.0.sentences.0.inline_enumerations" is 0
    And the JSON at "blocks.0.sentences.1.inline_enumerations" is 0
    And the JSON at "blocks.0.sentences.2.inline_enumerations" is 1
    And the JSON at "blocks.1.list_as_prose.enumerated_sentences" is 1
    And the JSON at "blocks.1.sentences.0.inline_enumerations" is 1
    And the JSON at "blocks.2.sentences.0.inline_enumerations" is 2

  Scenario: Worst-offender Sentence ranks by count, then max items, then first wins
    Given the sidecar is installed
    When I run "cogload --json doc.md"
    Then the JSON at "document.list_as_prose.densest.inline_enumerations" is 2
    And the JSON at "document.list_as_prose.densest.max_items" is 3
    And the JSON at "document.list_as_prose.densest.line" is 9

  Scenario: Higher item count breaks ties and first Sentence wins equal ties
    Given the sidecar is installed
    And a file "ties.md" containing:
      """
      Track latency, throughput, and errors.

      Monitor CPU, memory, disk, and network.

      Inspect logs, traces, metrics, and profiles.
      """
    When I run "cogload --json ties.md"
    Then the exit code is 0
    And the JSON at "document.list_as_prose.densest.inline_enumerations" is 1
    And the JSON at "document.list_as_prose.densest.max_items" is 4
    And the JSON at "document.list_as_prose.densest.line" is 3
    And the JSON at "document.list_as_prose.densest.text" is "Monitor CPU, memory, disk, and network."

  Scenario: Immutable Terms count as one unit and do not create false enumerations
    Given the sidecar is installed
    And a user config file "vocabulary/org.toml" containing:
      """
      immutable = ["ingress and egress"]
      """
    And a file "imm.md" containing:
      """
      The proxy inspects ingress and egress and DNS.
      """
    When I run "cogload --json imm.md"
    Then the exit code is 0
    And the JSON at "document.list_as_prose.enumerated_sentences" is 0
    And the JSON at "document.list_as_prose.inline_enumerations" is 0
    And the JSON at "document.list_as_prose.value" is 0

  Scenario: The table shows List-as-Prose / Enumeration Density and worst-offender Sentence
    Given the sidecar is installed
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "List-as-Prose / Enumeration Density"
    And stdout contains "60.00"
    And stdout contains "line 9"

  Scenario: Without the sidecar the metric is unavailable while pure-Go metrics run
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 40
    And the JSON at "document.list_as_prose.status" is "unavailable"
    And the JSON at "document.list_as_prose.value" does not exist

  Scenario: Modal "may" is not treated as the month May in date checks
    Given the sidecar is installed
    And a file "modal_may.md" containing:
      """
      It may return 1, 2, or 3.

      Workers may use 1024, 2048, or 2222.

      Deployments run on May 1, 2, or 3.
      """
    When I run "cogload --json modal_may.md"
    Then the exit code is 0
    And the JSON at "blocks.0.sentences.0.inline_enumerations" is 1
    And the JSON at "blocks.1.sentences.0.inline_enumerations" is 1
    And the JSON at "blocks.2.sentences.0.inline_enumerations" is 0
    And the JSON at "document.list_as_prose.enumerated_sentences" is 2
    And the JSON at "document.list_as_prose.inline_enumerations" is 2
