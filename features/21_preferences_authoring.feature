Feature: Non-interactive preferences init, set, and unset CLI
  Users and AI agents initialize, update, and remove User Preferences and
  folder-level Project Config files via non-interactive, flag-driven commands.

  Scenario: preferences init creates a valid placeholder-only User Preferences template
    When I run "preferences init"
    Then the exit code is 0
    And stdout contains "wrote "
    And stdout contains "cogload-preferences.toml"
    And the user config file "cogload-preferences.toml" exists
    And the user config file "cogload-preferences.toml" contains "[targets]"
    And the user config file "cogload-preferences.toml" contains "<float>"
    And the user config file "cogload-preferences.toml" contains "<int>"
    And the user config file "cogload-preferences.toml" contains "mean_sentence_length"
    And the user config file "cogload-preferences.toml" contains "paragraph_length"
    And the user config file "cogload-preferences.toml" contains "entity_layer_churn"
    And the user config file "cogload-preferences.toml" contains "diagrammable_prose"
    And the user config file "cogload-preferences.toml" does not contain "= 18"
    And the user config file "cogload-preferences.toml" does not contain "= 65"
    When I run "preferences list --user --json"
    Then the exit code is 0
    And the JSON at "files" has 1 item
    And the JSON at "targets.@keys" has 0 items

  Scenario: preferences init keeps an existing file untouched and reports on stderr
    Given a file ".sesame-street-reader/cogload-preferences.toml" containing:
      """
      # keep me verbatim
      [targets]
      mean_sentence_length = 18
      """
    When I run "preferences init --dir ."
    Then the exit code is 0
    And stderr contains "kept "
    And stderr contains "cogload-preferences.toml"
    And the file ".sesame-street-reader/cogload-preferences.toml" equals:
      """
      # keep me verbatim
      [targets]
      mean_sentence_length = 18
      """

  Scenario: preferences init respects hidden default vs --visible and rejects hidden collision
    Given an empty directory "hidden-dir" exists
    And an empty directory "visible-dir" exists
    When I run "preferences init --dir hidden-dir"
    Then the exit code is 0
    And stdout contains "wrote "
    And the file "hidden-dir/.sesame-street-reader/cogload-preferences.toml" exists
    And the file "hidden-dir/cogload-preferences.toml" does not exist
    When I run "preferences init --dir hidden-dir --visible"
    Then the exit code is 1
    And stderr contains the path ".sesame-street-reader/cogload-preferences.toml"
    And the file "hidden-dir/cogload-preferences.toml" does not exist
    When I run "preferences init --dir visible-dir --visible"
    Then the exit code is 0
    And stdout contains "wrote "
    And the file "visible-dir/cogload-preferences.toml" exists
    And the file "visible-dir/.sesame-street-reader/cogload-preferences.toml" does not exist
    When I run "preferences init --dir visible-dir"
    Then the exit code is 0
    And stderr contains "kept "
    And the file "visible-dir/.sesame-street-reader/cogload-preferences.toml" does not exist

  Scenario: preferences set writes deterministic canonical TOML to User Preferences and Project Config
    Given an empty directory "docs" exists
    When I run "preferences set mean_sentence_length=18.5 max_sentence_length=28 paragraph_length.mean=65 paragraph_length.max=90 entity_layer_churn.transition_rate=0.35"
    Then the exit code is 0
    And stdout contains "updated "
    And the user config file "cogload-preferences.toml" contains "[targets]"
    And the user config file "cogload-preferences.toml" contains "[targets.paragraph_length]"
    And the user config file "cogload-preferences.toml" contains "[targets.entity_layer_churn]"
    When I run "preferences list --user --json"
    Then the exit code is 0
    And the JSON at "targets.mean_sentence_length.value" is 18.5
    And the JSON at "targets.max_sentence_length.value" is 28
    And the JSON at "targets.paragraph_length.mean.value" is 65
    And the JSON at "targets.paragraph_length.max.value" is 90
    And the JSON at "targets.entity_layer_churn.transition_rate.value" is 0.35
    When I run "preferences set --dir docs --visible mtld=80"
    Then the exit code is 0
    And stdout contains "updated "
    And the file "docs/cogload-preferences.toml" exists
    And the file "docs/.sesame-street-reader/cogload-preferences.toml" does not exist
    When I run "preferences set --dir docs prose_comparison=1.25"
    Then the exit code is 0
    And the file "docs/cogload-preferences.toml" contains "prose_comparison"
    And the file "docs/cogload-preferences.toml" contains "mtld"
    And the file "docs/.sesame-street-reader/cogload-preferences.toml" does not exist

  Scenario: preferences set validates all key=value pairs atomically leaving disk untouched on error
    Given a file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 20
      """
    When I run "preferences set --dir . mtld=75 max_sentence_length=28.0"
    Then the exit code is 2
    And the file "cogload-preferences.toml" equals:
      """
      [targets]
      mean_sentence_length = 20
      """
    When I run "preferences set --dir . paragraph_length=60"
    Then the exit code is 2
    When I run "preferences set --dir . mean_sentence_length=18 mean_sentence_length=19"
    Then the exit code is 2
    When I run "preferences set --dir . nominalization_density=101"
    Then the exit code is 2
    When I run "preferences set --dir . mean_sentence_length=nan"
    Then the exit code is 2
    When I run "preferences set --dir . badpair"
    Then the exit code is 2
    And the file "cogload-preferences.toml" equals:
      """
      [targets]
      mean_sentence_length = 20
      """

  Scenario: preferences set fails fast on --visible when hidden exists or when both exist
    Given a file "both/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      mtld = 80
      """
    And a file "both/cogload-preferences.toml" containing:
      """
      [targets]
      mtld = 90
      """
    And a file "hidden-only/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      mtld = 80
      """
    When I run "preferences set --dir both mtld=70"
    Then the exit code is 1
    And stderr contains the path ".sesame-street-reader/cogload-preferences.toml"
    And stderr contains "cogload-preferences.toml"
    When I run "preferences set --dir hidden-only --visible mtld=70"
    Then the exit code is 1
    And stderr contains the path ".sesame-street-reader/cogload-preferences.toml"
    And the file "hidden-only/cogload-preferences.toml" does not exist

  Scenario: preferences unset removes leaves, composite parents, and --all while keeping empty file
    Given a file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 18
      mtld = 80

      [targets.paragraph_length]
      mean = 65
      max = 90

      [targets.entity_layer_churn]
      mean_distinct_entities = 3
      transition_rate = 0.35
      """
    When I run "preferences unset --dir . paragraph_length mean_sentence_length"
    Then the exit code is 0
    And stdout contains "updated "
    And the file "cogload-preferences.toml" does not contain "paragraph_length"
    And the file "cogload-preferences.toml" does not contain "mean_sentence_length"
    And the file "cogload-preferences.toml" contains "mtld"
    When I run "preferences unset --dir . mean_sentence_length"
    Then the exit code is 0
    And stdout contains "unchanged"
    When I run "preferences unset --dir . --all"
    Then the exit code is 0
    And stdout contains "updated "
    And the file "cogload-preferences.toml" exists
    And the file "cogload-preferences.toml" does not contain "mtld"
    And the file "cogload-preferences.toml" does not contain "entity_layer_churn"
    When I run "preferences list --json"
    Then the exit code is 0
    And the JSON at "files" has 1 item
    And the JSON at "targets.@keys" has 0 items
    When I run "preferences unset --user mtld"
    Then the exit code is 0
    And stdout contains "unchanged"
    And the user config file "cogload-preferences.toml" does not exist

  Scenario: preferences unset rejects conflicting flags and unknown keys with exit 2
    When I run "preferences unset --all mtld"
    Then the exit code is 2
    When I run "preferences unset"
    Then the exit code is 2
    When I run "preferences unset unknown_metric"
    Then the exit code is 2

  Scenario: --dir reachability guard rejects non-Git HOME and User Preferences dir with exit 2
    Given a file "doc.md" containing:
      """
      Not a directory.
      """
    When I run "preferences init --dir .."
    Then the exit code is 2
    And stderr contains "--user"
    When I run "preferences set --dir .. mtld=80"
    Then the exit code is 2
    And stderr contains "--user"
    When I run "preferences unset --dir .. mtld"
    Then the exit code is 2
    And stderr contains "--user"
    When I run "preferences init --dir ../config/sesame-street-reader"
    Then the exit code is 2
    And stderr contains "--user"
    When I run "preferences init --dir missing-dir"
    Then the exit code is 1
    When I run "preferences init --dir doc.md"
    Then the exit code is 1
    When I run "preferences init --user --dir ."
    Then the exit code is 2
    When I run "preferences init --visible"
    Then the exit code is 2

  Scenario: --dir allows HOME when HOME contains a .git marker
    Given a home file ".git/HEAD" containing:
      """
      ref: refs/heads/main
      """
    When I run "preferences init --dir .."
    Then the exit code is 0
    And stdout contains "wrote "

  Scenario: Unknown preferences subcommand exits 2
    When I run "preferences frobnicate"
    Then the exit code is 2
    And stderr contains "frobnicate"
