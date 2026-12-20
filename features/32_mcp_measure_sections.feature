Feature: measure_sections inspects whole Sections by position
  A host re-measures a Document and asks for Sections by position or heading.
  The result holds whole Sections, with line numbers and Prose Block metrics
  equal to `cogload --json`, in request order with repeats. Sentence text
  appears only when asked for. A result that cannot hold every Section lists the
  rest as omitted positions and says "showing N of M Sections". Ambiguous and
  unknown selectors are short tool errors.

  Scenario Outline: measure_sections is listed with its approved text on both discovery paths
    Given the environment variable "SESAME_MCP_AUTO_INSTALL" is "<mode>"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host lists the tools
    Then the tool "measure_sections" matches the fixture "measure_sections.tool.<mode>.json"

    Examples:
      | mode   |
      | ask    |
      | always |
      | never  |

  Scenario: The legacy path lists measure_sections too
    Given the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host lists the tools
    Then the tool "measure_sections" matches the fixture "measure_sections.tool.ask.json"

  Scenario: Sections and Prose Blocks equal the CLI with the real Sidecar, in request order with repeats
    Given the sidecar is installed
    And a file "doc.md" containing:
      """
      # Intro

      One two three four five. Six seven eight nine ten eleven.

      ## Setup

      The reviewer reads every sentence carefully. Short one.

      ## Rollout

      The Order Service validates requests and calls the Billing API. Teams approve the plan.

      ## Review

      Everyone checks the notes before the meeting starts.
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"path":"doc.md","sections":[3,1,"Rollout",3]}
      """
    Then the tool result is not an error
    And the tool result carries the same compact JSON as structured content and text
    And the raw result is within both limits
    And the Sections returned equal the Sections of the output of "cogload --json doc.md" at positions [3, 1, 2, 3]
    And the raw result holds no Sentence text of the output of "cogload --json doc.md"
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: include_text adds the Sentence text the CLI reports
    Given the sidecar is installed
    And a file "doc.md" containing:
      """
      # Intro

      One two three four five. Six seven eight nine ten eleven.

      ## Setup

      The reviewer reads every sentence carefully. Short one.
      """
    And the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"path":"doc.md","sections":[1,0],"include_text":true}
      """
    Then the tool result is not an error
    And the Sections returned equal the Sections of the output of "cogload --json doc.md" at positions [1, 0] with Sentence text
    And the tool result text contains "The reviewer reads every sentence carefully."

  Scenario: With the Sidecar unavailable the Sections carry the same reasons as the CLI
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "doc.md" containing:
      """
      # Intro

      One two three four five. Six seven eight nine ten eleven.

      ## Setup

      The reviewer reads every sentence carefully. Short one.
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"path":"doc.md","sections":[1]}
      """
    Then the tool result is not an error
    And the Sections returned equal the Sections of the output of "cogload --json doc.md" at positions [1]
    And the JSON at "result.structuredContent.sections.0.section.sentences" is 2

  Scenario: A partial result names every omitted position and the summary
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a long Document "doc.md" of 150 Sections with headings of 300 bytes
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host measures the Sections [149, 3, 3, 10, 0, 1, 2, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25] of the long Document "doc.md"
    Then the tool result is not an error
    And the result is a partial result of the requested Sections
    And the omitted positions continue the request after the shown Sections
    And the tool result carries the same compact JSON as structured content and text

  Scenario: A request that fits is complete and carries no omission report
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a long Document "doc.md" of 150 Sections with headings of 300 bytes
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host measures the Sections [10, 77, 10] of the long Document "doc.md"
    Then the tool result is not an error
    And the result is a complete result of the requested Sections

  Scenario: An ambiguous heading is a tool error listing the matching positions
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "doc.md" containing:
      """
      # Notes

      One two three.

      # Notes

      Four five six.
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"path":"doc.md","sections":["Notes"]}
      """
    Then the tool result is an error
    And the tool result text contains "matches 2 Sections, at positions 0, 1"
    And the raw result is within both limits

  Scenario: An unknown heading and an unknown position are tool errors
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a file "doc.md" containing:
      """
      # Notes

      One two three.
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"path":"doc.md","sections":["Missing"]}
      """
    Then the tool result is an error
    And the tool result text contains "no Section has the heading"
    When the host calls the tool "measure_sections" with the arguments:
      """
      {"path":"doc.md","sections":[7]}
      """
    Then the tool result is an error
    And the tool result text contains "position 7 is outside the Document, which has 1 Sections"
    And the raw result is within both limits

  Scenario: An ambiguous heading with too many matches points to the index
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And a Document "doc.md" of 5000 Sections all headed "Dup"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"path":"doc.md","sections":["Dup"]}
      """
    Then the tool result is an error
    And the tool result text contains "too many to list"
    And the tool result text contains "measure_document"
    And the raw result is within both limits

  Scenario: measure_sections obeys the same Folder Grants and input rules
    Given the environment variable "SESAME_SIDECAR_PYTHON" is "/nonexistent/python"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"text":"One two three.","path":"doc.md","sections":[0]}
      """
    Then the tool result is an error
    And the tool result text contains "both path and text"
