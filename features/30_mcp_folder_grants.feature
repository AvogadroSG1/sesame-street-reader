Feature: sesame-street-reader mcp shares only the folders a user grants
  A user launches `sesame-street-reader mcp` with read-only and writable
  Folder Grants. The server reads inside them and nowhere else. Settings
  searches stop at the governing folder and say so. The same call measures
  inline text, and every limit is checked before the Sidecar starts.

  Scenario Outline: A bad argument stops startup with exit 2 and an empty stdout
    When I run "mcp <arguments>"
    Then the exit code is 2
    And stdout is empty
    And stderr contains "<problem>"

    Examples:
      | arguments                          | problem                 |
      | --bogus                            | unknown flag            |
      | --read-only=/x                     | --flag=value            |
      | unexpected                         | unexpected argument     |
      | --read-only /x --bogus             | unknown flag            |
      | --host pi                          | unknown flag            |
      | --read-only relative-folder        | not an absolute path    |
      | --writable-anywhere --read-only /x | cannot be combined      |
      | --writable-anywhere --writable     | cannot be combined      |
      | --writable-anywhere /x             | unexpected argument     |
      | --writable-anywhere --writable-anywhere | may appear only once |

  Scenario: Help prints the folder syntax and exits 0
    When I run "mcp --help"
    Then the exit code is 0
    And stdout contains "--read-only"
    And stdout contains "--writable"
    And stdout contains "--writable-anywhere"

  Scenario: Several folders with spaces, repeated markers and both lists
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "Team Docs/plan.md" containing:
      """
      One two three.
      """
    And a file "notes/n.md" containing:
      """
      One two three.
      """
    And a file "Team Drafts/draft.md" containing:
      """
      One two three.
      """
    And a file "start.md" containing:
      """
      One two three.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/Team Docs
      --writable
      {work}/Team Drafts
      --read-only
      {work}/notes
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "{work}/Team Docs/plan.md"
    Then the tool result is not an error
    When the host measures the path "{work}/Team Drafts/draft.md"
    Then the tool result is not an error
    When the host measures the path "notes/n.md"
    Then the tool result is not an error
    When the host measures the path "start.md"
    Then the tool result is an error
    And the tool result text contains "path is outside the folder this server may read."
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: Empty folder groups read only under the startup directory
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "doc.md" containing:
      """
      One two three.
      """
    And a file "../outside.md" containing:
      """
      One two three.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      --writable
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "doc.md"
    Then the tool result is not an error
    When the host measures the path "../outside.md"
    Then the tool result is an error
    And the tool result text contains "outside the folder this server may read"

  Scenario: --writable-anywhere reads outside the startup folder with no boundary notices
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "../outside.md" containing:
      """
      One two three.
      """
    And the MCP server is running with the arguments:
      """
      --writable-anywhere
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "../outside.md"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.boundary_notices" does not exist
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: SESAME_MCP_WRITABLE_ANYWHERE=true with empty folder groups enables anywhere access
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And the environment variable "SESAME_MCP_WRITABLE_ANYWHERE" is "true"
    And a file "../outside.md" containing:
      """
      One two three.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      --writable
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "../outside.md"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.boundary_notices" does not exist
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: SESAME_MCP_WRITABLE_ANYWHERE=false with empty folder groups keeps the default read-only grant
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And the environment variable "SESAME_MCP_WRITABLE_ANYWHERE" is "false"
    And a file "doc.md" containing:
      """
      One two three.
      """
    And a file "../outside.md" containing:
      """
      One two three.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      --writable
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "doc.md"
    Then the tool result is not an error
    When the host measures the path "../outside.md"
    Then the tool result is an error
    And the tool result text contains "outside the folder this server may read"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: --writable-anywhere takes precedence over SESAME_MCP_WRITABLE_ANYWHERE=false
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And the environment variable "SESAME_MCP_WRITABLE_ANYWHERE" is "false"
    And a file "../outside.md" containing:
      """
      One two three.
      """
    And the MCP server is running with the arguments:
      """
      --writable-anywhere
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "../outside.md"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.boundary_notices" does not exist
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario Outline: A path outside every grant is rejected before any setup
    Given a recording Sidecar interpreter
    And a file "proj/doc.md" containing:
      """
      One two three.
      """
    And a file "outside.md" containing:
      """
      One two three.
      """
    And a file "proj-copy/doc.md" containing:
      """
      One two three.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/proj
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "<path>"
    Then the tool result is an error
    And the tool result text contains "path is outside the folder this server may read."
    And the tool result text contains "Pass a path inside a folder the server may read, or pass the Markdown as text."
    And the tool result text contains the path "{work}/proj"
    And the Sidecar was not started
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

    Examples:
      | path                         |
      | outside.md                   |
      | proj/../outside.md           |
      | ../repo/outside.md           |
      | proj-copy/doc.md             |
      | {work}/outside.md            |
      | {root}                       |

  Scenario: A path inside the grant starts the Sidecar, so the checks above prove something
    Given a recording Sidecar interpreter
    And a file "proj/doc.md" containing:
      """
      One two three.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/proj
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "proj/doc.md"
    Then the tool result is not an error
    And the Sidecar was started

  Scenario Outline: A link that leaves the grant is rejected before any setup
    Given a recording Sidecar interpreter
    And a file "outside.md" containing:
      """
      secret words here.
      """
    And a file "proj/doc.md" containing:
      """
      One two three.
      """
    And a symbolic link "proj/escape.md" pointing to "../outside.md"
    And a symbolic link "proj/absolute.md" pointing to "{work}/outside.md"
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/proj
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "<path>"
    Then the tool result is an error
    And the tool result text contains "path is outside the folder this server may read."
    And the Sidecar was not started
    And stdout does not contain "secret"

    Examples:
      | path             |
      | proj/escape.md   |
      | proj/absolute.md |

  Scenario: The most specific grant governs access and the settings search
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "repo/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 8
      """
    And a file "repo/docs/guide.md" containing:
      """
      One two three four five six.
      """
    And a file "repo/app/app.md" containing:
      """
      One two three four five six.
      """
    And a file "repo-copy/guide.md" containing:
      """
      One two three.
      """
    And the MCP server is running with the arguments:
      """
      --writable
      {work}/repo
      --read-only
      {work}/repo/docs
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "repo/docs/guide.md"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.boundary_notices.preferences" contains the path "{work}/repo/docs"
    And the JSON at "result.structuredContent.document.targets.mean_sentence_length" does not exist
    When the host measures the path "repo/app/app.md"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.boundary_notices.preferences" contains the path "{work}/repo"
    And the JSON at "result.structuredContent.document.targets.mean_sentence_length.target" is 8
    When the host measures the path "repo-copy/guide.md"
    Then the tool result is an error
    And the tool result text contains "outside the folder this server may read"

  Scenario: The host's roots never enlarge access
    Given a recording Sidecar interpreter
    And a file "outside.md" containing:
      """
      One two three.
      """
    And a file "proj/doc.md" containing:
      """
      One two three.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/proj
      """
    When the host initializes with the roots capability
    And the host measures the path "outside.md"
    Then the tool result is an error
    And the Sidecar was not started
    And the server stops cleanly when the host closes stdin
    And the server never asked the host for roots

  Scenario: A grant that shortens the settings search is reported and matches the CLI
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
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
      # Rollback

      One two three four five six. Seven eight nine ten eleven twelve.
      """
    And a file "ref/runbooks/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 11.0
      """
    And a file "ref/runbooks/doc.md" containing:
      """
      # Rollback

      One two three four five six. Seven eight nine ten eleven twelve.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/proj/runbooks
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "proj/runbooks/doc.md"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.document.targets.mean_sentence_length.target" is 11
    And the JSON at "result.structuredContent.document.targets.max_sentence_length" does not exist
    And the JSON at "result.structuredContent.boundary_notices.preferences" contains the path "{work}/proj/runbooks"
    And the JSON at "result.structuredContent.boundary_notices.preferences" contains "CLI may search farther"
    And the JSON at "result.structuredContent.boundary_notices.vocabulary" contains the path "{work}/proj/runbooks"
    And the tool result carries the same compact JSON as structured content and text
    And the shared values equal the output of "cogload --json ref/runbooks/doc.md"
    When I run "cogload --json proj/runbooks/doc.md"
    Then the JSON at "document.targets.max_sentence_length.target" is 28

  Scenario Outline: Notices appear only for a search the grant shortened
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "proj/runbooks/doc.md" containing:
      """
      One two three four five six.
      """
    And a file "<marker>" containing:
      """
      <content>
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}/proj/runbooks
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "proj/runbooks/doc.md"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.boundary_notices.preferences" <preferences>
    And the JSON at "result.structuredContent.boundary_notices.vocabulary" <vocabulary>

    Examples:
      | marker                                                    | content                 | preferences              | vocabulary               |
      | proj/runbooks/other.txt                                   | nothing here            | contains "stopped at"    | contains "stopped at"    |
      | proj/runbooks/.sesame-street-reader/vocabulary/local.toml | immutable = ["Kubernetes"] | contains "stopped at" | does not exist           |
      | proj/runbooks/.git/HEAD                                   | ref: refs/heads/main    | does not exist           | does not exist           |

  Scenario: Inline text with a directory matches the CLI for a file in that directory
    Given the sidecar is installed
    And a file "proj/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 7
      """
    And a file "proj/runbooks/doc.md" containing:
      """
      # Rollback

      The reviewer reads every sentence carefully. Short one.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the text of the file "proj/runbooks/doc.md" with the directory "proj/runbooks"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.document.targets.mean_sentence_length.target" is 7
    And the shared values equal the output of "cogload --json proj/runbooks/doc.md"

  Scenario: Inline text without a directory uses no project settings and matches the CLI
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 7
      """
    And a file "proj/doc.md" containing:
      """
      # Rollback

      One two three four five six. Seven eight nine ten eleven twelve.
      """
    And a home file "clean/doc.md" containing:
      """
      # Rollback

      One two three four five six. Seven eight nine ten eleven twelve.
      """
    And the MCP server is running with the arguments:
      """
      --read-only
      {work}
      """
    When the host discovers the server on the 2026-07-28 path
    And the host measures the text of the file "proj/doc.md"
    Then the tool result is not an error
    And the JSON at "result.structuredContent.document.targets" does not exist
    And the JSON at "result.structuredContent.boundary_notices" does not exist
    And the shared values equal the output of "cogload --json ../clean/doc.md"

  Scenario: Inline text uses User Preferences even without a directory
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 9
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text":"One two three four five six."}
      """
    Then the tool result is not an error
    And the JSON at "result.structuredContent.document.targets.mean_sentence_length.target" is 9

  Scenario Outline: A request that breaks the input rules is rejected before any setup
    Given a recording Sidecar interpreter
    And a file "doc.md" containing:
      """
      One two three.
      """
    And an empty directory "folder" exists
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      <arguments>
      """
    Then the tool result is an error
    And the tool result text contains "<problem>"
    And the tool result text contains "<hint>"
    And the Sidecar was not started
    And every line the server wrote to stdout is a JSON-RPC message

    Examples:
      | arguments                                              | problem                                         | hint                                       |
      | {}                                                     | neither path nor text was given.                | Pass exactly one of path or text.          |
      | {"path":"doc.md","text":"One two."}                    | both path and text were given.                  | Pass exactly one of path or text.          |
      | {"path":"doc.md","directory":"folder"}                 | directory cannot be used with path.             | Only inline text takes directory.          |
      | {"text":"One two.","directory":"../"}                  | directory is outside the folder this server may read. | omit directory.                      |
      | {"text":"One two.","directory":"doc.md"}               | not a directory: doc.md.                        | Pass the folder the Document lives in      |
      | {"text":"One\u0000two."}                               | the text is not UTF-8 text.                     | without NUL bytes                          |

  Scenario Outline: Files at and over the 1 MiB limit and binary files
    Given a recording Sidecar interpreter
    And <file>
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "doc.md"
    Then <outcome>
    And the Sidecar <setup>

    Examples:
      | file                                                         | outcome                                                                                           | setup           |
      | a file "doc.md" of exactly 1048576 bytes of prose            | the tool result is not an error                                                                   | was started     |
      | a file "doc.md" of exactly 1048577 bytes of prose            | the tool result text contains "the Document is larger than 1 MiB."                                | was not started |
      | a file "doc.md" holding the bytes "4f6e650074776f2e0a"      | the tool result text contains "the file is not UTF-8 text."                                       | was not started |
      | a file "doc.md" holding the bytes "636166e9206175206c616974" | the tool result text contains "the file is not UTF-8 text."                                       | was not started |

  Scenario Outline: Inline text at and over the 1 MiB limit
    Given a recording Sidecar interpreter
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host measures inline text of exactly <size> bytes of prose
    Then <outcome>
    And the Sidecar <setup>

    Examples:
      | size    | outcome                                                            | setup           |
      | 1048576 | the tool result is not an error                                    | was started     |
      | 1048577 | the tool result text contains "the Document is larger than 1 MiB." | was not started |
