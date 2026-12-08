Feature: Cross-OS parity corpus capture and comparison
  parity.yml runs `go run ./scripts/parity capture` on macOS and Windows, then
  `go run ./scripts/parity compare` on the two captures. Output MUST be
  byte-identical after normalizing only the host user and project config
  directory prefixes. Built-in paths, floats, and table digits are never normalized.
  The checked-in manifest is testdata/parity/manifest.txt: one repo-relative
  Markdown path per line. It lists 8 to 10 documents, including SETUP.md and the
  synthetic 2-level folder cascade under testdata/parity/cascade/.
  In these steps, {root} is the scenario's home directory and {binary} is the built command.

  Scenario: The manifest covers the required documents
    When I run the parity tool with "manifest"
    Then the exit code is 0
    And stdout contains "SETUP.md"
    And stdout contains "testdata/parity/cascade/"
    And the parity tool printed between 8 and 10 documents

  Scenario: Every manifest document reports all 13 metrics as ok
    Given the sidecar is installed
    When I run the parity tool with "capture --binary {binary} --out {root}/capture"
    Then the exit code is 0
    And stdout contains "13/13 metrics ok"
    And stdout does not contain "FAIL"
    And the file "../capture/SETUP.md.json" exists
    And the file "../capture/SETUP.md.txt" exists

  Scenario: Captures from different config locations compare equal
    Given the sidecar is installed
    When I run the parity tool with "capture --binary {binary} --out {root}/a --config-root {root}/host-a"
    Then the exit code is 0
    When I run the parity tool with "capture --binary {binary} --out {root}/b --config-root {root}/elsewhere/host-b"
    Then the exit code is 0
    When I run the parity tool with "compare {root}/a {root}/b"
    Then the exit code is 0
    And stdout contains "0 differences"

  Scenario: A changed table digit is a parity failure
    Given the sidecar is installed
    When I run the parity tool with "capture --binary {binary} --out {root}/a"
    Then the exit code is 0
    When I run the parity tool with "capture --binary {binary} --out {root}/b"
    Then the exit code is 0
    Given the captured table "{root}/b/SETUP.md.txt" has one digit changed
    When I run the parity tool with "compare {root}/a {root}/b"
    Then the exit code is 1
    And stdout contains "SETUP.md.txt"

  Scenario: CRLF copies of every document match their LF originals
    Given the sidecar is installed
    When I run the parity tool with "capture --binary {binary} --out {root}/lf"
    Then the exit code is 0
    When I run the parity tool with "capture --binary {binary} --out {root}/crlf --crlf"
    Then the exit code is 0
    When I run the parity tool with "compare {root}/lf {root}/crlf"
    Then the exit code is 0
    And stdout contains "0 differences"
