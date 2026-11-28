Feature: Prose Comparison & Pseudo-Table Density
  Prose Comparison & Pseudo-Table Density flags option trade-offs and
  multi-attribute specs written as running prose that would scan faster in a
  Markdown table, combining Comparison Markers, Repeated Attribute Slots, and
  Spec Tokens with Section-level table-presence attenuation.

  Scenario: Comparison markers, repeated attribute slots, and spec tokens score in a table-free section
    Given a file "tradeoffs.md" containing:
      """
      # Auth Options

      Option A uses OAuth whereas Option B uses mTLS instead of tokens.

      - Option A: auth: OAuth, timeout=5s, uptime: 99.9%
      - Option B: auth: mTLS, timeout=30s, uptime: 99.99%
      """
    When I run "cogload --json tradeoffs.md"
    Then the exit code is 0
    And the JSON at "document.tables" is 0
    And the JSON at "document.prose_comparison.comparison_markers" is 2
    And the JSON at "document.prose_comparison.repeated_attribute_slots" is 3
    And the JSON at "document.prose_comparison.spec_tokens" is 4
    And the JSON at "document.prose_comparison.raw_score" is 8
    And the JSON at "document.prose_comparison.score" is 8
    And the JSON at "document.prose_comparison.table_free_sections" is 1
    And the JSON at "document.prose_comparison.densest_section.title" is "Auth Options"

  Scenario: A Markdown table in the same section halves that section's score without attenuating other sections
    Given a file "mixed.md" containing:
      """
      # Has Table

      Option A uses OAuth whereas Option B uses mTLS.

      | Option | Auth |
      | --- | --- |
      | A | OAuth |
      | B | mTLS |

      # No Table

      Option A uses OAuth whereas Option B uses mTLS.
      """
    When I run "cogload --json mixed.md"
    Then the exit code is 0
    And the JSON at "document.tables" is 1
    And the JSON at "sections.0.tables" is 1
    And the JSON at "sections.0.prose_comparison.raw_score" is 1.5
    And the JSON at "sections.0.prose_comparison.score" is 0.75
    And the JSON at "sections.1.tables" is 0
    And the JSON at "sections.1.prose_comparison.raw_score" is 1.5
    And the JSON at "sections.1.prose_comparison.score" is 1.5
    And the JSON at "document.prose_comparison.score" is 2.25
    And the JSON at "document.prose_comparison.table_free_sections" is 1

  Scenario: Ordinary single-topic prose scores zero repeated attribute slots
    Given a file "prose.md" containing:
      """
      The cache stores responses for five minutes. When the cache expires, the worker refreshes it. The cache also supports manual invalidation.
      """
    When I run "cogload --json prose.md"
    Then the exit code is 0
    And the JSON at "document.prose_comparison.repeated_attribute_slots" is 0
    And the JSON at "document.prose_comparison.score" is 0

  Scenario: Table output shows Prose Comparison & Pseudo-Table Density and the section column
    Given a file "report.md" containing:
      """
      # Comparison

      Option A uses OAuth whereas Option B uses mTLS.
      """
    When I run "cogload report.md"
    Then the exit code is 0
    And stdout contains "Prose Comparison & Pseudo-Table Density"
    And stdout contains "PROSE COMPARISON"
    And stdout contains "score 1.50 (1 marker, 0 slots, 0 spec tokens); 0 tables"
