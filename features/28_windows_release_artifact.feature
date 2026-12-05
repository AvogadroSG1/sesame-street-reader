Feature: Windows Release Artifact assembly and pre-publish checks
  release.yml builds the Windows Release Artifact on Ubuntu with
  `go run ./scripts/release-windows`. The zip is
  sesame-street-reader_windows_amd64.zip with exactly six entries, beside a
  sha256sum-format .sha256 file. The downloaded uv zip is checked against
  UV_ZIP_SHA256 in packaging/windows/uv.env before anything is extracted.
  In these steps, {root} is the scenario's home directory and "../x" is {root}/x.

  Background:
    Given a file "../in/sesame-street-reader.exe" containing:
      """
      fake windows executable
      """
    And a file "../in/uv.exe" containing:
      """
      fake uv executable
      """

  Scenario: The zip holds exactly the six release entries and a matching checksum
    When I run the repository tool "release-windows" with "assemble-zip --exe {root}/in/sesame-street-reader.exe --uv-exe {root}/in/uv.exe --out {root}/dist"
    Then the exit code is 0
    And the zip "{root}/dist/sesame-street-reader_windows_amd64.zip" has exactly the entries:
      """
      sesame-street-reader.exe
      LICENSE
      NOTICE
      uv/uv.exe
      uv/LICENSE-MIT
      uv/LICENSE-APACHE
      """
    And the zip "{root}/dist/sesame-street-reader_windows_amd64.zip" entry "uv/uv.exe" equals the file "../in/uv.exe"
    And the zip "{root}/dist/sesame-street-reader_windows_amd64.zip" entry "uv/LICENSE-MIT" equals the repository file "packaging/windows/LICENSE-MIT"
    And the file "../dist/sesame-street-reader_windows_amd64.zip.sha256" is the sha256sum line for "../dist/sesame-street-reader_windows_amd64.zip"
    When I run the repository tool "release-windows" with "verify-zip --zip {root}/dist/sesame-street-reader_windows_amd64.zip"
    Then the exit code is 0
    And stdout contains "6 entries"

  Scenario: A tampered checksum fails the pre-publish check
    When I run the repository tool "release-windows" with "assemble-zip --exe {root}/in/sesame-street-reader.exe --uv-exe {root}/in/uv.exe --out {root}/dist"
    Then the exit code is 0
    Given a file "../dist/sesame-street-reader_windows_amd64.zip.sha256" containing:
      """
      0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef  sesame-street-reader_windows_amd64.zip
      """
    When I run the repository tool "release-windows" with "verify-zip --zip {root}/dist/sesame-street-reader_windows_amd64.zip"
    Then the exit code is not 0
    And stderr contains "sha256"

  Scenario: An extra entry fails the pre-publish check
    Given a zip "{root}/dist/sesame-street-reader_windows_amd64.zip" with a sha256sum file and the entries:
      """
      sesame-street-reader.exe
      LICENSE
      NOTICE
      uv/uv.exe
      uv/uvx.exe
      uv/LICENSE-MIT
      uv/LICENSE-APACHE
      """
    When I run the repository tool "release-windows" with "verify-zip --zip {root}/dist/sesame-street-reader_windows_amd64.zip"
    Then the exit code is not 0
    And stderr contains "uv/uvx.exe"

  Scenario: A uv download that does not match the pin is refused
    Given a file "../download/uv-x86_64-pc-windows-msvc.zip" containing:
      """
      not the pinned uv release
      """
    When I run the repository tool "release-windows" with "verify-uv-zip --zip {root}/download/uv-x86_64-pc-windows-msvc.zip"
    Then the exit code is not 0
    And stderr contains "UV_ZIP_SHA256"
