#!/bin/sh
# Prints the semantic version that follows <current> for a <bump>.
#
# Usage: next-version.sh <current> <bump>
#   <current>  a version such as v0.1.4
#   <bump>     patch, minor or major
#
# Exits 2 on a bad argument.
set -eu

if [ "$#" -ne 2 ]; then
    echo "usage: next-version.sh <current> <bump>" >&2
    exit 2
fi

current="$1"
bump="$2"

if ! printf '%s\n' "$current" | grep -Eq '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'; then
    echo "error: '$current' is not a version such as v0.1.4" >&2
    exit 2
fi

rest="${current#v}"
major="${rest%%.*}"
rest="${rest#*.}"
minor="${rest%%.*}"
patch="${rest#*.}"

case "$bump" in
    patch) patch=$((patch + 1)) ;;
    minor) minor=$((minor + 1)); patch=0 ;;
    major) major=$((major + 1)); minor=0; patch=0 ;;
    *)
        echo "error: '$bump' is not patch, minor or major" >&2
        exit 2
        ;;
esac

echo "v$major.$minor.$patch"
