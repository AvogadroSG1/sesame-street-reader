Feature: Cross-platform Sidecar runtime and output paths
  The same command behaves the same on macOS, Linux, and Windows x64.
  The Sidecar runs from a content-hashed copy of the embedded tunits.py in the
  per-user cache: <cache>/sesame-street-reader/sidecar-script/tunits-<sha256[:12]>.py.
  An absolute XDG_CACHE_HOME wins; otherwise the OS user cache directory is used.
  Scenarios tagged @windows run only on Windows; scenarios tagged @unix run only elsewhere.

  Scenario: The built-in Vocabulary Set path uses forward slashes on every OS
    Given a file "doc.md" containing:
      """
      # Notes

      The team ships the API to the cluster every week.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "vocabulary.sets.0.source" is "built-in"
    And the JSON at "vocabulary.sets.0.path" is "built-in/engineering.toml"

  Scenario: The Sidecar runs from a hashed script cache under an absolute XDG_CACHE_HOME
    Given the sidecar is installed
    And the environment variable "SESAME_SIDECAR_NO_DAEMON" is "1"
    And the cache directory is "xdg-cache"
    And a file "doc.md" containing:
      """
      # Notes

      The team ships the API to the cluster every week because the users need it.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.mean_t_unit_length.status" is "ok"
    And the Sidecar script cache under "xdg-cache" holds the embedded script

  Scenario: Without XDG_CACHE_HOME the script cache lives in the OS user cache directory
    Given the sidecar is installed
    And the environment variable "SESAME_SIDECAR_NO_DAEMON" is "1"
    And a file "doc.md" containing:
      """
      # Notes

      The team ships the API to the cluster every week because the users need it.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.mean_t_unit_length.status" is "ok"
    And the Sidecar script cache in the user cache directory holds the embedded script

  Scenario: A corrupted cached script is repaired before the Sidecar launches
    Given the sidecar is installed
    And the environment variable "SESAME_SIDECAR_NO_DAEMON" is "1"
    And the cache directory is "xdg-cache"
    And the Sidecar script cache under "xdg-cache" holds a corrupted script
    And a file "doc.md" containing:
      """
      # Notes

      The team ships the API to the cluster every week because the users need it.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.mean_t_unit_length.status" is "ok"
    And the Sidecar script cache under "xdg-cache" holds the embedded script

  @windows
  Scenario: Windows ignores the Unix daemon environment variables
    Given the sidecar is installed
    And the environment variable "SESAME_SIDECAR_NO_DAEMON" is "0"
    And the environment variable "SESAME_SIDECAR_IDLE_TIMEOUT" is "not-a-duration"
    And a file "doc.md" containing:
      """
      # Notes

      The team ships the API to the cluster every week because the users need it.
      """
    When I run "cogload --json doc.md"
    Then the exit code is 0
    And the JSON at "document.mean_t_unit_length.status" is "ok"
    And stderr does not contain "SESAME_SIDECAR"
