Feature: Opt-in host registration saves one verified entry, or says how to do it by hand
  A user opts into the MCP server for one host with mcp register. Installers
  never touch host settings. Registration saves one per-user stdio entry through
  the host's own command line (Codex and Pi), or prints one mergeable JSON
  object (Oh My Pi). It saves the consent mode and folders it was given, leaves
  an exact match alone, never replaces or removes an entry, and never starts
  model setup. Fake host command lines stand in for Codex and Pi, and no real
  host is ever run.

  Scenario: Codex gets an absent entry with the default mode and the registration directory as read-only
    Given the environment variable "SESAME_MCP_AUTO_INSTALL" is "always"
    And a fake Codex host on PATH
    When I run mcp register with the arguments:
      """
      --host
      codex
      --executable
      {binary}
      """
    Then the exit code is 0
    And stdout contains "Registered"
    And the host command was asked to add 1 server
    And the host command was asked to add with the argument "SESAME_MCP_AUTO_INSTALL=ask"
    And the home file ".codex/config.toml" does not contain "always"

  Scenario: Pi saves the chosen mode and each folder group as one argument per path
    Given a fake Pi host on PATH
    And an empty directory "Team Docs" exists
    And an empty directory "notes" exists
    And an empty directory "project" exists
    When I run mcp register with the arguments:
      """
      --host
      pi
      --auto-install
      never
      --executable
      {binary}
      --read-only
      {work}/Team Docs
      {work}/notes
      --writable
      {work}/project
      """
    Then the exit code is 0
    And the JSON in the home file ".pi/agent/mcp.json" at "mcpServers.sesame-street-reader.env.SESAME_MCP_AUTO_INSTALL" is "never"
    And the JSON in the home file ".pi/agent/mcp.json" at "mcpServers.sesame-street-reader.args.1" is "--read-only"
    And the JSON in the home file ".pi/agent/mcp.json" at "mcpServers.sesame-street-reader.args.2" is the path "{work}/Team Docs"
    And the JSON in the home file ".pi/agent/mcp.json" at "mcpServers.sesame-street-reader.args.3" is the path "{work}/notes"
    And the JSON in the home file ".pi/agent/mcp.json" at "mcpServers.sesame-street-reader.args.4" is "--writable"
    And the JSON in the home file ".pi/agent/mcp.json" at "mcpServers.sesame-street-reader.args.5" is the path "{work}/project"

  Scenario: Omitted folder flags save the registration directory as read-only
    Given a fake Pi host on PATH
    When I run mcp register with the arguments:
      """
      --host
      pi
      --executable
      {binary}
      """
    Then the exit code is 0
    And the JSON in the home file ".pi/agent/mcp.json" at "mcpServers.sesame-street-reader.args.1" is "--read-only"
    And the JSON in the home file ".pi/agent/mcp.json" at "mcpServers.sesame-street-reader.args.2" is the path "{work}"

  Scenario: An identical Pi entry succeeds without a write
    Given a fake Pi host on PATH
    And a home file ".pi/agent/mcp.json" with the paths expanded:
      """
      {"mcpServers":{"sesame-street-reader":{"command":"{binary_json}","args":["mcp","--read-only","{work_json}"],"env":{"SESAME_MCP_AUTO_INSTALL":"ask"}}}}
      """
    When I run mcp register with the arguments:
      """
      --host
      pi
      --executable
      {binary}
      """
    Then the exit code is 0
    And stdout contains "already has an identical"
    And the host command was asked to add 0 servers

  Scenario: A different Pi entry stops with recovery steps and is left as it was
    Given a fake Pi host on PATH
    And a home file ".pi/agent/mcp.json" with the paths expanded:
      """
      {"mcpServers":{"sesame-street-reader":{"command":"{binary_json}","args":["mcp","--read-only","{work_json}"],"env":{"SESAME_MCP_AUTO_INSTALL":"never"}}}}
      """
    When I run mcp register with the arguments:
      """
      --host
      pi
      --executable
      {binary}
      """
    Then the exit code is 1
    And stdout is empty
    And stderr contains "pi mcp remove sesame-street-reader"
    And stderr contains "Nothing was changed"
    And the host command was asked to add 0 servers
    And the home file ".pi/agent/mcp.json" contains "never"

  Scenario: A disabled Codex entry stops with recovery steps and is left as it was
    Given a fake Codex host on PATH
    And a home file ".codex/config.toml" with the paths expanded:
      """
      [mcp_servers.sesame-street-reader]
      command = '{binary}'
      args = ["mcp", "--read-only", '{work}']
      enabled = false

      [mcp_servers.sesame-street-reader.env]
      SESAME_MCP_AUTO_INSTALL = "ask"
      """
    When I run mcp register with the arguments:
      """
      --host
      codex
      --executable
      {binary}
      """
    Then the exit code is 1
    And stderr contains "disabled"
    And stderr contains "codex mcp remove sesame-street-reader"
    And the host command was asked to add 0 servers
    And the home file ".codex/config.toml" contains "enabled = false"

  Scenario: An unsupported host version falls back to manual steps without claiming success
    Given the environment variable "FAKEHOST_VERSION" is "codex-cli 0.178.0"
    And a fake Codex host on PATH
    When I run mcp register with the arguments:
      """
      --host
      codex
      --executable
      {binary}
      """
    Then the exit code is 1
    And stdout is empty
    And stderr contains "not supported"
    And stderr contains "Manual setup"
    And stderr contains "SESAME_MCP_AUTO_INSTALL=ask"
    And stderr contains "codex mcp remove sesame-street-reader"
    And the host command was asked to add 0 servers
    And the home file ".codex/config.toml" does not exist

  Scenario: A missing host falls back to manual steps without claiming success
    Given no host command is on PATH
    When I run mcp register with the arguments:
      """
      --host
      pi
      --executable
      {binary}
      """
    Then the exit code is 1
    And stdout is empty
    And stderr contains "not on PATH"
    And stderr contains "Manual setup"
    And the home file ".pi/agent/mcp.json" does not exist

  @unix
  Scenario: The Homebrew install saves the linked bin path, not the versioned Cellar path
    Given a Homebrew install of the command
    When I run mcp register with the arguments:
      """
      --host
      omp
      """
    Then the exit code is 0
    And the JSON at "mcpServers.sesame-street-reader.command" is the path "{root}/brew/bin/sesame-street-reader"

  Scenario: An executable that fails the check is refused
    Given a fake Pi host on PATH
    And a file "other-copy" containing:
      """
      not this binary
      """
    When I run mcp register with the arguments:
      """
      --host
      pi
      --executable
      {work}/other-copy
      """
    Then the exit code is 2
    And stderr contains "--executable"
    And the host command was asked to add 0 servers

  Scenario: Oh My Pi gets exactly one JSON object on stdout and its status on stderr
    Given an empty directory "Team Drafts" exists
    When I run mcp register with the arguments:
      """
      --host
      omp
      --executable
      {binary}
      --writable
      {work}/Team Drafts
      """
    Then the exit code is 0
    And stdout is exactly one JSON object
    And the JSON at "mcpServers.sesame-street-reader.type" is "stdio"
    And the JSON at "mcpServers.sesame-street-reader.command" is the path "{binary}"
    And the JSON at "mcpServers.sesame-street-reader.args.0" is "mcp"
    And the JSON at "mcpServers.sesame-street-reader.args.1" is "--writable"
    And the JSON at "mcpServers.sesame-street-reader.args.2" is the path "{work}/Team Drafts"
    And the JSON at "mcpServers.sesame-street-reader.env.SESAME_MCP_AUTO_INSTALL" is "ask"
    And stderr contains "pending"
    And stderr contains "/mcp test sesame-street-reader"
    And stderr contains "/mcp remove sesame-street-reader --scope user"

  Scenario: An implicit home grant is rejected before anything runs
    Given a fake Codex host on PATH
    When I run mcp register from the home directory with the arguments:
      """
      --host
      codex
      --executable
      {binary}
      """
    Then the exit code is 2
    And stderr contains "home directory"
    And the host command was asked to add 0 servers

  Scenario: An empty folder group is rejected before anything runs
    Given a fake Codex host on PATH
    When I run mcp register with the arguments:
      """
      --host
      codex
      --executable
      {binary}
      --read-only
      --writable
      {work}
      """
    Then the exit code is 2
    And stderr contains "--read-only has no folder"
    And the host command was asked to add 0 servers

  Scenario: Registration never starts model setup
    Given a fake uv on PATH that records its environment and succeeds
    And the data directory is "data"
    And the environment variable "SESAME_MCP_AUTO_INSTALL" is "always"
    And a fake Codex host on PATH
    When I run mcp register with the arguments:
      """
      --host
      codex
      --executable
      {binary}
      """
    Then the exit code is 0
    And the fake uv was never run
    And the directory "data/sesame-street-reader" does not exist

  Scenario: Pi saves --writable-anywhere as the folder argument
    Given a fake Pi host on PATH
    When I run mcp register with the arguments:
      """
      --host
      pi
      --executable
      {binary}
      --writable-anywhere
      """
    Then the exit code is 0
    And the JSON in the home file ".pi/agent/mcp.json" at "mcpServers.sesame-street-reader.args.0" is "mcp"
    And the JSON in the home file ".pi/agent/mcp.json" at "mcpServers.sesame-street-reader.args.1" is "--writable-anywhere"

  Scenario: --writable-anywhere combined with --read-only is rejected before anything runs
    Given a fake Codex host on PATH
    When I run mcp register with the arguments:
      """
      --host
      codex
      --executable
      {binary}
      --writable-anywhere
      --read-only
      {work}
      """
    Then the exit code is 2
    And stderr contains "--writable-anywhere cannot be combined with --read-only or --writable"
    And the host command was asked to add 0 servers
