Feature: Mean T-Unit Length
  A T-Unit is one main Clause plus every Clause attached to it. Parts of a
  Sentence joined by a conjunction or semicolon are separate T-Units only when
  each has its own subject and tensed verb. Mean T-Unit Length is the Words in
  T-Units divided by the number of T-Units. A verbless fragment is not a
  T-Unit and its Words are left out. The parse comes from the Python sidecar,
  found through SESAME_SIDECAR_PYTHON.

  Background:
    Given a file "doc.md" containing:
      """
      # Alpha

      We tested the build and shipped it. We tested the build, and the team shipped it. The cache was cold; latency doubled.

      # Beta

      - Three retries, then failover
      - Run the tests before you merge.

      We cache results because the database is slow. The service that handles payments failed when the queue filled.
      """

  Scenario: The Document and each Section
    Given the sidecar is installed
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.mean_t_unit_length.status" is "ok"
    And the JSON at "document.t_units" is 8
    And the JSON at "document.fragments_excluded" is 1
    And the JSON at "document.mean_t_unit_length.value" is 5.75
    And the JSON at "sections.0.mean_t_unit_length.value" is 4.4
    And the JSON at "sections.1.mean_t_unit_length.value" is 8

  Scenario: A Code Span does not confuse the parse
    Given the sidecar is installed
    And a file "code.md" containing:
      """
      The service calls `POST /v1/events` when the queue fills.
      """
    When I run "cogload --json code.md"
    Then the JSON at "document.t_units" is 1
    And the JSON at "document.mean_t_unit_length.value" is 8

  Scenario: The table shows the metric
    Given the sidecar is installed
    When I run "cogload doc.md"
    Then stdout contains "Mean T-Unit Length"
    And stdout contains "5.75"

  Scenario: Without the sidecar the metric is unavailable and the rest still report
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.mean_t_unit_length.status" is "unavailable"
    And the JSON at "document.mean_t_unit_length.value" does not exist
    And the JSON at "document.mean_t_unit_length.reason" is "the Python sidecar is not installed: set SESAME_SIDECAR_PYTHON or run 'sesame-street-reader sidecar install'"
    And the JSON at "sections.0.mean_t_unit_length.status" is "unavailable"
    And the JSON at "document.sentences" is 7

  Scenario: A sidecar that cannot start is reported, not fatal
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "Mean T-Unit Length"
    And stdout contains "unavailable"
    And stdout contains "Mean Sentence Length"

  Scenario: An empty document reports syntax metrics unavailable when the configured sidecar cannot start
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "empty.md" containing:
      """
      # Only a heading
      """
    When I run "cogload --json empty.md"
    Then the exit code is 0
    And the JSON at "document.sentences" is 0
    And the JSON at "document.mean_t_unit_length.status" is "unavailable"
    And the JSON at "document.clauses_per_t_unit.status" is "unavailable"
    And the JSON at "document.requirement_action_density.status" is "unavailable"
    And the JSON at "document.list_as_prose.status" is "unavailable"
    And the JSON at "document.entity_layer_churn.status" is "unavailable"

  Scenario: A Sentence the parser splits into a subordinate clause and a main clause
    Given the sidecar is installed
    And a file "split.md" containing:
      """
      Because the truck broke down on Fifth St. We sent a replacement.
      """
    When I run "cogload --json split.md"
    Then the exit code is 0
    And the JSON at "document.sentences" is 1
    And the JSON at "document.mean_t_unit_length.status" is "ok"
    And the JSON at "document.t_units" is 1
    And the JSON at "document.fragments_excluded" is 0
    And the JSON at "document.mean_t_unit_length.value" is 12

  Scenario: A negative imperative is a T-Unit with one Clause
    Given the sidecar is installed
    And a file "imperative.md" containing:
      """
      Don't restart the service. Do not delete the logs.
      """
    When I run "cogload --json imperative.md"
    Then the JSON at "document.t_units" is 2
    And the JSON at "document.clauses" is 2
    And the JSON at "document.fragments_excluded" is 0
