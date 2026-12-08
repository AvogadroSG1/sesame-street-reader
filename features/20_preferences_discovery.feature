Feature: Layered metric preferences discovery, validation, and listing
  User Preferences live in <config dir>/sesame-street-reader/cogload-preferences.toml.
  Project Config files live in any folder as either .sesame-street-reader/cogload-preferences.toml
  (hidden) or cogload-preferences.toml (visible). Ancestors cascade top-down one leaf key
  at a time within the nearest .git boundary or strictly below $HOME; outside both,
  only the starting directory is inspected.

  Scenario: An unconfigured workspace reports zero targets
    When I run "preferences list"
    Then the exit code is 0
    And stdout contains "No targets configured."
    When I run "preferences list --json"
    Then the exit code is 0
    And the JSON at "files" has 0 items
    And the JSON at "targets.@keys" has 0 items

  Scenario: Empty and all-commented preference files are valid and contribute zero targets
    Given a user config file "cogload-preferences.toml" containing:
      """
      # User comments only
      """
    And a file ".sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      [targets.paragraph_length]
      """
    When I run "preferences list"
    Then the exit code is 0
    And stdout contains "No targets configured."
    And stdout contains "cogload-preferences.toml"
    When I run "preferences list --json"
    Then the exit code is 0
    And the JSON at "files" has 2 items
    And the JSON at "files.0.source" is "user"
    And the JSON at "files.1.source" is "project"
    And the JSON at "targets.@keys" has 0 items

  Scenario: User and multi-level Project Configs merge leaf-by-leaf across all 15 keys
    Given a file ".git/HEAD" containing:
      """
      ref: refs/heads/main
      """
    And a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 20
      flesch_kincaid_grade = -1.5
      mtld = 80
      paragraph_length.mean = 65
      entity_layer_churn.mean_distinct_entities = 3.0
      """
    And a file ".sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 18
      max_sentence_length = 28
      nominalization_density = 5
      mean_t_unit_length = 18
      clauses_per_t_unit = 1.6
      requirement_action_density = 1.5
      list_as_prose = 10
      prose_comparison = 1.0
      diagrammable_prose = 0.5

      [targets.paragraph_length]
      max = 100
      """
    And a file "docs/guides/cogload-preferences.toml" containing:
      """
      [targets]
      paragraph_length.max = 90

      [targets.entity_layer_churn]
      transition_rate = 0.35
      """
    And a file "docs/guides/doc.md" containing:
      """
      Short guide text.
      """
    When I run "preferences list --json docs/guides/doc.md"
    Then the exit code is 0
    And the JSON at "files" has 3 items
    And the JSON at "files.0.source" is "user"
    And the JSON at "files.1.source" is "project"
    And the JSON at "files.2.source" is "project"
    And the JSON at "targets.mean_sentence_length.value" is 18
    And the JSON at "targets.mean_sentence_length.source" is "project"
    And the JSON at "targets.flesch_kincaid_grade.value" is -1.5
    And the JSON at "targets.flesch_kincaid_grade.source" is "user"
    And the JSON at "targets.max_sentence_length.value" is 28
    And the JSON at "targets.max_sentence_length.source" is "project"
    And the JSON at "targets.paragraph_length.mean.value" is 65
    And the JSON at "targets.paragraph_length.mean.source" is "user"
    And the JSON at "targets.paragraph_length.max.value" is 90
    And the JSON at "targets.paragraph_length.max.source" is "project"
    And the JSON at "targets.mtld.value" is 80
    And the JSON at "targets.mtld.source" is "user"
    And the JSON at "targets.nominalization_density.value" is 5
    And the JSON at "targets.mean_t_unit_length.value" is 18
    And the JSON at "targets.clauses_per_t_unit.value" is 1.6
    And the JSON at "targets.requirement_action_density.value" is 1.5
    And the JSON at "targets.list_as_prose.value" is 10
    And the JSON at "targets.entity_layer_churn.mean_distinct_entities.value" is 3
    And the JSON at "targets.entity_layer_churn.mean_distinct_entities.source" is "user"
    And the JSON at "targets.entity_layer_churn.transition_rate.value" is 0.35
    And the JSON at "targets.entity_layer_churn.transition_rate.source" is "project"
    And the JSON at "targets.prose_comparison.value" is 1
    And the JSON at "targets.diagrammable_prose.value" is 0.5
    When I run "preferences list docs/guides"
    Then the exit code is 0
    And stdout contains "METRIC"
    And stdout contains "TARGET VALUE"
    And stdout contains "SOURCE"
    And stdout contains "PATH"
    And stdout contains "mean_sentence_length"
    And stdout contains "paragraph_length.mean"
    And stdout contains "paragraph_length.max"
    And stdout contains "user preferences"
    And stdout contains "project config"
    And stdout contains the path "docs/guides/cogload-preferences.toml"
    When I run "preferences list --user --json"
    Then the exit code is 0
    And the JSON at "files" has 1 item
    And the JSON at "files.0.source" is "user"
    And the JSON at "targets.mean_sentence_length.value" is 20
    And the JSON at "targets.mean_sentence_length.source" is "user"
    And the JSON at "targets.paragraph_length.max" does not exist

  Scenario: Git directory ceiling stops after the nearest .git folder
    Given a file "outer/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 99
      """
    And a file "outer/project/.git/HEAD" containing:
      """
      ref: refs/heads/main
      """
    And a file "outer/project/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 30
      """
    And a file "outer/project/sub/doc.md" containing:
      """
      Inside git repo.
      """
    When I run "preferences list --json outer/project/sub/doc.md"
    Then the exit code is 0
    And the JSON at "files" has 1 item
    And the JSON at "targets.max_sentence_length.value" is 30
    And the JSON at "targets.mean_sentence_length" does not exist

  Scenario: Git worktree file ceiling stops after the nearest .git file
    Given a file "outer/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 99
      """
    And a file "outer/worktree/.git" containing:
      """
      gitdir: /tmp/fake-gitdir
      """
    And a file "outer/worktree/sub/doc.md" containing:
      """
      Inside git worktree.
      """
    When I run "preferences list --json outer/worktree/sub/doc.md"
    Then the exit code is 0
    And the JSON at "files" has 0 items
    And the JSON at "targets.mean_sentence_length" does not exist

  Scenario: Outside Git under HOME stops before HOME and ignores home-level configs
    Given a home file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 42
      """
    And a home file ".sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 50
      """
    And an empty directory "sub" exists
    When I run "preferences list --json sub"
    Then the exit code is 0
    And the JSON at "files" has 0 items
    And the JSON at "targets.@keys" has 0 items

  Scenario: Outside Git and outside HOME inspects only the starting directory plus User Preferences
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mtld = 80
      """
    And a file "outer/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 99
      """
    And a file "outer/sub/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 28
      """
    And a file "outer/sub/doc.md" containing:
      """
      Outside HOME and Git.
      """
    And the environment variable "HOME" is "/nonexistent-home"
    And the environment variable "USERPROFILE" is "/nonexistent-home"
    When I run "preferences list --json outer/sub/doc.md"
    Then the exit code is 0
    And the JSON at "files" has 2 items
    And the JSON at "files.0.source" is "user"
    And the JSON at "files.1.source" is "project"
    And the JSON at "targets.mtld.value" is 80
    And the JSON at "targets.max_sentence_length.value" is 28
    And the JSON at "targets.mean_sentence_length" does not exist

  Scenario: User Preferences file is never double-loaded as a Project Config
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 22
      """
    And a home file "config/sesame-street-reader/sub/doc.md" containing:
      """
      Document under config directory.
      """
    When I run "preferences list --json ../config/sesame-street-reader/sub/doc.md"
    Then the exit code is 0
    And the JSON at "files" has 1 item
    And the JSON at "files.0.source" is "user"
    And the JSON at "targets.mean_sentence_length.value" is 22
    And the JSON at "targets.mean_sentence_length.source" is "user"

  Scenario: Same-folder hidden and visible preference files fail fast naming both
    Given a file ".sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 18
      """
    And a file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 20
      """
    When I run "preferences list"
    Then the exit code is 1
    And stderr contains the path ".sesame-street-reader/cogload-preferences.toml"
    And stderr contains "cogload-preferences.toml"

  Scenario Outline: Strict TOML validation rejects invalid keys, types, and bounds
    Given a file "cogload-preferences.toml" containing:
      """
      <toml>
      """
    When I run "preferences list"
    Then the exit code is 1
    And stderr contains "cogload-preferences.toml"

    Examples:
      | toml                                                 |
      | mode = "override"                                    |
      | targets.unknown_metric = 10                          |
      | targets.Mean_Sentence_Length = 18                    |
      | Targets.mean_sentence_length = 18                    |
      | targets.max_sentence_length = 28.0                   |
      | targets.paragraph_length.max = 90.5                  |
      | targets.mean_sentence_length = -1                    |
      | targets.nominalization_density = 101                 |
      | targets.list_as_prose = -0.1                         |
      | targets.entity_layer_churn.transition_rate = 1.5     |
      | targets.mean_sentence_length = nan                   |
      | targets.mean_sentence_length = inf                   |
      | targets.paragraph_length = 60                        |
      | targets.entity_layer_churn = 2.0                     |
      | targets.mean_sentence_length = "18"                  |

  Scenario: Malformed TOML syntax fails fast naming the file
    Given a file "cogload-preferences.toml" containing:
      """
      [targets
      mean_sentence_length = 18
      """
    When I run "preferences list"
    Then the exit code is 1
    And stderr contains "cogload-preferences.toml"

  Scenario: CLI flag and argument errors exit 2 and missing paths exit 1
    When I run "preferences list --user ."
    Then the exit code is 2
    When I run "preferences list a b"
    Then the exit code is 2
    When I run "preferences list --bogus"
    Then the exit code is 2
    When I run "preferences list does-not-exist.md"
    Then the exit code is 1
