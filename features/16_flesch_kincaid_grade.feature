Feature: Flesch-Kincaid Grade Level
  Document-level Flesch-Kincaid Grade Level over Markdown Prose Blocks using
  all Words for ASL and ordinary prose Words only for ASW.

  Scenario: Standard prose ignores front matter, headings, fenced code, and tables
    Given a file "doc.md" containing:
      """
      ---
      title: Ignored Front Matter
      ---

      # Ignored Heading With Polysyllabic Documentation

      Complex documentation requires careful organization. The cat sat on a mat.

      ```go
      func documentationOrganization() {}
      ```

      | Column | Value |
      | --- | --- |
      | Ignored | Table |
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 11
    And the JSON at "document.sentences" is 2
    And the JSON at "document.prose_words" is 11
    And the JSON at "document.syllables" is 23
    And the JSON at "document.flesch_kincaid_grade" is about 11.228

  Scenario: Code Spans, Identifiers, and numbers contribute to ASL without distorting ASW
    Given a file "mixed.md" containing:
      """
      The system uses `rate_limit` in us-east-1 for 100 requests per second.
      """
    When I run "cogload --json mixed.md"
    Then the exit code is 0
    And the JSON at "document.words" is 11
    And the JSON at "document.sentences" is 1
    And the JSON at "document.prose_words" is 8
    And the JSON at "document.syllables" is 12
    And the JSON at "document.flesch_kincaid_grade" is about 6.4

  Scenario: Hyphenated compounds, contractions, and multi-word Canonical Preferred Terms
    Given a file ".sesame-street-reader/vocabulary/team.toml" containing:
      """
      [canonical]
      failover = ["fail over"]
      """
    And a file "compounds.md" containing:
      """
      We don't use rate-limiting during fail over.
      """
    When I run "cogload --json compounds.md"
    Then the exit code is 0
    And the JSON at "document.words" is 6
    And the JSON at "document.sentences" is 1
    And the JSON at "document.prose_words" is 6
    And the JSON at "document.syllables" is 12
    And the JSON at "document.flesch_kincaid_grade" is about 10.35

  Scenario: Empty and zero-prose documents report zero
    Given a file "empty.md" containing:
      """
      """
    When I run "cogload --json empty.md"
    Then the exit code is 0
    And the JSON at "document.prose_words" is 0
    And the JSON at "document.syllables" is 0
    And the JSON at "document.flesch_kincaid_grade" is 0

  Scenario: Code-only document with no prose words reports zero
    Given a file "codeonly.md" containing:
      """
      `foo` 123 us-east-1.
      """
    When I run "cogload --json codeonly.md"
    Then the exit code is 0
    And the JSON at "document.words" is 3
    And the JSON at "document.sentences" is 1
    And the JSON at "document.prose_words" is 0
    And the JSON at "document.syllables" is 0
    And the JSON at "document.flesch_kincaid_grade" is 0

  Scenario: Tiny monosyllabic document reports an unclamped negative score
    Given a file "tiny.md" containing:
      """
      Go.
      """
    When I run "cogload --json tiny.md"
    Then the exit code is 0
    And the JSON at "document.words" is 1
    And the JSON at "document.sentences" is 1
    And the JSON at "document.prose_words" is 1
    And the JSON at "document.syllables" is 1
    And the JSON at "document.flesch_kincaid_grade" is about -3.4

  Scenario: Human-readable Document table places Flesch-Kincaid Grade Level after Mean Sentence Length
    Given a file "doc.md" containing:
      """
      Complex documentation requires careful organization. The cat sat on a mat.
      """
    When I run "cogload doc.md"
    Then the exit code is 0
    And the stdout line after "Mean Sentence Length" contains "Flesch-Kincaid Grade Level"
    And the stdout line after "Mean Sentence Length" contains "11.23"
    And the stdout line after "Mean Sentence Length" contains "23 syllables, 11 prose words, 2 sentences"

  Scenario: Human-readable Document table uses singular basis nouns and configured precision
    Given a file "tiny.md" containing:
      """
      Go.
      """
    When I run "cogload --precision 1 tiny.md"
    Then the exit code is 0
    And the stdout line after "Mean Sentence Length" contains "Flesch-Kincaid Grade Level"
    And the stdout line after "Mean Sentence Length" contains "-3.4"
    And the stdout line after "Mean Sentence Length" contains "1 syllable, 1 prose word, 1 sentence"

  Scenario: Multi-section document reports Flesch-Kincaid Grade Level per Section in JSON
    Given a file "sections.md" containing:
      """
      Go.

      # Complex

      Complex documentation requires careful organization.

      # Code Only

      `foo` 123 us-east-1.

      # Empty
      """
    When I run "cogload --json sections.md"
    Then the exit code is 0
    And the JSON at "document.words" is 9
    And the JSON at "document.sentences" is 3
    And the JSON at "document.prose_words" is 6
    And the JSON at "document.syllables" is 18
    And the JSON at "document.flesch_kincaid_grade" is about 20.98
    And the JSON at "sections" has 4 items
    And the JSON at "sections.0.title" is ""
    And the JSON at "sections.0.prose_words" is 1
    And the JSON at "sections.0.syllables" is 1
    And the JSON at "sections.0.flesch_kincaid_grade" is about -3.4
    And the JSON at "sections.1.title" is "Complex"
    And the JSON at "sections.1.prose_words" is 5
    And the JSON at "sections.1.syllables" is 17
    And the JSON at "sections.1.flesch_kincaid_grade" is about 26.48
    And the JSON at "sections.2.title" is "Code Only"
    And the JSON at "sections.2.words" is 3
    And the JSON at "sections.2.sentences" is 1
    And the JSON at "sections.2.prose_words" is 0
    And the JSON at "sections.2.syllables" is 0
    And the JSON at "sections.2.flesch_kincaid_grade" is 0
    And the JSON at "sections.3.title" is "Empty"
    And the JSON at "sections.3.words" is 0
    And the JSON at "sections.3.sentences" is 0
    And the JSON at "sections.3.prose_words" is 0
    And the JSON at "sections.3.syllables" is 0
    And the JSON at "sections.3.flesch_kincaid_grade" is 0

  Scenario: Human-readable Sections table includes FK GRADE after MEAN SENTENCE LENGTH
    Given a file "sections.md" containing:
      """
      Go.

      # Complex

      Complex documentation requires careful organization.

      # Code Only

      `foo` 123 us-east-1.

      # Empty
      """
    When I run "cogload sections.md"
    Then the exit code is 0
    And stdout contains "MEAN SENTENCE LENGTH  FK GRADE       MTLD"
    And stdout contains "(untitled)"
    And stdout contains "-3.40"
    And stdout contains "Complex"
    And stdout contains "26.48"
    And stdout contains "Code Only"
    And stdout contains "Empty"

  Scenario: Human-readable Sections table formats FK GRADE to configured precision
    Given a file "sections.md" containing:
      """
      Go.

      # Complex

      Complex documentation requires careful organization.
      """
    When I run "cogload --precision 1 sections.md"
    Then the exit code is 0
    And stdout contains "MEAN SENTENCE LENGTH  FK GRADE       MTLD"
    And stdout contains "-3.4"
    And stdout contains "26.5"
