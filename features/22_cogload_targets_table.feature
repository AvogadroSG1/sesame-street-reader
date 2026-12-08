Feature: cogload Document summary table with Target Value, Diff, and Source
  When zero targets are active (including missing or empty preference files),
  cogload preserves the posture-neutral 3-column Document table. When one or
  more leaf targets apply, cogload renders the 6-column Document table with
  unrounded diffs, composite formatting, collapsed or split SOURCE, and exit 0.

  Scenario: Unconfigured cogload keeps the 3-column Document table and mean-only Paragraph Length
    Given a file "doc.md" containing:
      """
      One two three four five. Six seven eight.

      Alpha beta gamma delta.
      """
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "METRIC"
    And stdout contains "VALUE"
    And stdout contains "BASIS"
    And stdout does not contain "TARGET VALUE"
    And stdout does not contain "DIFF"
    And stdout does not contain "SOURCE"
    And stdout contains "Paragraph Length"
    And stdout contains "6.00"
    And stdout does not contain "6.00 / 8"

  Scenario: Valid empty preference files still keep the 3-column Document table
    Given a user config file "cogload-preferences.toml" containing:
      """
      # no targets yet
      [targets]
      """
    And a file "doc.md" containing:
      """
      One two three four.
      """
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout does not contain "TARGET VALUE"
    And stdout does not contain "DIFF"
    And stdout does not contain "SOURCE"

  Scenario: Active targets render the 6-column Document table with mixed sources, composites, unmeasurables, and unchanged Sections table
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 4.0
      mtld = 80
      paragraph_length.mean = 6.0
      entity_layer_churn.mean_distinct_entities = 3.0
      """
    And a file "cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 3
      paragraph_length.max = 5
      mean_t_unit_length = 18.0
      entity_layer_churn.transition_rate = 0.5
      """
    And a file "doc.md" containing:
      """
      # Overview

      One two three four five. Six seven eight.

      Alpha beta gamma delta.
      """
    And the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "TARGET VALUE"
    And stdout contains "DIFF"
    And stdout contains "SOURCE"
    And stdout does not contain "6.00 / 8"
    And stdout contains "6.0 / 5"
    And stdout contains "0.00 / +3"
    And stdout contains "user preferences / project config"
    And the stdout line after "METRIC" contains "4.00"
    And the stdout line after "METRIC" contains " 4.0 "
    And the stdout line after "Mean Sentence Length" contains "Flesch-Kincaid Grade Level"
    And stdout contains "Max Sentence Length"
    And stdout contains "+2"
    And stdout contains " 80.0 "
    And stdout does not contain "80.00"
    And stdout contains " 18.0 "
    And stdout does not contain "18.00"
    And stdout contains "3.0 / 0.5"
    And stdout contains "LINE  SECTION"

  Scenario: Same-layer composite halves collapse SOURCE and partial composite uses dash for unset half
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets.paragraph_length]
      mean = 6.0
      max = 8
      """
    And a file "doc.md" containing:
      """
      One two three four five. Six seven eight.

      Alpha beta gamma delta.
      """
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout does not contain "6.00 / 8"
    And stdout contains "6.0 / 8"
    And stdout contains "0.00 / 0"
    And stdout contains "user preferences"
    And stdout does not contain "user preferences / user preferences"

  Scenario: Unrounded diff math, --precision formatting, integer counts, and zero normalization
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 1.666
      max_sentence_length = 3
      paragraph_length.max = 8
      """
    And a file "doc.md" containing:
      """
      One two three four. Five six seven. Eight nine ten.
      """
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "3.33"
    And stdout contains "1.666"
    And stdout contains "+1.67"
    And stdout contains "+1"
    And stdout contains "- / 8"
    And stdout contains "- / +2"
    When I run "cogload --precision 0 doc.md"
    Then the exit code is 0
    And stdout contains "1.666"
    And stdout contains "+2"
    And stdout does not contain "-0"
    And stdout does not contain "+0"

  Scenario: Unmeasurable Flesch-Kincaid shows dash for DIFF while numeric-zero Mean Sentence Length computes 0 minus Target
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 10.0
      flesch_kincaid_grade = 8.0
      """
    And a file "empty.md" containing:
      """
      # Empty heading only
      """
    When I run "cogload empty.md"
    Then the exit code is 0
    And stdout contains "-10.00"
    And stdout contains "n/a"
    And stdout contains " 8.0 "
    And stdout does not contain "8.00"

  Scenario: Malformed preferences warns on stderr and still outputs table and JSON with exit 0
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 1.0
      """
    And a file "cogload-preferences.toml" containing:
      """
      [targets
      mean_sentence_length = 10
      """
    And a file "doc.md" containing:
      """
      One two three.
      """
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "3.00"
    And stdout does not contain "TARGET VALUE"
    And stderr contains "warning: ignoring metric preferences:"
    And stderr contains "cogload-preferences.toml"
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.mean_sentence_length" is 3
    And the JSON at "preferences.files" has 0 items
    And the JSON at "preferences.targets.@keys" has 0 items
    And the JSON at "document.targets" does not exist
    And the JSON at "sections.0.targets" does not exist
    And the JSON at "blocks.0.targets" does not exist
    And the JSON at "blocks.0.sentences.0.targets" does not exist
    And stderr contains "warning: ignoring metric preferences:"
    And stderr contains "cogload-preferences.toml"
    When I run "preferences list doc.md"
    Then the exit code is 1
    And stderr contains "cogload-preferences.toml"

  Scenario: Malformed user preferences warns on stderr and still outputs metrics with exit 0
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets
      mean_sentence_length = 10
      """
    And a file "doc.md" containing:
      """
      One two three.
      """
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "3.00"
    And stdout does not contain "TARGET VALUE"
    And stderr contains "warning: ignoring metric preferences:"
    And stderr contains "cogload-preferences.toml"
    When I run "preferences list doc.md"
    Then the exit code is 1
    And stderr contains "cogload-preferences.toml"

  Scenario: Same-folder hidden and visible collision warns on stderr and still outputs metrics with exit 0
    Given a file ".sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      mtld = 80
      """
    And a file "cogload-preferences.toml" containing:
      """
      [targets]
      mtld = 90
      """
    And a file "doc.md" containing:
      """
      One two three.
      """
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "3.00"
    And stdout does not contain "TARGET VALUE"
    And stderr contains "warning: ignoring metric preferences:"
    And stderr contains the path ".sesame-street-reader/cogload-preferences.toml"
    And stderr contains "cogload-preferences.toml"
    When I run "preferences list doc.md"
    Then the exit code is 1
    And stderr contains the path ".sesame-street-reader/cogload-preferences.toml"
    And stderr contains "cogload-preferences.toml"
