Feature: list_target_values and list_vocabulary_sets show the settings a writer drafts against
  A writer checks the destination before drafting. list_target_values returns the
  effective Target Values with the file that won each one. list_vocabulary_sets
  returns the active Vocabulary Sets for an explicit directory. Both equal the
  CLI's JSON for the same folder, and both say where a Folder Grant ended a
  settings search. Paths outside the grants are errors, and a list that cannot
  fit the result limits is a short error and never cut JSON.

  Scenario Outline: Both tools are listed with their approved text and read-only annotations
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host lists the tools
    Then the tool "<tool>" matches the fixture "<tool>.tool.json"

    Examples:
      | tool                 |
      | list_target_values   |
      | list_vocabulary_sets |

  Scenario Outline: The legacy path lists both tools too
    Given the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host lists the tools
    Then the tool "<tool>" matches the fixture "<tool>.tool.json"

    Examples:
      | tool                 |
      | list_target_values   |
      | list_vocabulary_sets |

  Scenario Outline: Target Values and winning sources equal preferences list --json for a file and a directory
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      list_as_prose = 5.0
      mean_sentence_length = 30.0
      """
    And a file "proj/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 28
      mean_sentence_length = 20.0
      """
    And a file "proj/runbooks/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 11.0
      """
    And a file "proj/runbooks/doc.md" containing:
      """
      One two three four five six.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {root}
      """
    When the host discovers the server on the 2026-07-28 path
    And the host lists the Target Values of "<path>"
    Then the tool result is not an error
    And the tool result carries the same compact JSON as structured content and text
    And the raw result is within both limits
    And the JSON at "result.structuredContent.targets.mean_sentence_length.value" is 11
    And the JSON at "result.structuredContent.targets.max_sentence_length.value" is 28
    And the JSON at "result.structuredContent.targets.list_as_prose.value" is 5
    And the JSON at "result.structuredContent.boundary_notices" does not exist
    And the Target Values equal the CLI "preferences list --json" for "<path>"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

    Examples:
      | path                        |
      | {work}/proj/runbooks/doc.md |
      | {work}/proj/runbooks        |

  Scenario: A relative path resolves from the startup directory
    Given a file "proj/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 28
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "list_target_values" with the arguments:
      """
      {"path":"proj"}
      """
    Then the tool result is not an error
    And the JSON at "result.structuredContent.targets.max_sentence_length.value" is 28
    And the Target Values equal the CLI "preferences list --json" for "{work}/proj"

  Scenario: A narrow grant reports where the Project Config search stopped
    Given a file "proj/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 28
      mean_sentence_length = 20.0
      """
    And a file "proj/runbooks/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 11.0
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/proj/runbooks
      """
    When the host discovers the server on the 2026-07-28 path
    And the host lists the Target Values of "{work}/proj/runbooks"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.targets.mean_sentence_length.value" is 11
    And the JSON at "result.structuredContent.targets.max_sentence_length" does not exist
    And the JSON at "result.structuredContent.boundary_notices.preferences" contains the path "{work}/proj/runbooks"
    And the JSON at "result.structuredContent.boundary_notices.preferences" contains "CLI may search farther"
    And the JSON at "result.structuredContent.boundary_notices.vocabulary" does not exist
    And the tool result carries the same compact JSON as structured content and text
    When I run "preferences list proj/runbooks --json"
    Then the JSON at "targets.max_sentence_length.value" is 28

  Scenario Outline: Vocabulary Sets equal vocabulary list --json with built-in, user and project sets
    Given a user config file "vocabulary/mine.toml" containing:
      """
      immutable = ["Billing API"]
      """
    And a file "proj/.sesame-street-reader/vocabulary/team.toml" containing:
      """
      immutable = ["Order Service"]
      identifiers = ["order_id"]
      """
    And an empty directory "proj/runbooks" exists
    And the MCP server is running with the arguments:
      """
      --read-only
      {root}
      """
    When the host discovers the server on the 2026-07-28 path
    And the host lists the Vocabulary Sets of "<directory>"
    Then the tool result is not an error
    And the tool result carries the same compact JSON as structured content and text
    And the raw result is within both limits
    And the JSON at "result.structuredContent.boundary_notices" does not exist
    And the Vocabulary Sets equal the CLI "vocabulary list --json" in "<directory>"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

    Examples:
      | directory            |
      | {work}/proj          |
      | {work}/proj/runbooks |

  Scenario: A narrow grant reports where the Vocabulary Set search stopped
    Given a file "proj/.sesame-street-reader/vocabulary/team.toml" containing:
      """
      immutable = ["Order Service"]
      """
    And an empty directory "proj/runbooks" exists
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/proj/runbooks
      """
    When the host discovers the server on the 2026-07-28 path
    And the host lists the Vocabulary Sets of "{work}/proj/runbooks"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.boundary_notices.vocabulary" contains the path "{work}/proj/runbooks"
    And the JSON at "result.structuredContent.boundary_notices.vocabulary" contains "CLI may search farther"
    And the JSON at "result.structuredContent.boundary_notices.preferences" does not exist
    And the tool result text does not contain "Order Service"
    And the tool result text does not contain "team.toml"

  Scenario: A set inside the grant ends the search normally and reports nothing
    Given a file "proj/runbooks/.sesame-street-reader/vocabulary/local.toml" containing:
      """
      immutable = ["Order Service"]
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/proj/runbooks
      """
    When the host discovers the server on the 2026-07-28 path
    And the host lists the Vocabulary Sets of "{work}/proj/runbooks"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.boundary_notices" does not exist

  Scenario Outline: Inputs outside the grants are rejected
    Given an empty directory "repo/docs" exists
    And an empty directory "secret" exists
    And a file "secret/outside.md" containing:
      """
      Secret words.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/repo/docs
      """
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "<tool>" with the argument "<property>" set to the path "<input>"
    Then the tool result is an error
    And the tool result text contains "outside the folder this server may read."
    And the tool result text contains "<recovery>"
    And the JSON at "result.structuredContent" does not exist
    And the raw result is within both limits

    Examples:
      | tool                 | property  | input                          | recovery                                                    |
      | list_target_values   | path      | {work}/secret                  | Pass a path inside a folder the server may read.            |
      | list_target_values   | path      | {work}/repo/docs/../../secret  | Pass a path inside a folder the server may read.            |
      | list_target_values   | path      | secret/outside.md              | Pass a path inside a folder the server may read.            |
      | list_vocabulary_sets | directory | {work}/secret                  | Pass a directory inside a folder the server may read.       |
      | list_vocabulary_sets | directory | {work}/repo/docs/../../secret  | Pass a directory inside a folder the server may read.       |

  Scenario Outline: A link that leaves the grant is rejected
    Given an empty directory "repo/docs" exists
    And an empty directory "secret" exists
    And a file "secret/outside.md" containing:
      """
      Secret words.
      """
    And a symbolic link "repo/docs/<link>" pointing to "<target>"
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/repo/docs
      """
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "<tool>" with the argument "<property>" set to the path "{work}/repo/docs/<link>"
    Then the tool result is an error
    And the tool result text contains "outside the folder this server may read."
    And the JSON at "result.structuredContent" does not exist

    Examples:
      | tool                 | property  | link        | target                  |
      | list_target_values   | path      | escape.md   | ../../secret/outside.md |
      | list_target_values   | path      | dir-escape  | ../../secret            |
      | list_vocabulary_sets | directory | dir-escape  | ../../secret            |

  Scenario: A list that cannot fit the result limits is a short error and never cut JSON
    Given 100 Vocabulary Sets with names of 60 characters in "{work}/proj"
    And the MCP server is running with the arguments:
      """
      --read-only
      {root}
      """
    When the host discovers the server on the 2026-07-28 path
    And the host lists the Vocabulary Sets of "{work}/proj"
    Then the tool result is an error
    And the tool result text contains "the Vocabulary Sets are too large to return within the result limit."
    And the tool result text contains "Inspect the settings locally. Reduce the set count or shorten source paths as applicable."
    And the JSON at "result.structuredContent" does not exist
    And the raw result is within both limits
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message
