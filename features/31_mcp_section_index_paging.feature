Feature: measure_document pages the Section index within the result size limits
  A long Document returns a compact, ranked Section index in pages. Every
  result stays within 65,536 bytes for the encoded result and 20,480 bytes for
  the decoded text block, both measured on the raw line a host receives. A page
  holds whole rows only. The host follows next_index_start from zero and
  receives every row once, in order. Nothing is cut: a result that cannot fit is
  a short error with a recovery hint.

  Scenario: A long Document returns a first page that stays within both limits
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a long Document "doc.md" of 150 Sections with headings of 300 bytes
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "doc.md"
    Then the tool result is not an error
    And the tool result carries the same compact JSON as structured content and text
    And the raw result is within both limits
    And the JSON at "result.structuredContent.section_count" is 150
    And the JSON at "result.structuredContent.sections.0.position" is 0
    And the JSON at "result.structuredContent.next_index_start" equals the JSON at "result.structuredContent.sections.#"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: A later page starts at index_start and repeats the rankings
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a long Document "doc.md" of 150 Sections with headings of 300 bytes
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "doc.md" from index 51
    Then the tool result is not an error
    And the raw result is within both limits
    And the JSON at "result.structuredContent.section_count" is 150
    And the JSON at "result.structuredContent.sections.0.position" is 51
    And the JSON at "result.structuredContent.sections.26.ranked.0.metric" is "mean_sentence_length"

  Scenario: Walking the pages from zero returns every row once and matches the CLI
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a long Document "doc.md" of 150 Sections with headings of 300 bytes
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    Then the host walks every page of "doc.md" and the rows equal the output of "cogload --json doc.md"
    And the page is the last page
    And the ranking for "mean_sentence_length" follows the CLI values

  Scenario: The same walk works through the legacy protocol
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a long Document "doc.md" of 150 Sections with headings of 300 bytes
    And the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    Then the host walks every page of "doc.md" and the rows equal the output of "cogload --json doc.md"
    And the page is the last page

  Scenario: Target Values rank by absolute difference with signed differences on every page
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a user config file "cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = 25
      """
    And a long Document "doc.md" of 150 Sections with headings of 300 bytes
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    Then the host walks every page of "doc.md" and the rows equal the output of "cogload --json doc.md"
    And the ranking for "mean_sentence_length" follows the CLI values

  Scenario Outline: A text copy just under, at and just over 20,480 bytes
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host measures inline text whose whole index text would be exactly <bytes> bytes
    Then the tool result is not an error
    And the raw result is within both limits
    And the page holds <rows> whole rows from position 0
    And the JSON at "result.structuredContent.section_count" is 40
    And <continuation>

    Examples:
      | bytes | rows | continuation                         |
      | 20479 | 40   | the page is the last page            |
      | 20480 | 40   | the page is the last page            |
      | 20481 | 39   | the page continues at position 39    |

  Scenario Outline: A text copy at the limit is exactly 20,480 bytes
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host measures inline text whose whole index text would be exactly <bytes> bytes
    Then the raw result text is exactly <bytes> bytes

    Examples:
      | bytes |
      | 20479 |
      | 20480 |

  Scenario Outline: An index_start outside the index restarts at zero
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a long Document "doc.md" of 5 Sections with headings of 20 bytes
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "doc.md" from index <start>
    Then the tool result is an error
    And the tool result text contains "outside the Section index"
    And the tool result text contains "Restart with index_start 0"
    And the raw result is within both limits

    Examples:
      | start |
      | -1    |
      | 5     |
      | 99    |

  Scenario: A row that cannot fit is a size error that names its position
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a long Document "doc.md" of 3 Sections with headings of 25000 bytes
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host measures the path "doc.md"
    Then the tool result is an error
    And the tool result text contains "row at position 0 is too large"
    And the tool result text contains "shorter heading"
    And the raw result is within both limits
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: An oversized rejection before the handler is bounded and valid JSON
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls measure_document with an argument whose name is 200000 bytes long
    Then the tool result is an error
    And the raw result is within both limits
    And the tool result text does not contain "kkkk"
    And every line the server wrote to stdout is a JSON-RPC message
