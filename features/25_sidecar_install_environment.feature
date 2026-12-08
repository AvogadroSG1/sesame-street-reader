Feature: Sidecar install environment and interpreter layout per OS
  `sidecar install` provisions the Sidecar with uv under the Sidecar root.
  A fake uv on PATH records the environment it was given, so these scenarios
  check what the command hands to uv without downloading anything.
  Paths use {root} for the scenario's home directory and "/" as the separator;
  each step converts them to the host OS separator.
  On Windows the venv interpreter is .venv\Scripts\python.exe; elsewhere it is .venv/bin/python.

  @unix
  Scenario: The missing-interpreter error names the Unix venv layout
    Given a fake uv on PATH that records its environment and succeeds
    And the data directory is "data"
    When I run "sidecar install"
    Then the exit code is 1
    And stderr contains the path "{root}/data/sesame-street-reader/sidecar/.venv/bin/python"

  @unix
  Scenario: A Unix user-root install leaves the uv cache, managed Python, and model cache alone
    Given a fake uv on PATH that records its environment and fails
    And the data directory is "data"
    When I run "sidecar install"
    Then the exit code is 1
    And the recorded uv environment has "UV_PROJECT_ENVIRONMENT" set to the path "{root}/data/sesame-street-reader/sidecar/.venv"
    And the recorded uv environment does not set "UV_MANAGED_PYTHON"
    And the recorded uv environment does not set "UV_CACHE_DIR"
    And the recorded uv environment does not set "SESAME_MODEL_CACHE"

  @windows
  Scenario: The missing-interpreter error names the Windows venv layout
    Given a fake uv on PATH that records its environment and succeeds
    And the data directory is "data"
    When I run "sidecar install"
    Then the exit code is 1
    And stderr contains the path "{root}/data/sesame-street-reader/sidecar/.venv/Scripts/python.exe"

  @windows
  Scenario: Windows installs under LOCALAPPDATA with managed Python, a local uv cache, and a local model cache
    Given a fake uv on PATH that records its environment and fails
    And the local app data directory is "localappdata"
    When I run "sidecar install"
    Then the exit code is 1
    And the recorded uv environment has "UV_PROJECT_ENVIRONMENT" set to the path "{root}/localappdata/sesame-street-reader/sidecar/.venv"
    And the recorded uv environment has "UV_MANAGED_PYTHON" set to "1"
    And the recorded uv environment has "UV_CACHE_DIR" set to the path "{root}/localappdata/sesame-street-reader/uv-cache"
    And the recorded uv environment has "SESAME_MODEL_CACHE" set to the path "{root}/localappdata/sesame-street-reader/models"

  @windows
  Scenario: An absolute XDG_DATA_HOME wins over LOCALAPPDATA on Windows
    Given a fake uv on PATH that records its environment and fails
    And the local app data directory is "localappdata"
    And the data directory is "data"
    When I run "sidecar install"
    Then the exit code is 1
    And the recorded uv environment has "UV_PROJECT_ENVIRONMENT" set to the path "{root}/data/sesame-street-reader/sidecar/.venv"
    And the recorded uv environment has "UV_CACHE_DIR" set to the path "{root}/data/sesame-street-reader/uv-cache"

  @windows
  Scenario: Caller-set uv and model caches are kept on Windows
    Given a fake uv on PATH that records its environment and fails
    And the local app data directory is "localappdata"
    And the environment variable "UV_CACHE_DIR" is the path "{root}/my-uv-cache"
    And the environment variable "SESAME_MODEL_CACHE" is the path "{root}/my-models"
    When I run "sidecar install"
    Then the exit code is 1
    And the recorded uv environment has "UV_CACHE_DIR" set to the path "{root}/my-uv-cache"
    And the recorded uv environment has "SESAME_MODEL_CACHE" set to the path "{root}/my-models"
