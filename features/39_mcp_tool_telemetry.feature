Feature: MCP tool calls export telemetry without private content
  An operator diagnoses slow tools without collecting drafts. Each dispatched
  tool call starts its own server trace and finishes it once, when the response
  is ready. Metrics count active and completed calls, their duration and the two
  final byte counts, with a fixed tool and outcome label set. A local OTLP
  collector stands in for the operator's. No request text, path, setting, raw
  error or incoming trace context reaches any signal. Without an endpoint the
  server stays silent. A broken or stalled collector never stops the service.
  Each scenario that plants private markers lists all of them.

  Scenario: Calls that succeed and fail export independent traces and metrics with no private content
    Given a local OTLP collector is running
    And the MCP server exports to the collector
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And a file "private-folder-quokka-5528/draft.md" containing:
      """
      # Notes

      The private-draft-zebra-4471 sentence is short.
      """
    And a file "private-folder-quokka-5528/.sesame-street-reader/cogload-preferences.toml" containing:
      """
      [targets]
      mean_sentence_length = "private-setting-narwhal-3306"
      """
    And a long Document "long.md" of 60 Sections with headings of 1000 bytes
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path": "private-folder-quokka-5528/draft.md"}
      """
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Heading\n\nThe private-draft-zebra-4471 sentence is short."}
      """
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"text": "# Heading\n\nThe private-draft-zebra-4471 sentence is short.", "sections": [0]}
      """
    And the host calls the tool "list_target_values" with the arguments:
      """
      {"path": "."}
      """
    And the host calls the tool "list_vocabulary_sets" with the arguments:
      """
      {"directory": "."}
      """
    And the host calls the tool "update_target_values" with the arguments:
      """
      {"scope": "user", "set": {"mean_sentence_length": 15}}
      """
    And the host calls the tool "read_workflow" with the arguments:
      """
      {}
      """
    And the host calls the tool "private-error-ocelot-7719" with the arguments:
      """
      {"text": "private-draft-zebra-4471"}
      """
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path": 7, "text": "private-error-ocelot-7719"}
      """
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path": "private-error-ocelot-7719/missing.md"}
      """
    And the host calls the tool "list_target_values" with the arguments:
      """
      {"path": "private-folder-quokka-5528"}
      """
    And the host measures the path "long.md"
    And the host calls the tool "measure_document" carrying the incoming trace context with the marker "private-context-heron-1180" and the arguments:
      """
      {"text": "# Heading\n\nA short sentence."}
      """
    Then the server stops cleanly when the host closes stdin
    And every line the server wrote to stdout is a JSON-RPC message
    And the collector received traces and metrics
    And the collector holds 13 tool traces, each an independent SERVER root
    And the tool traces name the tools "measure_document, measure_document, measure_sections, list_target_values, list_vocabulary_sets, update_target_values, read_workflow, unknown, measure_document, measure_document, list_target_values, measure_document, measure_document"
    And the tool traces report the outcomes "complete, complete, complete, complete, complete, complete, complete, protocol_error, tool_error, tool_error, tool_error, index_page, complete"
    And every failed tool trace has Error status, an empty description and error.type equal to its outcome
    And every exported span and metric label is on the allowlist
    And the exported call counts and units match the tool traces
    And the exported byte counts equal the raw stdio result sizes
    And the collector captured none of the markers:
      """
      private-draft-zebra-4471
      private-folder-quokka-5528
      private-setting-narwhal-3306
      private-error-ocelot-7719
      private-context-heron-1180
      draft.md
      missing.md
      """
    And stderr holds exactly 0 telemetry warnings

  Scenario: A 2025 host sees the same byte counts
    Given a local OTLP collector is running
    And the MCP server exports to the collector
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the MCP server is running
    When the host initializes with protocol version "2025-06-18"
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Heading\n\nA short sentence."}
      """
    And the host calls the tool "read_workflow" with the arguments:
      """
      {}
      """
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"text": "# Heading\n\nA short sentence.", "sections": [9]}
      """
    Then the server stops cleanly when the host closes stdin
    And the collector holds 3 tool traces, each an independent SERVER root
    And the tool traces report the outcomes "complete, complete, tool_error"
    And the exported byte counts equal the raw stdio result sizes
    And the exported call counts and units match the tool traces

  Scenario: With no endpoint the server stays silent
    Given a local OTLP collector is running
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Heading\n\nA short sentence."}
      """
    Then the server stops cleanly when the host closes stdin
    And the collector received nothing
    And stderr holds exactly 0 telemetry warnings
    And stderr does not contain "telemetry"
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: Each signal exports alone when only its own endpoint is set
    Given a local OTLP collector is running
    And the MCP server exports traces only to the collector
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "read_workflow" with the arguments:
      """
      {}
      """
    Then the server stops cleanly when the host closes stdin
    And the collector received traces only
    And the collector holds 1 tool traces, each an independent SERVER root

  Scenario: Only the metrics endpoint exports metrics
    Given a local OTLP collector is running
    And the MCP server exports metrics only to the collector
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "read_workflow" with the arguments:
      """
      {}
      """
    Then the server stops cleanly when the host closes stdin
    And the collector received metrics only
    And the exported byte counts equal the raw stdio result sizes

  Scenario: A collector nobody listens to leaves the service usable with one generic warning
    Given the MCP server exports to an address nobody listens on
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Heading\n\nA short sentence."}
      """
    Then the tool result is not an error
    And the JSON at "result.structuredContent.document.sentences" is 1
    And the server stops cleanly when the host closes stdin
    And stderr holds exactly 1 telemetry warning
    And stderr does not contain "127.0.0.1"
    And every line the server wrote to stdout is a JSON-RPC message

  Scenario: A collector that never answers cannot keep the server alive
    Given a local OTLP collector is running that never answers
    And the MCP server exports to the collector
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "read_workflow" with the arguments:
      """
      {}
      """
    Then the tool result is not an error
    And the server stops within 20 seconds though the collector never answers
    And stderr holds exactly 1 telemetry warning
    And every line the server wrote to stdout is a JSON-RPC message
