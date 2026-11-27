Feature: Entity / Layer Churn
  Entity / Layer Churn measures Distinct Entities per Prose Block and Churn
  Transitions between consecutive Entity-bearing Sentences using Vocabulary
  Set [entities] (highest precedence), offline-pinned GLiNER, and spaCy
  grammatical subject alignment (nsubj_span). Zero-entity Sentences are
  skipped without breaking adjacency, and blocks with fewer than two
  Entity-bearing Sentences report Transition Rate as too short.

  Background:
    Given a user config file "vocabulary/org.toml" containing:
      """
      entity_ignore = ["data", "alerts"]

      [entities]
      "Knowledge Layer" = ["KL"]
      "Trust Layer" = ["TL"]
      "Slack" = []
      """
    And a file "doc.md" containing:
      """
      # Alpha

      KL indexes data. It runs fast. Knowledge Layer updates TL.

      Slack sends alerts.

      # Beta

      Knowledge Layer calls Trust Layer. Trust Layer notifies Slack. Slack alerts KL.
      """

  Scenario: Vocabulary precedence, alias folding, nsubj primary entity, and too short blocks
    Given the sidecar is installed
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.entity_layer_churn.status" is "ok"
    And the JSON at "document.entity_layer_churn.mean_distinct_entities" is 2
    And the JSON at "document.entity_layer_churn.max_distinct_entities" is 3
    And the JSON at "document.entity_layer_churn.transitions" is 2
    And the JSON at "document.entity_layer_churn.transition_status" is "ok"
    And the JSON at "document.entity_layer_churn.transition_rate" is 0.5
    And the JSON at "document.entity_layer_churn.densest_entities_block.distinct_entities" is 3
    And the JSON at "document.entity_layer_churn.densest_entities_block.line" is 9
    And the JSON at "document.entity_layer_churn.most_transitions_block.transitions" is 2
    And the JSON at "document.entity_layer_churn.most_transitions_block.line" is 9
    And the JSON at "blocks.0.entity_layer_churn.distinct_entities" is 2
    And the JSON at "blocks.0.entity_layer_churn.transitions" is 0
    And the JSON at "blocks.0.entity_layer_churn.transition_status" is "ok"
    And the JSON at "blocks.0.entity_layer_churn.transition_rate" is 0
    And the JSON at "blocks.0.sentences.0.primary_entity" is "Knowledge Layer"
    And the JSON at "blocks.0.sentences.1.primary_entity" does not exist
    And the JSON at "blocks.0.sentences.2.primary_entity" is "Knowledge Layer"
    And the JSON at "blocks.1.entity_layer_churn.distinct_entities" is 1
    And the JSON at "blocks.1.entity_layer_churn.transition_status" is "too short"
    And the JSON at "blocks.1.entity_layer_churn.transition_rate" does not exist
    And the JSON at "blocks.2.entity_layer_churn.distinct_entities" is 3
    And the JSON at "blocks.2.entity_layer_churn.transitions" is 2
    And the JSON at "blocks.2.entity_layer_churn.transition_rate" is 1
    And the JSON at "sections.0.entity_layer_churn.transition_status" is "ok"
    And the JSON at "sections.0.entity_layer_churn.transition_rate" is 0
    And the JSON at "sections.1.entity_layer_churn.transition_rate" is 1

  Scenario: The table shows Entity / Layer Churn and worst-offender Prose Block
    Given the sidecar is installed
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "Entity / Layer Churn"
    And stdout contains "line 9"

  Scenario: Missing GLiNER marks only Entity / Layer Churn unavailable while spaCy metrics run
    Given the sidecar is installed
    And the environment variable "SESAME_MODEL_CACHE" is ""
    And the environment variable "HF_HOME" is "/nonexistent/hf-cache"
    And the environment variable "HF_HUB_CACHE" is "/nonexistent/hf-cache"
    And the environment variable "HUGGINGFACE_HUB_CACHE" is "/nonexistent/hf-cache"
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.mean_t_unit_length.status" is "ok"
    And the JSON at "document.clauses_per_t_unit.status" is "ok"
    And the JSON at "document.requirement_action_density.status" is "ok"
    And the JSON at "document.list_as_prose.status" is "ok"
    And the JSON at "document.entity_layer_churn.status" is "unavailable"
    And the JSON at "document.entity_layer_churn.transition_rate" does not exist

  Scenario: Without the sidecar Entity / Layer Churn is unavailable while pure-Go metrics run
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.words" is 25
    And the JSON at "document.entity_layer_churn.status" is "unavailable"
    And the JSON at "document.entity_layer_churn.transition_rate" does not exist

  Scenario: Entity matching uses full Unicode case folding for İstanbul
    Given the sidecar is installed
    And a user config file "vocabulary/org.toml" containing:
      """
      entity_ignore = ["Istanbul"]

      [entities]
      "İstanbul Gateway" = ["İstanbul"]
      """
    And a file "unicode_fold.md" containing:
      """
      İstanbul routes traffic. i̇stanbul logs requests.
      """
    When I run "cogload --json unicode_fold.md"
    Then the exit code is 0
    And the JSON at "blocks.0.entity_layer_churn.distinct_entities" is 1
    And the JSON at "blocks.0.entity_layer_churn.transitions" is 0
    And the JSON at "blocks.0.sentences.0.primary_entity" is "İstanbul Gateway"
    And the JSON at "blocks.0.sentences.1.primary_entity" is "İstanbul Gateway"

  Scenario: Adjacent Code Spans do not leak CODE placeholder entities
    Given the sidecar is installed
    And a file "adjacent_code.md" containing:
      """
      The `api`Gateway service forwards traffic to Slack.
      """
    When I run "cogload --json adjacent_code.md"
    Then the exit code is 0
    And the JSON at "blocks.0.entity_layer_churn.distinct_entities" is 1
    And the JSON at "blocks.0.sentences.0.primary_entity" is "Slack"

  Scenario: SESAME_MODEL_CACHE overrides ambient Hugging Face cache
    Given the sidecar is installed
    And the environment variable "SESAME_MODEL_CACHE" is "/nonexistent/model-cache"
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.mean_t_unit_length.status" is "ok"
    And the JSON at "document.entity_layer_churn.status" is "unavailable"
    And the JSON at "document.entity_layer_churn.transition_rate" does not exist
