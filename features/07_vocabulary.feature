Feature: Vocabulary Sets
  A Vocabulary Set is one TOML file from one owner, holding Immutable Terms,
  Canonical Preferred Terms and Identifiers. A user's sets live in
  <user config>/sesame-street-reader/vocabulary/. A docs repo may carry its own
  in .sesame-street-reader/vocabulary/, found by looking upward from the
  document. A set's name is its file name without ".toml".

  Scenario: A listed Identifier is one Word and matches exactly
    Given a user config file "vocabulary/org.toml" containing:
      """
      identifiers = ["Order Service"]
      """
    And a file "doc.md" containing:
      """
      The Order Service retries. The order service is slow.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 8

  Scenario: Variants of a Canonical Preferred Term are one Word
    Given a user config file "vocabulary/engineering.toml" containing:
      """
      [canonical]
      failover = ["fail over", "fail-over"]
      """
    And a file "doc.md" containing:
      """
      We fail over daily. A fail-over is safe. Failover works.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 9

  Scenario: Canonical variants match plurals and ignore case
    Given a user config file "vocabulary/engineering.toml" containing:
      """
      [canonical]
      failover = ["fail over", "fail-over"]
      """
    And a file "doc.md" containing:
      """
      Two Fail Overs happened.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.words" is 3

  Scenario: A repo set is found above the document and appends by default
    Given a user config file "vocabulary/engineering.toml" containing:
      """
      [canonical]
      failover = ["fail over"]
      """
    And a file ".sesame-street-reader/vocabulary/team.toml" containing:
      """
      identifiers = ["Order Service"]
      """
    And a file "docs/guide/doc.md" containing:
      """
      The Order Service can fail over.
      """
    When I run "cogload --json docs/guide/doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 4

  Scenario: A repo set marked override replaces only the user set of the same name
    Given a user config file "vocabulary/org.toml" containing:
      """
      identifiers = ["Order Service"]
      """
    And a user config file "vocabulary/engineering.toml" containing:
      """
      [canonical]
      failover = ["fail over"]
      """
    And a file ".sesame-street-reader/vocabulary/org.toml" containing:
      """
      mode = "override"
      identifiers = ["Billing Hub"]
      """
    And a file "doc.md" containing:
      """
      The Order Service calls Billing Hub. We fail over.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 7

  Scenario: Sets that disagree about a term stop the run and name both files
    Given a user config file "vocabulary/engineering.toml" containing:
      """
      [canonical]
      queue = ["backlog"]
      """
    And a user config file "vocabulary/org.toml" containing:
      """
      immutable = ["backlog"]
      """
    And a file "doc.md" containing:
      """
      The backlog grew.
      """
    When I run "cogload --json doc.md"
    Then the exit code is not 0
    And stderr contains "engineering.toml"
    And stderr contains "org.toml"
    And stderr contains "backlog"

  Scenario: One variant mapped to two Canonical Preferred Terms stops the run
    Given a user config file "vocabulary/engineering.toml" containing:
      """
      [canonical]
      queue = ["buffer"]
      """
    And a user config file "vocabulary/org.toml" containing:
      """
      [canonical]
      cache = ["buffer"]
      """
    And a file "doc.md" containing:
      """
      The buffer grew.
      """
    When I run "cogload --json doc.md"
    Then the exit code is not 0
    And stderr contains "engineering.toml"
    And stderr contains "org.toml"
    And stderr contains "buffer"

  Scenario: An unknown mode is an error that names the file
    Given a file ".sesame-street-reader/vocabulary/team.toml" containing:
      """
      mode = "replace"
      """
    And a file "doc.md" containing:
      """
      Some words here.
      """
    When I run "cogload --json doc.md"
    Then the exit code is not 0
    And stderr contains "team.toml"

  Scenario: An Entity may overlap with an Immutable Term or Identifier without conflict
    Given a user config file "vocabulary/org.toml" containing:
      """
      immutable = ["Content Ingestion"]
      identifiers = ["Knowledge Layer"]

      [entities]
      "Content Ingestion" = ["ingestion pipeline"]
      "Knowledge Layer" = ["KL"]
      """
    And a file "doc.md" containing:
      """
      The Content Ingestion service feeds Knowledge Layer.
      """
    When I run "vocabulary list --json"
    Then the exit code is 0
    And the JSON at "#(name==org).entities" is 2
    When I run "cogload --json doc.md"
    Then the exit code is 0

  Scenario: Two canonical Entities claiming the same alias stop the run and name both files
    Given a user config file "vocabulary/engineering.toml" containing:
      """
      [entities]
      "Knowledge Layer" = ["KL"]
      """
    And a user config file "vocabulary/org.toml" containing:
      """
      [entities]
      "Kernel Loader" = ["KL"]
      """
    When I run "vocabulary list"
    Then the exit code is not 0
    And stderr contains "engineering.toml"
    And stderr contains "org.toml"
    And stderr contains "KL"

  Scenario: An Entity or alias listed in entity_ignore stops the run and names both files
    Given a user config file "vocabulary/engineering.toml" containing:
      """
      [entities]
      "Knowledge Layer" = ["KL"]
      """
    And a user config file "vocabulary/org.toml" containing:
      """
      entity_ignore = ["KL"]
      """
    When I run "vocabulary list"
    Then the exit code is not 0
    And stderr contains "engineering.toml"
    And stderr contains "org.toml"
    And stderr contains "KL"

  Scenario: Repo entity_ignore and [entities] merge with append and override modes
    Given a user config file "vocabulary/org.toml" containing:
      """
      entity_ignore = ["foo"]

      [entities]
      "Knowledge Layer" = ["KL"]
      """
    And a file ".sesame-street-reader/vocabulary/org.toml" containing:
      """
      mode = "override"
      entity_ignore = ["bar"]

      [entities]
      "Trust Layer" = ["TL"]
      "Slack" = []
      """
    When I run "vocabulary list --json"
    Then the exit code is 0
    And the JSON at "#(name==org).entities" is 2
    When I run "vocabulary list"
    Then the exit code is 0
    And stdout contains "ENTITIES"

  Scenario: Unicode case folding keeps İstanbul distinct from ASCII Istanbul
    Given a user config file "vocabulary/org.toml" containing:
      """
      entity_ignore = ["Istanbul"]

      [entities]
      "İstanbul Gateway" = ["İstanbul"]
      """
    When I run "vocabulary list --json"
    Then the exit code is 0
    And the JSON at "#(name==org).entities" is 1
