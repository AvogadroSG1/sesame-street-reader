Feature: Windows packaging inputs: bundled uv pin and Scoop manifest template
  release.yml builds the Windows Release Artifact on Ubuntu with
  `go run ./scripts/release-windows`. The bundled uv is pinned in
  packaging/windows/uv.env (UV_VERSION >= 0.6.8 and UV_ZIP_SHA256 for
  uv-x86_64-pc-windows-msvc.zip) beside its vendored licences. The Scoop manifest
  is rendered from the committed template packaging/windows/scoop/sesame-street-reader.json.
  In these steps, {root} is the scenario's home directory.

  Scenario: The bundled uv pin and its licences are checked in
    When I run the repository tool "release-windows" with "check-uv-pin"
    Then the exit code is 0
    And stdout contains "uv-x86_64-pc-windows-msvc.zip"
    And the repository file "packaging/windows/uv.env" exists
    And the repository file "packaging/windows/LICENSE-MIT" exists
    And the repository file "packaging/windows/LICENSE-APACHE" exists

  Scenario: The Scoop manifest renders from a tag and the zip checksum
    When I run the repository tool "release-windows" with "render-scoop --version v1.2.3 --sha256 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef --out {root}/scoop.json"
    Then the exit code is 0
    And the JSON file "{root}/scoop.json" at "version" is "1.2.3"
    And the JSON file "{root}/scoop.json" at "architecture.64bit.url" is "https://github.com/AvogadroSG1/sesame-street-reader/releases/download/v1.2.3/sesame-street-reader_windows_amd64.zip"
    And the JSON file "{root}/scoop.json" at "architecture.64bit.hash" is "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
    And the JSON file "{root}/scoop.json" at "architecture.32bit" does not exist
    And the JSON file "{root}/scoop.json" at "architecture.arm64" does not exist
    And the JSON file "{root}/scoop.json" at "bin" is "sesame-street-reader.exe"
    And the JSON file "{root}/scoop.json" at "persist" does not exist
    And the JSON file "{root}/scoop.json" at "post_install" contains "sidecar install"
    And the JSON file "{root}/scoop.json" at "post_install" contains "$global"
    And the JSON file "{root}/scoop.json" at "post_install" contains "$LASTEXITCODE"
    And the JSON file "{root}/scoop.json" at "notes" contains "Remove-Item -Recurse -Force"
    And the JSON file "{root}/scoop.json" at "notes" contains "$env:LOCALAPPDATA\sesame-street-reader"

  Scenario: An unversioned tag or a malformed checksum is refused
    When I run the repository tool "release-windows" with "render-scoop --version latest --sha256 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef --out {root}/scoop.json"
    Then the exit code is not 0
    And the file "../scoop.json" does not exist
    When I run the repository tool "release-windows" with "render-scoop --version v1.2.3 --sha256 not-a-hash --out {root}/scoop.json"
    Then the exit code is not 0
    And the file "../scoop.json" does not exist
