Feature: Mean Sentence Length
  Total Words divided by total Sentences, for the Document and each Section.

  Background:
    Given a file "doc.md" containing:
      """
      Intro has four words. Short one.

      # Alpha

      One two three four five six. One two three four.

      # Beta

      - One two three
      """

  Scenario: JSON reports the Document and every Section
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.sentences" is 5
    And the JSON at "document.words" is 19
    And the JSON at "document.mean_sentence_length" is 3.8
    And the JSON at "sections.0.sentences" is 2
    And the JSON at "sections.0.mean_sentence_length" is 3
    And the JSON at "sections.1.title" is "Alpha"
    And the JSON at "sections.1.mean_sentence_length" is 5
    And the JSON at "sections.2.mean_sentence_length" is 3

  Scenario: The table shows the Document value and a row per Section
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "Mean Sentence Length"
    And stdout contains "3.80"
    And stdout contains "Alpha"
    And stdout contains "5.00"
    And stdout contains "Beta"

  Scenario: An empty document reports zero
    Given a file "empty.md" containing:
      """
      """
    When I run "cogload --json empty.md"
    Then the exit code is 0
    And the JSON at "document.sentences" is 0
    And the JSON at "document.mean_sentence_length" is 0

  Scenario: A missing file is an error
    When I run "cogload missing.md"
    Then the exit code is not 0
    And stderr contains "missing.md"
