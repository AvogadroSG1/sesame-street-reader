Feature: Vocabulary templates and the starter engineering set
  The tool ships a starter engineering Vocabulary Set and writes templates
  for a user's own engineering and org sets.

  Scenario: The init command writes both templates
    When I run "vocabulary init"
    Then the exit code is 0
    And the user config file "vocabulary/engineering.toml" exists
    And the user config file "vocabulary/org.toml" exists
    And the user config file "vocabulary/engineering.toml" contains "immutable"
    And the user config file "vocabulary/engineering.toml" contains "[canonical]"
    And the user config file "vocabulary/engineering.toml" contains "identifiers"
    And the user config file "vocabulary/org.toml" contains "immutable"
    And the user config file "vocabulary/org.toml" contains "[entities]"
    And the user config file "vocabulary/org.toml" contains "entity_ignore"

  Scenario: The init command never overwrites an existing file
    Given a user config file "vocabulary/engineering.toml" containing:
      """
      # keepme
      identifiers = ["Order Service"]
      """
    When I run "vocabulary init"
    Then the exit code is 0
    And stderr contains "engineering.toml"
    And the user config file "vocabulary/engineering.toml" contains "keepme"
    And the user config file "vocabulary/org.toml" exists

  Scenario: The templates load cleanly
    Given a file "doc.md" containing:
      """
      Some words here.
      """
    When I run "vocabulary init"
    And I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 3

  Scenario: The starter engineering set is loaded with no files present
    When I run "vocabulary list"
    Then the exit code is 0
    And stdout contains "engineering"
    And stdout contains "built-in"

  Scenario: A user's sets are listed with where they came from
    Given a user config file "vocabulary/org.toml" containing:
      """
      identifiers = ["Order Service"]
      """
    When I run "vocabulary list"
    Then stdout contains "org"
    And stdout contains "user"
    And stdout contains "org.toml"

  Scenario: A user set extends the starter set of the same name
    Given a user config file "vocabulary/engineering.toml" containing:
      """
      identifiers = ["Order Service"]
      """
    And a file "doc.md" containing:
      """
      The Order Service retries.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 3
