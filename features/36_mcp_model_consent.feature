Feature: The MCP server asks before it downloads models, and never blocks a measurement on them
  Measuring all thirteen metrics needs the Sidecar models. Setup downloads
  several GB, so SESAME_MCP_AUTO_INSTALL decides who may start it. Both
  measurement tools return the seven Go metrics and any working model results at
  once, with the setup stage, the availability of each model and the reason for
  every gap. An approved install runs detached and outlives the server. A failed
  or interrupted install waits for a manual repair, and the next call after the
  repair sees every metric without a restart.
  A stand-in installer on PATH replaces uv. It records its calls, can hold open
  until released and downloads nothing. Nothing here runs a real install.

  @unix
  Scenario Outline: The install mode decides whether a host with no prompt starts setup
    Given the data directory is "data"
    And a stand-in installer on PATH that holds until released
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "<mode>"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully. Short one."}
      """
    Then the tool result is not an error
    And the setup stage is "<stage>"
    And the result keeps the Go metrics
    And the stand-in installer was started <starts> times
    And every line the server wrote to stdout is a JSON-RPC message

    Examples:
      | mode   | stage         | starts |
      | never  | not_installed | 0      |
      | ask    | not_installed | 0      |
      | always | installing    | 1      |

  Scenario: Under ask a host with no prompt gets the reason and the repair command, not a download
    Given the data directory is "data"
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "ask"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully.", "sections": [0]}
      """
    Then the tool result is not an error
    And the setup stage is "not_installed"
    And the setup reason contains "cannot show an approval prompt"
    And the setup next step contains "SESAME_MCP_AUTO_INSTALL to always"
    And the setup repair command starts with the running executable quoted for the platform shell
    And the setup models report "spacy" unavailable
    And the setup models report "gliner" unavailable

  Scenario: Under never the result says setup is disabled and still returns the Go metrics
    Given the data directory is "data"
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "never"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path declaring form elicitation
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully."}
      """
    Then the result does not ask for approval
    And the setup stage is "not_installed"
    And the setup reason contains "SESAME_MCP_AUTO_INSTALL selects never"
    And the result keeps the Go metrics

  @unix
  Scenario: Under ask a host that can prompt is asked once, and a matching approval starts one install
    Given the data directory is "data"
    And a stand-in installer on PATH that holds until released
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "ask"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path declaring form elicitation
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully. Short one."}
      """
    Then the result asks for approval
    And the approval question warns that setup downloads several GB, writes local files and continues after the host exits
    And the stand-in installer was started 0 times
    When the host approves the setup prompt
    Then the tool result is not an error
    And the setup stage is "installing"
    And the setup detail is not empty
    And the result keeps the Go metrics
    And the stand-in installer was started 1 time
    And every line the server wrote to stdout is a JSON-RPC message

  @unix
  Scenario Outline: A refusal, a forged retry or no retry never starts setup
    Given the data directory is "data"
    And a stand-in installer on PATH that holds until released
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "ask"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path declaring form elicitation
    And the host calls the tool "<tool>" with the arguments:
      """
      <arguments>
      """
    Then the result asks for approval
    When <answer>
    Then <outcome>
    And the stand-in installer was started 0 times

    Examples:
      | tool             | arguments                                           | answer                                      | outcome                            |
      | measure_document | {"text": "One two three four."}                     | the host declines the setup prompt          | the setup stage is "not_installed" |
      | measure_document | {"text": "One two three four."}                     | the host cancels the setup prompt           | the setup stage is "not_installed" |
      | measure_sections | {"text": "One two three four.", "sections": [0]}    | the host declines the setup prompt          | the setup stage is "not_installed" |
      | measure_sections | {"text": "One two three four.", "sections": [0]}    | the host cancels the setup prompt           | the setup stage is "not_installed" |
      | measure_document | {"text": "One two three four."}                     | the host retries with a forged requestState | the result asks for approval       |
      | measure_document | {"text": "One two three four."}                     | the host never retries                      | the result asks for approval       |

  @unix
  Scenario: A declined prompt is not offered again in the same server session
    Given the data directory is "data"
    And a stand-in installer on PATH that holds until released
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "ask"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path declaring form elicitation
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "One two three four."}
      """
    And the host declines the setup prompt
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"text": "One two three four.", "sections": [0]}
      """
    Then the result does not ask for approval
    And the setup stage is "not_installed"
    And the setup reason contains "declined for this server session"
    And the stand-in installer was started 0 times

  @unix
  Scenario: A legacy host answers the elicitation request over stdio
    Given the data directory is "data"
    And a stand-in installer on PATH that holds until released
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "ask"
    And the MCP server is running
    When the host initializes with protocol version "2025-06-18" declaring form elicitation
    And the host calls the tool "measure_document" answering the elicitation with "accept" and the arguments:
      """
      {"text": "One two three four."}
      """
    Then the server sent 1 elicitation request
    And the elicitation request is a form with one boolean named "install"
    And the setup stage is "installing"
    And the stand-in installer was started 1 time
    And every line the server wrote to stdout is a JSON-RPC message

  @unix
  Scenario: A legacy host that declines is not asked again
    Given the data directory is "data"
    And a stand-in installer on PATH that holds until released
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "ask"
    And the MCP server is running
    When the host initializes with protocol version "2025-06-18" declaring form elicitation
    And the host calls the tool "measure_document" answering the elicitation with "decline" and the arguments:
      """
      {"text": "One two three four."}
      """
    And the host calls the tool "measure_document" answering the elicitation with "decline" and the arguments:
      """
      {"text": "One two three four."}
      """
    Then the server sent 1 elicitation request
    And the setup stage is "not_installed"
    And the stand-in installer was started 0 times

  Scenario Outline: A broken interpreter override is explained and never replaced
    Given the data directory is "data"
    And the environment variable "SESAME_SIDECAR_PYTHON" is the path "{root}/no/such/python"
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "<mode>"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path declaring form elicitation
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully."}
      """
    Then the result does not ask for approval
    And the setup stage is "override"
    And the setup reason contains "SESAME_SIDECAR_PYTHON"
    And the setup next step contains "unset it"
    And the setup has no repair command
    And the managed Sidecar interpreter does not exist
    And the install state file does not exist

    Examples:
      | mode   |
      | ask    |
      | always |
      | never  |

  @unix
  Scenario: An installed Sidecar that fails to run never starts setup, even under always
    Given the data directory is "data"
    And a stand-in installer on PATH that holds until released
    And the stand-in interpreter is installed under the data directory
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "always"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully."}
      """
    Then the setup stage is "ready"
    And the setup has no repair command
    And the result keeps the Go metrics
    And the stand-in installer was started 0 times

  @unix
  Scenario: Approved setup survives the host closing stdin
    Given the data directory is "data"
    And a stand-in installer on PATH that holds until released
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "always"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully."}
      """
    Then the setup stage is "installing"
    When the server stops cleanly when the host closes stdin
    Then within 30 seconds the install state has outcome "installing"
    When the stand-in installer is released
    Then within 30 seconds the install state has outcome "ready"
    And the managed Sidecar interpreter exists
    And the stand-in installer was started 1 time

  @unix
  Scenario: Approved setup survives the server being killed
    Given the data directory is "data"
    And a stand-in installer on PATH that holds until released
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "always"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully."}
      """
    Then the setup stage is "installing"
    When the MCP server is killed
    And the stand-in installer is released
    Then within 30 seconds the install state has outcome "ready"
    And the managed Sidecar interpreter exists

  @unix
  Scenario: Two servers at one Sidecar root start one install
    Given the data directory is "data"
    And a stand-in installer on PATH that holds until released
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "always"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully."}
      """
    And a second MCP server is running
    And the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully.", "sections": [0]}
      """
    Then the setup stage is "installing"
    And the stand-in installer was started 1 time

  @unix
  Scenario: A failed setup blocks retries and supplies a repair command that works
    Given the data directory is "data"
    And a stand-in installer on PATH that fails
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "always"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully."}
      """
    Then the setup stage is "installing"
    And within 30 seconds the install state has outcome "failed"
    When the host calls the tool "measure_document" again
    Then the setup stage is "failed"
    And the setup reason contains "install the sidecar environment"
    And the setup repair command is:
      """
      '{binary}' sidecar install --dir '{root}/data/sesame-street-reader'
      """
    And the result keeps the Go metrics
    And the stand-in installer was started 1 time
    When the stand-in installer now succeeds
    And I run the setup repair command in a shell
    Then the exit code is 0
    And the install state has outcome "ready"
    And the managed Sidecar interpreter exists
    When the host calls the tool "measure_document" again
    Then the setup stage is "ready"
    And the stand-in installer was started 2 times

  @unix
  Scenario: A repair command quotes a data directory with spaces and a single quote
    Given the data directory is "it's a data dir"
    And a stand-in installer on PATH that fails
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "always"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully."}
      """
    Then the setup stage is "installing"
    And within 30 seconds the install state has outcome "failed"
    When the host calls the tool "measure_document" again
    Then the setup stage is "failed"
    And the setup reason contains "install the sidecar environment"
    And the setup repair command is:
      """
      '{binary}' sidecar install --dir '{root}/it'\''s a data dir/sesame-street-reader'
      """
    And the result keeps the Go metrics
    And the stand-in installer was started 1 time
    When the stand-in installer now succeeds
    And I run the setup repair command in a shell
    Then the exit code is 0
    And the install state has outcome "ready"
    And the managed Sidecar interpreter exists
    When the host calls the tool "measure_document" again
    Then the setup stage is "ready"
    And the stand-in installer was started 2 times

  @unix
  Scenario: A failure persists across a server restart, and even always waits for the repair
    Given the data directory is "data"
    And a stand-in installer on PATH that fails
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "always"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully."}
      """
    And within 30 seconds the install state has outcome "failed"
    And the server stops cleanly when the host closes stdin
    And the MCP server is running
    And the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully.", "sections": [0]}
      """
    Then the setup stage is "failed"
    And the setup next step contains "repair"
    And the stand-in installer was started 1 time

  @unix
  Scenario: After a manual repair the next call returns all thirteen metrics from the real Sidecar
    Given the data directory is "data"
    And a stand-in installer on PATH that fails
    And the stand-in interpreter is the real Sidecar
    And a file "doc.md" containing:
      """
      # Intro

      The Order Service validates requests and calls the Billing API. Teams approve the plan.

      ## Review

      Everyone checks the notes before the meeting starts.
      """
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "always"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path": "doc.md"}
      """
    And within 30 seconds the install state has outcome "failed"
    And the host calls the tool "measure_document" with the arguments:
      """
      {"path": "doc.md"}
      """
    Then the setup stage is "failed"
    And the setup models report "spacy" unavailable
    And the setup models report "gliner" unavailable
    When the stand-in installer now succeeds
    And I run the setup repair command in a shell
    Then the exit code is 0
    When the host calls the tool "measure_document" with the arguments:
      """
      {"path": "doc.md"}
      """
    Then the setup stage is "ready"
    And the setup models report "spacy" available
    And the setup models report "gliner" available
    And every metric of the document is available
    And the shared values equal the output of "cogload --json doc.md"

  Scenario: An invalid install mode selects never and warns once on stderr
    Given the data directory is "data"
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "sometimes"
    And the MCP server is running
    When the host discovers the server on the 2026-07-28 path declaring form elicitation
    And the host calls the tool "measure_document" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully."}
      """
    And the host calls the tool "measure_sections" with the arguments:
      """
      {"text": "# Title\n\nThe reviewer reads every sentence carefully.", "sections": [0]}
      """
    Then the result does not ask for approval
    And the setup stage is "not_installed"
    When the server stops cleanly when the host closes stdin
    Then stderr mentions "is not valid; using never" exactly once
    And stderr contains "ask, always, never"
    And every line the server wrote to stdout is a JSON-RPC message
