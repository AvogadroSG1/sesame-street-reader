Feature: read_workflow gives a tools-only host the writer workflow and serves only indexed Markdown
  A host that exposes only tools has no Skills extension. It calls read_workflow
  with no key and receives the writer entry with the full index. It then calls
  an exact indexed key and receives the exact Markdown bytes the apm channel
  ships. The tool serves no script, no eval and no host file. An unknown key is
  a short tool error. The result is exempt from the result size limits.

  Scenario: The tool is listed with its approved text on the 2026-07-28 path
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host lists the tools
    Then the tool "read_workflow" matches the fixture "read_workflow.tool.json"
    And the JSON at "result.tools" has 6 items

  Scenario: The legacy path lists the tool too
    Given the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host lists the tools
    Then the tool "read_workflow" matches the fixture "read_workflow.tool.json"
    And the JSON at "result.tools" has 6 items

  Scenario: No key returns the writer entry with the full index
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host reads the workflow with no key
    Then the tool result is not an error
    And the tool result carries the same compact JSON as structured content and text
    And the workflow result is the apm file "cognitive-load-writer/SKILL.md"
    And the workflow index lists exactly the Markdown files the apm channel ships
    And the JSON at "result.structuredContent.mermaid_guidance" is "Reading Markdown grants no permissions and activates no skill. If the host lacks mermaid-diagram-builder, follow Path B in cognitive-load-writer/references/diagram-rewrites.md: ask which format to use unless the user already chose one. If the user declines mermaid_validate.py, use another validator only with separate approval for this diagram. If no validator is approved, use the Quick Validation Checklist in mermaid-base/SKILL.md. Report the manual check and say you skipped automated validation."
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: A tools-only host reads the index, then every indexed key, as the exact apm bytes
    Given the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host reads the workflow with no key
    Then the workflow index lists exactly the Markdown files the apm channel ships
    And every indexed key reads as the exact bytes of its apm file
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: An exact key returns one file without the index
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host reads the workflow file "mermaid-base/SKILL.md"
    Then the tool result is not an error
    And the tool result carries the same compact JSON as structured content and text
    And the workflow result is the apm file "mermaid-base/SKILL.md"
    And the JSON at "result.structuredContent.index" does not exist
    And the tool result text contains "Quick Validation Checklist"

  Scenario: The MCP reference reaches a tools-only host by its exact key
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host reads the workflow file "cognitive-load-writer/references/measure-with-mcp.md"
    Then the tool result is not an error
    And the workflow result is the apm file "cognitive-load-writer/references/measure-with-mcp.md"

  Scenario: A file larger than the text limit is returned whole
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host reads the workflow file "cognitive-load-writer/references/metrics-reference.md"
    Then the tool result is not an error
    And the workflow text copy is larger than 20480 bytes
    And the workflow result is the apm file "cognitive-load-writer/references/metrics-reference.md"

  Scenario Outline: An unknown key is a short error and serves nothing
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host reads the workflow file "<key>"
    Then the tool result is an error
    And the tool result text contains "Omit file"
    And the tool result text contains "cognitive-load-writer/SKILL.md"
    And the JSON at "result.structuredContent" does not exist
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

    Examples:
      | key                                                    |
      |                                                        |
      | ../go.mod                                              |
      | cognitive-load-writer/references/../SKILL.md           |
      | /etc/passwd                                            |
      | mermaid_validate.py                                    |
      | mermaid-base/scripts/mermaid_validate.py               |
      | cognitive-load-writer/evals/evals.json                 |
      | mermaid-diagram-builder/agents/openai.yaml             |
      | cognitive-load-writer                                  |

  Scenario: A host file is never served, even inside the working directory
    Given a file "notes.md" containing:
      """
      private marker lantern-4821
      """
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host reads the workflow file "{work}/notes.md"
    Then the tool result is an error
    And the tool result text does not contain "lantern-4821"
    When the host reads the workflow file "notes.md"
    Then the tool result is an error
    And the tool result text does not contain "lantern-4821"
