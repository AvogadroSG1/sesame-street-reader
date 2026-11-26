Feature: Max Sentence Length
  The Word count of the longest Sentence in the Document, with where it is.

  Scenario: The longest Sentence is reported with its line and text
    Given a file "doc.md" containing:
      """
      Short one here.
      This second sentence is the longest of them all.

      Tiny.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.max_sentence_length.words" is 9
    And the JSON at "document.max_sentence_length.line" is 2
    And the JSON at "document.max_sentence_length.text" is "This second sentence is the longest of them…"

  Scenario: A Sentence of eight Words or fewer is shown whole
    Given a file "doc.md" containing:
      """
      One two three four five six seven. Two.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.max_sentence_length.words" is 7
    And the JSON at "document.max_sentence_length.text" is "One two three four five six seven."

  Scenario: The first Sentence wins a tie
    Given a file "doc.md" containing:
      """
      Alpha beta gamma.

      Delta epsilon zeta.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.max_sentence_length.words" is 3
    And the JSON at "document.max_sentence_length.line" is 1
    And the JSON at "document.max_sentence_length.text" is "Alpha beta gamma."

  Scenario: The table points at the longest Sentence
    Given a file "doc.md" containing:
      """
      Short one here.
      This second sentence is the longest of them all.
      """
    When I run "cogload doc.md"
    Then stdout contains "Max Sentence Length"
    And stdout contains "line 2"
    And stdout contains "This second sentence"
