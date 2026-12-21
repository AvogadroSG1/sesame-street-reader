Feature: update_target_values edits preferences atomically and never redirects a failed change
  A writer sets or removes Target Values in User Preferences or in one Project
  Config. The change is validated whole, and so is the size of the complete
  result, before any byte is written. The file then changes atomically. A
  project edit needs a writable folder, a user edit works with read-only
  projects, and a failed, invalid or denied change leaves every file as it was
  and never falls back to another scope or to the CLI.

  Scenario: The tool is listed with its approved text and write annotations
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host lists the tools
    Then the tool "update_target_values" matches the fixture "update_target_values.tool.json"

  Scenario: The legacy path lists the tool too
    Given the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host lists the tools
    Then the tool "update_target_values" matches the fixture "update_target_values.tool.json"

  Scenario: A project edit changes the file as the CLI would and matches what the CLI then lists
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      list_as_prose = 5.0
      """
    And a file "proj/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 28
      mean_sentence_length = 20.0
      """
    And a file "cli/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 28
      mean_sentence_length = 20.0
      """
    And I run "preferences set --dir cli mean_sentence_length=15 paragraph_length.max=40"
    And the exit code is 0
    And I run "preferences unset --dir cli max_sentence_length"
    And the exit code is 0
    And the MCP server is running with the arguments:
      """
      --writable
      {root}
      """
    And a snapshot of the whole tree is taken
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"project","directory":"{work}/proj","set":{"mean_sentence_length":15,"paragraph_length.max":40},"unset":["max_sentence_length"]}
      """
    Then the tool result is not an error
    And the tool result carries the same compact JSON as structured content and text
    And the raw result is within both limits
    And the JSON at "result.structuredContent.targets.mean_sentence_length.value" is 15
    And the JSON at "result.structuredContent.targets.paragraph_length.max.value" is 40
    And the JSON at "result.structuredContent.targets.list_as_prose.value" is 5
    And the JSON at "result.structuredContent.targets.max_sentence_length" does not exist
    And the JSON at "result.structuredContent.boundary_notices" does not exist
    And the file "proj/.sesame-street-reader/cogload-preferences.toml" has the same bytes as the file "cli/.sesame-street-reader/cogload-preferences.toml"
    And the Target Values equal the CLI "preferences list --json" for "{work}/proj"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: A project edit creates the Project Config where none exists, as the CLI would
    Given an empty directory "proj" exists
    And an empty directory "cli" exists
    And I run "preferences set --dir cli mtld=44 flesch_kincaid_grade=-2.5"
    And the exit code is 0
    And the MCP server is running with the arguments:
      """
      --writable
      {work}/proj
      """
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"project","directory":"{work}/proj","set":{"mtld":44,"flesch_kincaid_grade":-2.5}}
      """
    Then the tool result is not an error
    And the JSON at "result.structuredContent.targets.mtld.value" is 44
    And the JSON at "result.structuredContent.targets.flesch_kincaid_grade.value" is -2.5
    And the JSON at "result.structuredContent.targets.mtld.source" is "project"
    And the JSON at "result.structuredContent.boundary_notices.preferences" contains the path "{work}/proj"
    And the file "proj/.sesame-street-reader/cogload-preferences.toml" has the same bytes as the file "cli/.sesame-street-reader/cogload-preferences.toml"

  Scenario: A user edit changes the file as the CLI would, with every project read-only
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      list_as_prose = 5.0
      mtld = 30.0
      """
    And the second profile's user config file "cogload-preferences.toml" containing:
      """
      [targets]
      list_as_prose = 5.0
      mtld = 30.0
      """
    And a file "proj/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 28
      """
    And I run "preferences set --user mean_sentence_length=15.5" as the second profile
    And I run "preferences unset --user mtld" as the second profile
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/proj
      """
    And a snapshot of the whole tree is taken
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"user","set":{"mean_sentence_length":15.5},"unset":["mtld"]}
      """
    Then the tool result is not an error
    And the tool result carries the same compact JSON as structured content and text
    And the JSON at "result.structuredContent.targets.mean_sentence_length.value" is 15.5
    And the JSON at "result.structuredContent.targets.mean_sentence_length.source" is "user"
    And the JSON at "result.structuredContent.targets.max_sentence_length" does not exist
    And the JSON at "result.structuredContent.boundary_notices" does not exist
    And the user config file "cogload-preferences.toml" has the same bytes as the same file of the second profile
    And the Target Values equal the CLI "preferences list --user --json"
    And the file "proj/.sesame-street-reader/cogload-preferences.toml" contains "max_sentence_length = 28"

  Scenario: A user edit creates User Preferences where none exist
    Given an empty directory "proj" exists
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"user","set":{"mtld":41}}
      """
    Then the tool result is not an error
    And the user config file "cogload-preferences.toml" contains "mtld = 41.0"
    And the Target Values equal the CLI "preferences list --user --json"

  Scenario Outline: A read-only, missing or outside project directory is refused with no write and no redirect
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mtld = 30.0
      """
    And a file "proj/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 28
      """
    And a file "outside/keep.txt" containing:
      """
      keep
      """
    And the MCP server is running with the arguments:
      """
      <flag>
      {work}/proj
      """
    And a snapshot of the whole tree is taken
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"project","directory":"<directory>","set":{"mtld":50}}
      """
    Then the tool result is an error
    And the tool result text contains "<problem>"
    And the tool result text contains "<recovery>"
    And the JSON at "result.structuredContent" does not exist
    And the raw result is within both limits
    And the whole tree is unchanged since the snapshot
    And the server stops cleanly when the host closes stdin

    Examples:
      | flag        | directory           | problem                                     | recovery                          |
      | --read-only | {work}/proj         | outside every folder this server may write. | launch the server with --writable |
      | --writable  | {work}/outside      | outside every folder this server may write. | launch the server with --writable |
      | --writable  | {work}/proj/missing | directory not found.                        | never the directory               |
      | --writable  | {work}/proj/.sesame-street-reader/cogload-preferences.toml | is not a directory | Nothing was written. |

  Scenario: The most specific folder decides, so a read-only folder inside a writable one is refused
    Given an empty directory "repo/app" exists
    And an empty directory "repo/docs" exists
    And the MCP server is running with the arguments:
      """
      --writable
      {work}/repo
      --read-only
      {work}/repo/docs
      """
    And a snapshot of the whole tree is taken
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"project","directory":"{work}/repo/docs","set":{"mtld":50}}
      """
    Then the tool result is an error
    And the tool result text contains "outside every folder this server may write."
    And the tool result text contains "Writable folders:"
    And the whole tree is unchanged since the snapshot
    When the host updates the Target Values with the arguments:
      """
      {"scope":"project","directory":"{work}/repo/app","set":{"mtld":50}}
      """
    Then the tool result is not an error
    And the file "repo/app/.sesame-street-reader/cogload-preferences.toml" contains "mtld = 50.0"
    And the file "repo/docs/.sesame-street-reader/cogload-preferences.toml" does not exist

  Scenario Outline: An invalid request is an error with a recovery hint and nothing is written
    Given a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mtld = 30.0
      """
    And a file "proj/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      max_sentence_length = 28
      """
    And an empty directory "fresh" exists
    And the MCP server is running with the arguments:
      """
      --writable
      {work}/proj
      {work}/fresh
      """
    And a snapshot of the whole tree is taken
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      <arguments>
      """
    Then the tool result is an error
    And the tool result text contains "<problem>"
    And the tool result text contains "<recovery>"
    And the JSON at "result.structuredContent" does not exist
    And the raw result is within both limits
    And the whole tree is unchanged since the snapshot
    And the file "fresh/.sesame-street-reader/cogload-preferences.toml" does not exist

    Examples:
      | arguments                                                                                       | problem                                  | recovery                                 |
      | {"scope":"user","set":{"mtld":50},"unset":["mtld"]}                                             | in both set and unset                    | keep set and unset disjoint              |
      | {"scope":"project","directory":"{work}/fresh","set":{"paragraph_length.max":9},"unset":["paragraph_length"]} | in both set and unset      | keep set and unset disjoint              |
      | {"scope":"project","directory":"{work}/fresh"}                                                  | the change is empty.                     | at least one key in set or unset         |
      | {"scope":"project","directory":"{work}/fresh","set":{},"unset":[]}                              | the change is empty.                     | at least one key in set or unset         |
      | {"scope":"project","directory":"{work}/fresh","set":{"bogus":1}}                               | unknown target                           | Valid keys: clauses_per_t_unit           |
      | {"scope":"project","directory":"{work}/fresh","unset":["bogus"]}                                | unknown target                           | Valid keys: clauses_per_t_unit           |
      | {"scope":"project","directory":"{work}/fresh","set":{"mtld":50,"nominalization_density":101}}  | nominalization_density is outside its valid range | Send numeric values within each key's range |
      | {"scope":"user","set":{"mtld":-1}}                                                              | mtld is outside its valid range          | Nothing was written.                     |
      | {"scope":"user","set":{"max_sentence_length":12.5}}                                             | max_sentence_length must be a whole number | Nothing was written.                   |
      | {"scope":"user","set":{"mtld":"50"}}                                                            | mtld must be a finite number             | Send numeric values within each key's range |
      | {"scope":"user","directory":"{work}/proj","set":{"mtld":50}}                                    | directory is not allowed with scope user | Omit directory                           |
      | {"scope":"project","set":{"mtld":50}}                                                           | directory is required with scope project | Pass the existing directory              |

  Scenario Outline: A link in the write path is refused and the file behind it is untouched
    Given an empty directory "proj" exists
    And a file "secret/real.toml" containing:
      """
      [targets]
      mtld = 40.0
      """
    And an empty directory "<parent>" exists
    And a symbolic link "<link>" pointing to "<target>"
    And the MCP server is running with the arguments:
      """
      --writable
      {work}/proj
      """
    And a snapshot of the whole tree is taken
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"project","directory":"{work}/proj","set":{"mtld":50}}
      """
    Then the tool result is an error
    And the tool result text contains "passes through a link."
    And the tool result text contains "never writes through a link"
    And the whole tree is unchanged since the snapshot
    And the file "secret/real.toml" contains "mtld = 40.0"

    Examples:
      | parent                    | link                                                 | target                          |
      | proj/.sesame-street-reader | proj/.sesame-street-reader/cogload-preferences.toml | {work}/secret/real.toml         |
      | proj                      | proj/cogload-preferences.toml                        | {work}/secret/real.toml         |

  Scenario: A symlinked preferences folder that leaves the grant is refused
    Given an empty directory "proj" exists
    And a file "secret/keep.txt" containing:
      """
      keep
      """
    And a symbolic link "proj/.sesame-street-reader" pointing to "{work}/secret"
    And the MCP server is running with the arguments:
      """
      --writable
      {work}/proj
      """
    And a snapshot of the whole tree is taken
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"project","directory":"{work}/proj","set":{"mtld":50}}
      """
    Then the tool result is an error
    And the tool result text contains "passes through a link."
    And the whole tree is unchanged since the snapshot
    And the file "secret/cogload-preferences.toml" does not exist

  Scenario: A result that cannot fit the limits fails before any write
    Given the long project folder exists
    And the MCP server is running with the arguments:
      """
      --writable
      {deep}
      """
    And a snapshot of the whole tree is taken
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"project","directory":"{deep}","set":{"mean_sentence_length":15,"flesch_kincaid_grade":8,"max_sentence_length":30,"paragraph_length.mean":4,"paragraph_length.max":9,"mtld":50,"nominalization_density":5,"mean_t_unit_length":14,"clauses_per_t_unit":1.5,"requirement_action_density":2,"list_as_prose":3,"entity_layer_churn.mean_distinct_entities":4,"entity_layer_churn.transition_rate":0.5,"prose_comparison":1,"diagrammable_prose":1}}
      """
    Then the tool result is an error
    And the tool result text contains "the Target Values after the change are too large to return within the result limit."
    And the tool result text contains "Nothing changed. Shorten source paths or reduce the resulting settings before retrying."
    And the JSON at "result.structuredContent" does not exist
    And the raw result is within both limits
    And the whole tree is unchanged since the snapshot
    When the host updates the Target Values with the arguments:
      """
      {"scope":"project","directory":"{deep}","set":{"mean_sentence_length":15}}
      """
    Then the tool result is not an error
    And the raw result is within both limits
    And the JSON at "result.structuredContent.targets.mean_sentence_length.value" is 15

  Scenario: --writable-anywhere writes Project Config in a directory outside the startup folder
    Given an empty directory "../anywhere-proj" exists
    And the MCP server is running with the arguments:
      """
      --writable-anywhere
      """
    When the host discovers the server on the 2026-07-28 path
    And the host updates the Target Values with the arguments:
      """
      {"scope":"project","directory":"{root}/anywhere-proj","set":{"mtld":55}}
      """
    Then the tool result is not an error
    And the JSON at "result.structuredContent.targets.mtld.value" is 55
    And the JSON at "result.structuredContent.targets.mtld.source" is "project"
    And the JSON at "result.structuredContent.boundary_notices" does not exist
    And the file "../anywhere-proj/.sesame-street-reader/cogload-preferences.toml" contains "mtld = 55.0"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message
