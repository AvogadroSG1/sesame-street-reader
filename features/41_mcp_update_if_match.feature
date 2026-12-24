Feature: update_target_values enforces additive if_match precondition and cross-process CLI/MCP serialization
  Callers omitting if_match stay backward-compatible. Callers passing if_match
  bind the write to both the exact User Preferences destination path and its
  exact snapshot (including an absent-file sentinel), fail closed with a
  structured if_match_mismatch refusal and "Nothing was written", preserve exact
  TOML precision on round-trips, and serialize cooperating CLI and MCP writers
  across real OS processes.

  Scenario: Non-calibration callers omitting if_match remain 100% backward-compatible
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"user","set":{"mean_sentence_length":16.0}}
      """
    Then the tool result is not an error
    And the user config file "cogload-preferences.toml" contains "mean_sentence_length = 16.0"

  Scenario: Exact precision round-trip and atomic set-only merge preserve untouched leaves
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      nominalization_density = 4.5
      """
    And I capture the User Preferences if_match token
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the captured if_match token and arguments:
      """
      {"scope":"user","set":{"prose_comparison":0.00125,"max_sentence_length":18}}
      """
    Then the tool result is not an error
    And the user config file "cogload-preferences.toml" contains "prose_comparison = 0.00125"
    And the user config file "cogload-preferences.toml" contains "max_sentence_length = 18"
    And the user config file "cogload-preferences.toml" contains "nominalization_density = 4.5"

  Scenario: Absent-to-created sentinel, stale snapshot, and retargeted destination fail closed with structured code
    Given I capture the User Preferences if_match token
    And I run "preferences set mean_sentence_length=15"
    And the exit code is 0
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the captured if_match token and arguments:
      """
      {"scope":"user","set":{"max_sentence_length":18}}
      """
    Then the tool result is an error
    And the JSON at "result.structuredContent.code" is "if_match_mismatch"
    And the JSON at "result.structuredContent.stale_preview" is true
    And the tool result text contains "Nothing was written"
    And the tool result and server stderr do not contain the captured if_match token
    And the user config file "cogload-preferences.toml" contains "mean_sentence_length = 15.0"
    And the user config file "cogload-preferences.toml" does not contain "max_sentence_length"
    When I capture a retargeted if_match token from another User Preferences directory
    And the host updates the Target Values with the retargeted if_match token and arguments:
      """
      {"scope":"user","set":{"max_sentence_length":18}}
      """
    Then the tool result is an error
    And the JSON at "result.structuredContent.code" is "if_match_mismatch"
    And the JSON at "result.structuredContent.stale_preview" is true
    And the tool result text contains "Nothing was written"
    And the user config file "cogload-preferences.toml" does not contain "max_sentence_length"

  Scenario: Real multi-process cooperating CLI and MCP writers preserve distinct leaves without silent overwrite
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      nominalization_density = 4.5
      """
    And I capture the User Preferences if_match token
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And a real CLI subprocess runs "preferences set mean_sentence_length=15" concurrently with the MCP server updating max_sentence_length to 18 using the captured if_match token
    Then the concurrent CLI and MCP write outcome preserves nominalization_density = 4.5 and mean_sentence_length = 15.0 with valid TOML and strict if_match semantics
