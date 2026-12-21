Feature: A native host loads the writer and the four Mermaid skills from the server
  A host that supports the Skills extension finds io.modelcontextprotocol/skills
  and base Resources in the capabilities on both discovery paths. It pages
  skills/list, calls skills/get and reads skill:// resources. Every entry is
  whole and carries the byte length, the SHA-256 digest and the frontmatter of
  files that exist on disk. Evals are never served. An unknown URI is
  JSON-RPC -32602. Approval stays a host duty.

  Scenario: The 2026-07-28 path advertises the extension and Resources
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    Then the capabilities declare the Skills extension and Resources

  Scenario: The legacy path advertises the extension and Resources
    Given the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    Then the capabilities declare the Skills extension and Resources

  Scenario: A host pages skills/list and gets whole entries for every skill on the 2026-07-28 path
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host pages skills/list to the end
    Then the pages list the writer and the four Mermaid skills exactly once
    And every page is complete with a ttlMs and a cacheScope
    And every listed file matches its size and SHA-256 digest on disk
    And every listed skill has the frontmatter of its SKILL.md on disk
    And no listed file is an eval
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: A host pages skills/list on the legacy path
    Given the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host pages skills/list to the end
    Then the pages list the writer and the four Mermaid skills exactly once
    And every page is complete with a ttlMs and a cacheScope
    And every listed file matches its size and SHA-256 digest on disk
    And every listed skill has the frontmatter of its SKILL.md on disk
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: skills/get returns the same whole entry for each skill on both paths
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host pages skills/list to the end
    Then skills/get returns the listed entry for every skill with a ttlMs and a cacheScope
    And the server stops cleanly when the host closes stdin

  Scenario: skills/get matches the list on the legacy path
    Given the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host pages skills/list to the end
    Then skills/get returns the listed entry for every skill with a ttlMs and a cacheScope
    And the server stops cleanly when the host closes stdin

  Scenario: Every listed skill:// file reads as the exact bytes on disk on the 2026-07-28 path
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host pages skills/list to the end
    Then every listed file reads as the exact bytes of its file on disk
    And the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: Every listed skill:// file reads as the exact bytes on disk on the legacy path
    Given the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host pages skills/list to the end
    Then every listed file reads as the exact bytes of its file on disk
    And the server stops cleanly when the host closes stdin

  Scenario: An unknown skill:// URI is JSON-RPC -32602 on the 2026-07-28 path
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host reads the resource "skill://no-such-skill/SKILL.md"
    Then the JSON at "error.code" is -32602
    When the host calls skills/get for "skill://no-such-skill/SKILL.md"
    Then the JSON at "error.code" is -32602
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: An unknown skill:// URI is JSON-RPC -32602 on the legacy path
    Given the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host reads the resource "skill://no-such-skill/SKILL.md"
    Then the JSON at "error.code" is -32602
    When the host calls skills/get for "skill://no-such-skill/SKILL.md"
    Then the JSON at "error.code" is -32602

  Scenario Outline: Evals and path tricks are never served
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host reads the resource "<uri>"
    Then the JSON at "error.code" is -32602
    When the host calls skills/get for "<uri>"
    Then the JSON at "error.code" is -32602

    Examples:
      | uri                                                                  |
      | skill://cognitive-load-writer/evals/evals.json                       |
      | skill://cognitive-load-writer/references/../evals/evals.json         |
      | skill://cognitive-load-writer/%65vals/evals.json                     |
      | skill://cognitive-load-writer/evals%2Fevals.json                     |
      | skill://mermaid-base/../cognitive-load-writer/evals/evals.json       |

  Scenario: An invalid cursor is JSON-RPC -32602
    Given the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls skills/list with the cursor "not-a-cursor"
    Then the JSON at "error.code" is -32602
    And the JSON at "error.message" contains "Invalid cursor"
