Feature: Nominalization Density
  A Word is a Nominalization when it is tagged as a noun, ends in -tion,
  -sion, -ment, -ance, -ence, -ity, -ism, -ness, -al or -ure (or the plural),
  and removing the suffix gives a real verb or adjective. Density is
  Nominalizations divided by total Words, times 100. It is reported for the
  Document and for each Prose Block of 20 or more Words. An Immutable Term is
  never a Nominalization but still counts as a Word.

  Scenario: Document and block densities, the densest block and the top words
    Given a file "doc.md" containing:
      """
      The team made a decision about the deployment last week. The station is in the city. Scalability was a requirement for the whole platform.

      We like the decision.

      The cat sat on the mat and the dog ran to the park while the bird sang in the old tree.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 49
    And the JSON at "document.nominalization_density.nominalizations" is 5
    And the JSON at "document.nominalization_density.exempted" is 0
    And the JSON at "document.nominalization_density.value" is about 10.20
    And the JSON at "document.nominalization_density.top.0.word" is "decision"
    And the JSON at "document.nominalization_density.top.0.count" is 2
    And the JSON at "document.nominalization_density.densest_block.line" is 1
    And the JSON at "document.nominalization_density.densest_block.value" is about 16.67
    And the JSON at "document.nominalization_density.densest_block.words" has 4 items
    And the JSON at "blocks.0.nominalization_density.status" is "ok"
    And the JSON at "blocks.0.nominalization_density.value" is about 16.67
    And the JSON at "blocks.1.nominalization_density.status" is "too_short"
    And the JSON at "blocks.1.nominalization_density.value" does not exist
    And the JSON at "blocks.2.nominalization_density.value" is 0

  Scenario: Every listed suffix counts
    Given a file "doc.md" containing:
      """
      Their awareness of the failure led to approval. Acceptance and dependence grew after the expansion. Realism followed.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.words" is 17
    And the JSON at "document.nominalization_density.nominalizations" is 7
    And the JSON at "document.nominalization_density.value" is about 41.18

  Scenario: Look-alike nouns are not Nominalizations
    Given a file "doc.md" containing:
      """
      The moment passed in the nation. A prism sat at the station in the city.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.nominalization_density.nominalizations" is 0
    And the JSON at "document.nominalization_density.value" is 0

  Scenario: The starter engineering set exempts its Immutable Terms
    Given a file "doc.md" containing:
      """
      Availability matters more than abstraction. The decision was quick.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.words" is 9
    And the JSON at "document.nominalization_density.nominalizations" is 1
    And the JSON at "document.nominalization_density.exempted" is 2
    And the JSON at "document.nominalization_density.value" is about 11.11

  Scenario: A user's Immutable Terms match plurals and ignore case
    Given a user config file "vocabulary/org.toml" containing:
      """
      immutable = ["deployment"]
      """
    And a file "doc.md" containing:
      """
      Deployments are frequent. The measurement helped.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.words" is 6
    And the JSON at "document.nominalization_density.nominalizations" is 1
    And the JSON at "document.nominalization_density.exempted" is 1
    And the JSON at "document.nominalization_density.value" is about 16.67

  Scenario: Code Spans and Identifiers are never Nominalizations
    Given a file "doc.md" containing:
      """
      The `configuration` and us-east-1 improved the deployment.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.words" is 7
    And the JSON at "document.nominalization_density.nominalizations" is 1

  Scenario: The table shows the density, the densest block and the top words
    Given a file "doc.md" containing:
      """
      The team made a decision about the deployment last week. The station is in the city. Scalability was a requirement for the whole platform.

      We like the decision.
      """
    When I run "cogload doc.md"
    Then stdout contains "Nominalization Density"
    And stdout contains "decision"
    And stdout contains "line 1"
