Feature: Sentences, Words and Identifiers
  Sentence and Word follow the glossary in CONTEXT.md, not textstat's rules.

  Scenario: Abbreviations and versions do not end a Sentence
    Given a file "doc.md" containing:
      """
      We ship at 5 p.m. on Fridays, e.g. after review. Version v1.2 fixed it.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.sentences" is 2
    And the JSON at "document.words" is 14

  Scenario: A decimal point does not end a Sentence
    Given a file "doc.md" containing:
      """
      Latency rose 3.5 percent. Nobody noticed.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.sentences" is 2
    And the JSON at "document.words" is 6

  Scenario: Compounds, Code Spans and links
    Given a file "doc.md" containing:
      """
      The rate-limiting layer calls `POST /v1/events` twice. See [the design doc](https://example.com/a.b) or https://example.com/x.y for details.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.sentences" is 2
    And the JSON at "document.words" is 14

  Scenario: Identifiers found by pattern are one Word each
    Given a file "doc.md" containing:
      """
      Traffic moved to us-east-1 when p99_latency spiked. The config.yaml file sets maxRetries2 there.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.sentences" is 2
    And the JSON at "document.words" is 13

  Scenario: The end of a Prose Block ends a Sentence and short Sentences count
    Given a file "doc.md" containing:
      """
      - Retries are capped at three
      - Redis

      No. It works!
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.sentences" is 4
    And the JSON at "document.words" is 9

  Scenario: Emphasis markers and image alt text are not Words
    Given a file "doc.md" containing:
      """
      This is **very** important ![diagram of flow](a.png) today.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.sentences" is 1
    And the JSON at "document.words" is 5

  Scenario: Questions, exclamations and contractions
    Given a file "doc.md" containing:
      """
      Don't panic! Is it down? It isn't.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.sentences" is 3
    And the JSON at "document.words" is 7

  Scenario: Adjacent Code Spans are one Word each
    Given a file "doc.md" containing:
      """
      Choose `foo`/`bar`.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.sentences" is 1
    And the JSON at "document.words" is 3

  Scenario: Character references are read as the characters they stand for
    Given a file "doc.md" containing:
      """
      Latency&nbsp;rose&#46; We restarted.
      """
    When I run "cogload --json doc.md"
    Then the JSON at "document.sentences" is 2
    And the JSON at "document.words" is 4
