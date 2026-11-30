Feature: Existing-Diagram Detection & Flat-Section Inventory
  cogload inventories existing diagrams per flat Section (explicit diagram
  fences, non-badge Markdown images, HTML <svg>/<img>, and strict ASCII-art
  diagrams) while rejecting CLI tables, directory trees, symlink listings,
  and status badges, and exposes the inventory in JSON output.

  Scenario: Mermaid fence, image-only paragraph, and flat-section diagram_free_sections
    Given a file "diagrams.md" containing:
      """
      # Parent With Mermaid

      Parent prose describes the service flow.

      ```mermaid
      graph LR
        A --> B
      ```

      ## Child Without Diagram

      Child prose has no diagram of its own.

      ## Section With Image Only

      Prose before the architecture image.

      ![Architecture](arch.png)
      """
    When I run "cogload --json diagrams.md"
    Then the exit code is 0
    And the JSON at "document.diagrams" is 2
    And the JSON at "document.diagram_free_sections" is 1
    And the JSON at "sections.0.diagrams" is 1
    And the JSON at "sections.1.diagrams" is 0
    And the JSON at "sections.2.diagrams" is 1

  Scenario: Badges, directory trees, and psql tables are rejected as non-diagrams
    Given a file "traps.md" containing:
      """
      # Traps

      ![CI](https://img.shields.io/badge/ci-passing-brightgreen)

      ```
      project/
      ├── cmd/
      │   └── main.go
      └── README.md
      ```

      ```
      +----+---------+--------+
      | id | service | status |
      +----+---------+--------+
      | 1  | auth    | ok     |
      | 2  | billing | ok     |
      +----+---------+--------+
      ```
      """
    When I run "cogload --json traps.md"
    Then the exit code is 0
    And the JSON at "document.diagrams" is 0
    And the JSON at "sections.0.diagrams" is 0

  Scenario: Leading diagram before first heading stays in the flat section inventory
    Given a file "leading.md" containing:
      """
      ![Architecture](arch.png)

      # First Section

      Body prose without a diagram.
      """
    When I run "cogload --json leading.md"
    Then the exit code is 0
    And the JSON at "document.diagrams" is 1
    And the JSON at "sections.0.diagrams" is 1
    And the JSON at "sections.1.diagrams" is 0
    And the JSON at "document.diagram_free_sections" is 1
