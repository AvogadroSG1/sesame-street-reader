#!/usr/bin/env bash
# Builds one MCPB Bundle and validates it. Publishes nothing.
#
# Usage: mcpb-build.sh <platform> <version> <workdir>
#   <platform>  darwin-arm64 or windows-amd64
#   <version>   the bundle version X.Y.Z, without a leading v
#   <workdir>   scratch directory, normally $RUNNER_TEMP
#
# Writes <workdir>/mcpb/<platform>/dist/sesame-street-reader_<os>_<arch>.mcpb
# and its .sha256. The official uv archive is checked against its pin
# (packaging/windows/uv.env, packaging/macos/uv.env) before anything is
# extracted from it. Both pins must name one uv version.
set -euo pipefail

if [ "$#" -ne 3 ]; then
    echo "usage: mcpb-build.sh <platform> <version> <workdir>" >&2
    exit 2
fi

platform="$1"
version="$2"
work="$3/mcpb/$platform"
module=github.com/AvogadroSG1/sesame-street-reader

case "$platform" in
darwin-arm64)
    goos=darwin goarch=arm64 exe=sesame-street-reader archive=uv-aarch64-apple-darwin.tar.gz
    ;;
windows-amd64)
    goos=windows goarch=amd64 exe=sesame-street-reader.exe archive=uv-x86_64-pc-windows-msvc.zip
    ;;
*)
    echo "mcpb-build.sh: platform must be darwin-arm64 or windows-amd64, got '$platform'" >&2
    exit 2
    ;;
esac

mkdir -p "$work/dist"
# Fails when the Windows and macOS uv pins name different versions.
go run ./scripts/mcpb check-uv-pins
# shellcheck source=packaging/windows/uv.env
. packaging/windows/uv.env

CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -trimpath \
    -ldflags "-s -w -X $module/cmd.version=$version" \
    -o "$work/$exe" .
curl -fsSL --retry 3 -o "$work/$archive" \
    "https://github.com/astral-sh/uv/releases/download/${UV_VERSION}/${archive}"
go run ./scripts/mcpb assemble --platform "$platform" --version "$version" \
    --exe "$work/$exe" --uv-archive "$work/$archive" --out "$work/dist"
bundle=$(ls "$work"/dist/*.mcpb)
go run ./scripts/mcpb verify --platform "$platform" --bundle "$bundle" --uv-archive "$work/$archive"
