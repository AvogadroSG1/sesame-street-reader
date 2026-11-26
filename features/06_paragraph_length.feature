Feature: Paragraph Length
  The Word count of each Prose Block, with the longest pointed out.

  Background:
    Given a file "doc.md" containing:
      """
      One two three four five.

      - One two
      - One two three

      # Heading

      One two three four five six seven eight nine ten.
      """

  Scenario: JSON lists every Prose Block and the summary
    When I run "cogload --json doc.md"
    Then the JSON at "blocks" has 4 items
    And the JSON at "blocks.0.words" is 5
    And the JSON at "blocks.1.words" is 2
    And the JSON at "blocks.2.words" is 3
    And the JSON at "blocks.3.words" is 10
    And the JSON at "document.paragraph_length.blocks" is 4
    And the JSON at "document.paragraph_length.mean" is 5
    And the JSON at "document.paragraph_length.max.words" is 10
    And the JSON at "document.paragraph_length.max.line" is 8
    And the JSON at "document.paragraph_length.max.text" is "One two three four five six seven eight…"

  Scenario: The table shows the block count, mean and longest block
    When I run "cogload doc.md"
    Then stdout contains "Paragraph Length"
    And stdout contains "5.00"
    And stdout contains "line 8"
