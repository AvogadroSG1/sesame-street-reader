Feature: Prose Blocks and Sections
  The Cognitive Load Metrics read Markdown and measure only Prose Blocks:
  paragraphs and list items. Sections are the prose under one heading and do
  not nest.

  Scenario: Only paragraphs and list items are Prose Blocks
    Given a file "doc.md" containing:
      """
      ---
      title: Doc
      ---
      Intro paragraph here.

      # Alpha

      First alpha paragraph.

      - Item one
      - Item two

      ```go
      code here
      ```

      | a | b |
      |---|---|
      | 1 | 2 |

      ## Beta

      > Quoted paragraph text.

      Closing paragraph.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "blocks" has 6 items
    And the JSON at "blocks.0.kind" is "paragraph"
    And the JSON at "blocks.0.line" is 4
    And the JSON at "blocks.0.words" is 3
    And the JSON at "blocks.1.line" is 8
    And the JSON at "blocks.2.kind" is "list_item"
    And the JSON at "blocks.2.line" is 10
    And the JSON at "blocks.2.words" is 2
    And the JSON at "blocks.3.kind" is "list_item"
    And the JSON at "blocks.3.line" is 11
    And the JSON at "blocks.4.kind" is "paragraph"
    And the JSON at "blocks.4.line" is 23
    And the JSON at "blocks.4.words" is 3
    And the JSON at "blocks.5.line" is 25
    And the JSON at "document.words" is 15

  Scenario: Sections do not nest and prose before the first heading is untitled
    Given a file "doc.md" containing:
      """
      Intro paragraph here.

      # Alpha

      First alpha paragraph.

      - Item one
      - Item two

      ## Beta

      Quoted paragraph text.

      Closing paragraph.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "sections" has 3 items
    And the JSON at "sections.0.title" is ""
    And the JSON at "sections.0.line" is 1
    And the JSON at "sections.0.words" is 3
    And the JSON at "sections.1.title" is "Alpha"
    And the JSON at "sections.1.line" is 3
    And the JSON at "sections.1.words" is 7
    And the JSON at "sections.2.title" is "Beta"
    And the JSON at "sections.2.line" is 10
    And the JSON at "sections.2.words" is 5
    And the JSON at "blocks.1.section" is 1
    And the JSON at "blocks.4.section" is 2

  Scenario: A document that starts with a heading has no untitled Section
    Given a file "doc.md" containing:
      """
      # Only

      Some words here.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "sections" has 1 item
    And the JSON at "sections.0.title" is "Only"

  Scenario: A document with no headings is one Section
    Given a file "doc.md" containing:
      """
      Some words here.

      More words here.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "sections" has 1 item
    And the JSON at "sections.0.title" is ""
    And the JSON at "sections.0.words" is 6
