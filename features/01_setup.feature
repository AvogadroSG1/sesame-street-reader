Feature: One-command setup
  A new contributor installs everything the tool needs with mise.

  Scenario: The setup tasks exist
    Then the mise task "setup" is defined
    And the mise task "install" is defined
    And the mise task "setup:l2sca" is defined
    And the mise task "bdd" is defined
