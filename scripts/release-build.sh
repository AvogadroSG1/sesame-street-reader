#!/usr/bin/env bash
# Builds and tests a release, then builds and checks the Windows Release
# Artifact. Publishes nothing.
#
# Usage: release-build.sh <tag> <workdir>
#   <tag>      the release tag, such as v0.2.0
#   <workdir>  scratch directory, normally $RUNNER_TEMP
#
# Writes <workdir>/windows/dist/sesame-street-reader_windows_amd64.zip, its
# .sha256, and <workdir>/windows/scoop/sesame-street-reader.json. See
# docs/plans/windows-x64-distribution.md, "Release Artifact and Release
# Pipeline".
set -euo pipefail

if [ "$#" -ne 2 ]; then
    echo "usage: release-build.sh <tag> <workdir>" >&2
    exit 2
fi

tag="$1"
work="$2"
version="${tag#v}"
module=github.com/AvogadroSG1/sesame-street-reader

go build -ldflags "-X $module/cmd.version=$version" -o "$work/sesame-street-reader" .
"$work/sesame-street-reader" --version | grep -F "$version"
go vet ./...
# The features package needs the Python sidecar; ci covers it.
# shellcheck disable=SC2046 # one argument per package
go test -count=1 $(go list ./... | grep -v '/features$')

win="$work/windows"
dist="$win/dist"
zip="$dist/sesame-street-reader_windows_amd64.zip"
mkdir -p "$win/uv" "$dist" "$win/scoop"
# Default GOAMD64; cmd.sidecarRoot stays unset on Windows.
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath \
    -ldflags "-s -w -X $module/cmd.version=$version" \
    -o "$win/sesame-street-reader.exe" .
# The pinned uv: verify the hash before anything is extracted.
# shellcheck source=packaging/windows/uv.env
. packaging/windows/uv.env
curl -fsSL --retry 3 -o "$win/uv/uv-x86_64-pc-windows-msvc.zip" \
    "https://github.com/astral-sh/uv/releases/download/${UV_VERSION}/uv-x86_64-pc-windows-msvc.zip"
go run ./scripts/release-windows verify-uv-zip --zip "$win/uv/uv-x86_64-pc-windows-msvc.zip"
go run ./scripts/release-windows extract-uv --zip "$win/uv/uv-x86_64-pc-windows-msvc.zip" --out "$win/uv/uv.exe"
go run ./scripts/release-windows assemble-zip --exe "$win/sesame-street-reader.exe" --uv-exe "$win/uv/uv.exe" --out "$dist"
# Pre-publish checks: exactly 6 entries, matching .sha256, Scoop render.
go run ./scripts/release-windows verify-zip --zip "$zip"
go run ./scripts/release-windows render-scoop --version "$tag" --sha256-file "$zip.sha256" \
    --out "$win/scoop/sesame-street-reader.json"
test -s scripts/install.ps1
