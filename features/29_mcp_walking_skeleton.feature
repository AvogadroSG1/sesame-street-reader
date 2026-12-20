Feature: sesame-street-reader mcp serves measure_document over stdio
  A host starts `sesame-street-reader mcp` and speaks JSON-RPC on its stdin and
  stdout. The server answers both discovery paths with the approved
  instructions, registers measure_document with its approved text, and measures
  a Document it reads under the startup directory. Nothing but JSON-RPC reaches
  stdout, whether a call succeeds, fails or panics.

  Scenario: 2026-07-28 discovery returns the approved instructions and tool
    Given the MCP server is running
    When the host sends the request:
      """
      {"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}}
      """
    Then the JSON at "result.resultType" is "complete"
    And the server instructions equal the fixture "instructions.txt"
    When the host lists the tools
    Then the tool "measure_document" matches the fixture "measure_document.tool.ask.json"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: Legacy initialize returns the same instructions and tool
    Given the MCP server is running
    When the host sends the request:
      """
      {"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"bdd-host","version":"1"}}}
      """
    Then the JSON at "result.protocolVersion" is "2025-06-18"
    And the server instructions equal the fixture "instructions.txt"
    When the host sends the notification:
      """
      {"jsonrpc":"2.0","method":"notifications/initialized"}
      """
    And the host lists the tools
    Then the tool "measure_document" matches the fixture "measure_document.tool.ask.json"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario Outline: The install mode selects the approved description and hints
    Given the environment variable "SESAME_MCP_AUTO_INSTALL" is "<value>"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host lists the tools
    Then the tool "measure_document" matches the fixture "<fixture>"
    And the server stops cleanly when the host closes stdin
    And stderr <warning> "SESAME_MCP_AUTO_INSTALL"

    Examples:
      | value  | fixture                           | warning       |
      | ask    | measure_document.tool.ask.json    | does not contain |
      | always | measure_document.tool.always.json | does not contain |
      | never  | measure_document.tool.never.json  | does not contain |
      |        | measure_document.tool.never.json  | contains      |
      | Always | measure_document.tool.never.json  | contains      |

  Scenario: Measuring a file returns a schema-valid result equal to the CLI
    Given the sidecar is installed
    And a file "doc.md" containing:
      """
      # Intro

      One two three four five. Six seven eight nine ten eleven.

      ## Second

      The reviewer reads every sentence carefully. Short one.
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path":"doc.md"}
      """
    Then the tool result is not an error
    And the tool result carries the same compact JSON as structured content and text
    And the JSON at "result.structuredContent.section_count" is 2
    And the JSON at "result.structuredContent.sections.0.heading" is "Intro"
    And the shared values equal the output of "cogload --json doc.md"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: Measuring through the legacy path equals the CLI too
    Given the sidecar is installed
    And a file "doc.md" containing:
      """
      # Intro

      One two three four five. Six seven eight nine ten eleven.
      """
    And the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path":"doc.md"}
      """
    Then the tool result is not an error
    And the shared values equal the output of "cogload --json doc.md"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: With the Sidecar unavailable the tool reports the same reasons as the CLI
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "doc.md" containing:
      """
      # Intro

      One two three four five. Six seven eight nine ten eleven.
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path":"doc.md"}
      """
    Then the tool result is not an error
    And the JSON at "result.structuredContent.document.mean_t_unit_length.status" is "unavailable"
    And the shared values equal the output of "cogload --json doc.md"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: Target Values rank Sections by absolute difference and show signed differences
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 4
      """
    And a file "doc.md" containing:
      """
      # Short

      One two. Three four.

      ## Long

      One two three four five six seven eight nine ten eleven twelve.
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path":"doc.md"}
      """
    Then the tool result is not an error
    And the JSON at "result.structuredContent.sections.1.ranked.0.rank_by" is "target_difference"
    And the JSON at "result.structuredContent.sections.1.ranked.0.diff" is 8
    And the JSON at "result.structuredContent.sections.0.ranked.0.diff" is -2
    And the shared values equal the output of "cogload --json doc.md"

  Scenario: Every call measures again
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "doc.md" containing:
      """
      One two three.
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path":"doc.md"}
      """
    Then the JSON at "result.structuredContent.document.words" is 3
    Given a file "doc.md" containing:
      """
      One two three four five six.
      """
    When the host calls the tool "measure_document" with the arguments:
      """
      {"path":"doc.md"}
      """
    Then the JSON at "result.structuredContent.document.words" is 6

  Scenario: A missing file is a tool error with a recovery hint
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path":"absent.md"}
      """
    Then the tool result is an error
    And the tool result text contains "file not found: absent.md."
    And the tool result text contains "Check the path, then call measure_document again."
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: A path outside the startup directory is denied
    Given a file "../outside.md" containing:
      """
      One two three.
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path":"../outside.md"}
      """
    Then the tool result is an error
    And the tool result text contains "outside the folder this server may read"
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: Arguments the schema does not allow are a tool error
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path":"doc.md","unexpected":true}
      """
    Then the tool result is an error
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: A forced handler panic becomes a tool error and the server keeps serving
    Given the environment variable "SSR_MCP_FAULT" is "panic"
    And a file "doc.md" containing:
      """
      One two three.
      """
    And the MCP server built with the "mcpfault" tag is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path":"doc.md"}
      """
    Then the tool result is an error
    And the tool result text contains "measure_document hit an internal error."
    And the tool result text contains "The server is still running."
    When the host lists the tools
    # The server lists tools by name: both list_ tools come before measure_document.
    Then the JSON at "result.tools.2.name" is "measure_document"
    And the server stops cleanly when the host closes stdin
    And stderr contains "panic contained in measure_document"
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: A stray write to the process stdout never reaches the host
    Given the environment variable "SSR_MCP_FAULT" is "stray"
    And the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "doc.md" containing:
      """
      One two three.
      """
    And the MCP server built with the "mcpfault" tag is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path":"doc.md"}
      """
    Then the tool result is not an error
    And the server stops cleanly when the host closes stdin
    And stderr contains "stray bytes from fmt.Println"
    And stderr contains "stray bytes from os.Stdout"
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: The mcp command is listed and the CLI is otherwise unchanged
    Given a file "doc.md" containing:
      """
      One two three.
      """
    When I run "--help"
    Then the exit code is 0
    And stdout contains "mcp"
    When I run "cogload doc.md"
    Then the exit code is 0
    And stdout contains "Mean Sentence Length"
    When I run "mcp unexpected"
    Then the exit code is 2
