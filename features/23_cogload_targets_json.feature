Feature: cogload --json preferences provenance, sentence words, and multi-level .targets diffs
  cogload --json always emits top-level preferences {files, targets} matching
  preferences list --json, adds words to every blocks[].sentences[] item, and
  emits omitempty sibling .targets maps across document, sections, blocks, and
  sentences with full-precision unrounded diffs.

  Scenario: Unconfigured cogload --json emits empty preferences, sentence words, and omits .targets
    Given a file "doc.md" containing:
      """
      # Intro

      One two three four five. Six seven eight.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "preferences.files" has 0 items
    And the JSON at "preferences.targets.@keys" has 0 items
    And the JSON at "document.targets" does not exist
    And the JSON at "sections.0.targets" does not exist
    And the JSON at "blocks.0.targets" does not exist
    And the JSON at "blocks.0.sentences.0.targets" does not exist
    And the JSON at "blocks.0.sentences.0.words" is 5
    And the JSON at "blocks.0.sentences.1.words" is 3

  Scenario: Valid empty preference file appears in preferences.files with empty targets and omitted .targets
    Given a user config file "cogload-preferences.toml" containing:
      """
      # valid empty config
      [targets]
      """
    And a file "doc.md" containing:
      """
      One two three.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "preferences.files" has 1 item
    And the JSON at "preferences.files.0.source" is "user"
    And the JSON at "preferences.targets.@keys" has 0 items
    And the JSON at "document.targets" does not exist
    And the JSON at "blocks.0.targets" does not exist
    And the JSON at "blocks.0.sentences.0.targets" does not exist
    And the JSON at "blocks.0.sentences.0.words" is 3

  Scenario: Multi-level .targets maps populate across Document, Section, Block, and Sentence with unmeasurable diff omission
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 4.0
      mtld = 80
      nominalization_density = 3.0
      requirement_action_density = 1.5
      prose_comparison = 1.0
      paragraph_length.mean = 6.0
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
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "preferences.files" has 2 items
    And the JSON at "preferences.files.0.source" is "user"
    And the JSON at "preferences.files.1.source" is "project"
    And the JSON at "preferences.targets.mean_sentence_length.value" is 4
    And the JSON at "preferences.targets.mean_sentence_length.source" is "user"
    And the JSON at "preferences.targets.paragraph_length.max.value" is 5
    And the JSON at "preferences.targets.paragraph_length.max.source" is "project"
    And the JSON at "document.targets.mean_sentence_length.target" is 4
    And the JSON at "document.targets.mean_sentence_length.diff" is 0
    And the JSON at "document.targets.mean_sentence_length.source" is "user"
    And the JSON at "document.targets.max_sentence_length.target" is 3
    And the JSON at "document.targets.max_sentence_length.diff" is 2
    And the JSON at "document.targets.max_sentence_length.source" is "project"
    And the JSON at "document.targets.paragraph_length.mean.target" is 6
    And the JSON at "document.targets.paragraph_length.mean.diff" is 0
    And the JSON at "document.targets.paragraph_length.mean.source" is "user"
    And the JSON at "document.targets.paragraph_length.max.target" is 5
    And the JSON at "document.targets.paragraph_length.max.diff" is 3
    And the JSON at "document.targets.paragraph_length.max.source" is "project"
    And the JSON at "document.targets.mtld.target" is 80
    And the JSON at "document.targets.mtld.source" is "user"
    And the JSON at "document.targets.mtld.diff" does not exist
    And the JSON at "document.targets.mean_t_unit_length.target" is 18
    And the JSON at "document.targets.mean_t_unit_length.source" is "project"
    And the JSON at "document.targets.mean_t_unit_length.diff" does not exist
    And the JSON at "document.targets.entity_layer_churn.transition_rate.target" is 0.5
    And the JSON at "document.targets.entity_layer_churn.transition_rate.source" is "project"
    And the JSON at "document.targets.entity_layer_churn.transition_rate.diff" does not exist
    And the JSON at "document.targets.entity_layer_churn.mean_distinct_entities" does not exist
    And the JSON at "sections.0.targets.mean_sentence_length.target" is 4
    And the JSON at "sections.0.targets.mean_sentence_length.diff" is 0
    And the JSON at "sections.0.targets.mean_sentence_length.source" does not exist
    And the JSON at "sections.0.targets.mtld.target" is 80
    And the JSON at "sections.0.targets.mtld.diff" does not exist
    And the JSON at "sections.0.targets.prose_comparison.target" is 1
    And the JSON at "sections.0.targets.prose_comparison.diff" is -1
    And the JSON at "sections.0.targets.max_sentence_length" does not exist
    And the JSON at "sections.0.targets.paragraph_length" does not exist
    And the JSON at "sections.0.targets.nominalization_density" does not exist
    And the JSON at "blocks.0.targets.paragraph_length.max.target" is 5
    And the JSON at "blocks.0.targets.paragraph_length.max.diff" is 3
    And the JSON at "blocks.0.targets.paragraph_length.max.source" does not exist
    And the JSON at "blocks.0.targets.paragraph_length.mean" does not exist
    And the JSON at "blocks.0.targets.prose_comparison.target" is 1
    And the JSON at "blocks.0.targets.prose_comparison.diff" is -1
    And the JSON at "blocks.0.targets.requirement_action_density.target" is 1.5
    And the JSON at "blocks.0.targets.requirement_action_density.diff" does not exist
    And the JSON at "blocks.0.targets.mean_sentence_length" does not exist
    And the JSON at "blocks.1.targets.paragraph_length.max.target" is 5
    And the JSON at "blocks.1.targets.paragraph_length.max.diff" is -1
    And the JSON at "blocks.0.sentences.0.words" is 5
    And the JSON at "blocks.0.sentences.0.targets.max_sentence_length.target" is 3
    And the JSON at "blocks.0.sentences.0.targets.max_sentence_length.diff" is 2
    And the JSON at "blocks.0.sentences.0.targets.max_sentence_length.source" does not exist
    And the JSON at "blocks.0.sentences.0.targets.requirement_action_density.target" is 1.5
    And the JSON at "blocks.0.sentences.0.targets.requirement_action_density.diff" does not exist
    And the JSON at "blocks.0.sentences.1.words" is 3
    And the JSON at "blocks.0.sentences.1.targets.max_sentence_length.target" is 3
    And the JSON at "blocks.0.sentences.1.targets.max_sentence_length.diff" is 0

  Scenario: Document-only target omits .targets on sections, blocks, and sentences
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      paragraph_length.mean = 65
      """
    And a file "doc.md" containing:
      """
      # Title

      Short sentence here.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.targets.paragraph_length.mean.target" is 65
    And the JSON at "document.targets.paragraph_length.mean.diff" is -62
    And the JSON at "document.targets.paragraph_length.max" does not exist
    And the JSON at "sections.0.targets" does not exist
    And the JSON at "blocks.0.targets" does not exist
    And the JSON at "blocks.0.sentences.0.targets" does not exist

  Scenario: JSON diffs use full-precision unrounded math and omit diff on n/a Flesch-Kincaid
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 1.666
      flesch_kincaid_grade = 8.0
      """
    And a file "doc.md" containing:
      """
      One two three four. Five six seven. Eight nine ten.
      """
    And a file "empty.md" containing:
      """
      # Heading only
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.targets.mean_sentence_length.diff" is 1.6673333333333333
    When I run "cogload --json empty.md"
    Then the exit code is 0
    And the JSON at "document.targets.mean_sentence_length.diff" is -1.666
    And the JSON at "document.targets.flesch_kincaid_grade.target" is 8
    And the JSON at "document.targets.flesch_kincaid_grade.diff" does not exist

  Scenario: Sidecar-enabled run populates sentence action_units and block distinct_entities target diffs
    Given the sidecar is installed
    And a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      requirement_action_density = 1.0
      entity_layer_churn.mean_distinct_entities = 2.0
      """
    And a user config file "vocabulary/org.toml" containing:
      """
      [entities]
      "Order Service" = []
      "Billing API" = []
      "Inventory Store" = []
      """
    And a file "doc.md" containing:
      """
      # Flow

      The Order Service validates requests and calls Billing API. Inventory Store records the reservation.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "blocks.0.targets.entity_layer_churn.mean_distinct_entities.target" is 2
    And the JSON at "blocks.0.targets.entity_layer_churn.mean_distinct_entities.diff" is 1
    And the JSON at "blocks.0.sentences.0.targets.requirement_action_density.target" is 1
    And the JSON at "blocks.0.sentences.0.targets.requirement_action_density.diff" is 1
