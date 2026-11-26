Feature: Clauses per T-Unit
  A Clause is a subject together with a tensed verb; infinitive, participle
  and gerund phrases are not Clauses. An imperative counts as one Clause.
  Clauses per T-Unit is total Clauses divided by total T-Units.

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
    And the JSON at "document.clauses_per_t_unit.status" is "ok"
    And the JSON at "document.clauses" is 12
    And the JSON at "document.clauses_per_t_unit.value" is 1.5
    And the JSON at "sections.0.clauses_per_t_unit.value" is 1
    And the JSON at "sections.1.clauses_per_t_unit.value" is about 2.33

  Scenario: The T-Unit with the most Clauses is pointed out
    Given the sidecar is installed
    When I run "cogload --json doc.md"
    Then the JSON at "document.clauses_per_t_unit.densest.clauses" is 3
    And the JSON at "document.clauses_per_t_unit.densest.line" is 10
    And the JSON at "document.clauses_per_t_unit.densest.text" is "The service that handles payments failed when the…"

  Scenario: Infinitive phrases are not Clauses and coordinated T-Units split
    Given the sidecar is installed
    And a file "more.md" containing:
      """
      To reduce latency, we cache results. The deploy failed, but the rollback worked, so nobody noticed.
      """
    When I run "cogload --json more.md"
    Then the JSON at "document.t_units" is 4
    And the JSON at "document.clauses" is 4
    And the JSON at "document.clauses_per_t_unit.value" is 1

  Scenario: The table shows the metric and the densest T-Unit
    Given the sidecar is installed
    When I run "cogload doc.md"
    Then stdout contains "Clauses per T-Unit"
    And stdout contains "1.50"
    And stdout contains "line 10"

  Scenario: Without the sidecar the metric is unavailable
    When I run "cogload --json doc.md"
    Then the JSON at "document.clauses_per_t_unit.status" is "unavailable"
    And the JSON at "document.clauses_per_t_unit.value" does not exist

  Scenario: The densest T-Unit is located on the line where it starts
    Given the sidecar is installed
    And a file "lines.md" containing:
      """
      We shipped the build;
      the dashboard shows that traffic fell.
      """
    When I run "cogload --json lines.md"
    Then the JSON at "document.clauses_per_t_unit.densest.clauses" is 2
    And the JSON at "document.clauses_per_t_unit.densest.line" is 2
    And the JSON at "document.clauses_per_t_unit.densest.text" is "the dashboard shows that traffic fell."
