Feature: One MCP server reuses the loaded Sidecar models and never caches a Document
  A frequent reviewer measures the same work again and again. The server keeps
  the models loaded between measurements and still measures every Document
  afresh. On Unix each measurement opens its own daemon connection. A private
  stdio child, which Windows always uses, stays loaded for ten idle minutes. A
  repair publishes a new revision, and the next measurement uses a new worker
  even though the interpreter path is the same. While an installer owns the
  Sidecar root, no worker starts and no daemon is dialled.
  The managed interpreter here is a wrapper that records each start and then
  becomes the real Sidecar. The 25-second wait and the ten-minute idle timer
  need a controlled clock, so the Go suite proves them, not these scenarios.

  @unix
  Scenario: A private child serves successive measurements, and each Document is measured again
    Given the data directory is "data"
    And the environment variable "SESAME_SIDECAR_NO_DAEMON" is "1"
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the managed Sidecar interpreter is the real Sidecar and records each start
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# One\n\nThe reviewer reads every sentence carefully. Another sentence follows it."}
      """
    Then the tool result is not an error
    And the setup stage is "ready"
    And the setup models report "spacy" available
    And the setup models report "gliner" available
    And the JSON at "result.structuredContent.document.sentences" is 2
    And the Sidecar was started 1 time as a private child
    When the host calls the tool "measure_sections" with the arguments:
      """
      {"text": "# Two\n\nOnly one sentence here.", "sections": [0]}
      """
    Then the setup models report "spacy" available
    And the setup models report "gliner" available
    And the JSON at "result.structuredContent.sections.0.section.sentences" is 1
    And the Sidecar was started 1 time as a private child
    And the private Sidecar child is running
    When the server stops cleanly when the host closes stdin
    Then the private Sidecar child is no longer running

  @unix
  Scenario: A repair replaces the warm private child even though the interpreter path stays the same
    Given the data directory is "data"
    And the environment variable "SESAME_SIDECAR_NO_DAEMON" is "1"
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the managed Sidecar interpreter is the real Sidecar and records each start
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# One\n\nThe reviewer reads every sentence carefully."}
      """
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# One\n\nThe reviewer reads every sentence carefully."}
      """
    Then the Sidecar was started 1 time as a private child
    When a repair publishes a new revision at the data directory
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# One\n\nThe reviewer reads every sentence carefully."}
      """
    Then the setup models report "spacy" available
    And the setup models report "gliner" available
    And the Sidecar was started 2 times as a private child

  @unix
  Scenario: On Unix each measurement opens a daemon connection, and a repair selects a new daemon
    Given the data directory is "data"
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the managed Sidecar interpreter is the real Sidecar and records each start
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# One\n\nThe reviewer reads every sentence carefully."}
      """
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Two\n\nThe reviewer reads another sentence."}
      """
    Then the setup models report "spacy" available
    And the setup models report "gliner" available
    And the Sidecar was started 1 time as a daemon
    When a repair publishes a new revision at the data directory
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# One\n\nThe reviewer reads every sentence carefully."}
      """
    Then the setup models report "spacy" available
    And the Sidecar was started 2 times as a daemon
    When the server stops cleanly when the host closes stdin
    Then the Sidecar daemon is still running

  @unix
  Scenario Outline: While an installer owns the Sidecar root no worker starts and the Go metrics stay whole
    Given the data directory is "data"
    And the environment variable "SESAME_SIDECAR_NO_DAEMON" is "<no daemon>"
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the managed Sidecar interpreter is the real Sidecar and records each start
    And a sidecar install is running at the data directory
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# One\n\nThe reviewer reads every sentence carefully."}
      """
    Then the tool result is not an error
    And the setup stage is "installing"
    And the result keeps the Go metrics
    And the setup models report "spacy" unavailable
    And the Sidecar was started 0 times
    When the sidecar install finishes and publishes a new revision
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# One\n\nThe reviewer reads every sentence carefully."}
      """
    Then the setup stage is "ready"
    And the setup models report "spacy" available
    And the Sidecar was started 1 time

    Examples:
      | no daemon |
      | 0         |
      | 1         |
