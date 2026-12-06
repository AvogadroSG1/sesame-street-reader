#!/bin/sh
# Checks that a labelled pull request can release, and prints its tag.
#
# Usage: release-version.sh <labels-json>
#   <labels-json>  the pull request's label names as a JSON array
#
# Run from the repository root of a checkout with all tags. The formula must
# name the version release-plan.sh computes, and that tag must not exist.
# Exits 1 when a check fails and 2 when the labels do not name one bump.
set -eu

if [ "$#" -ne 1 ]; then
    echo "usage: release-version.sh <labels-json>" >&2
    exit 2
fi

expected="$("$(dirname "$0")/release-plan.sh" "$1")"
formula="$(sed -n 's/.*tag: "\(v[0-9.]*\)".*/\1/p' Formula/sesame-street-reader.rb)"
if [ "$formula" != "$expected" ]; then
    echo "::error::The formula names '$formula' but this release is $expected. Before merge, wait for release-prepare to set it. After merge, another release merged first: open a new labelled pull request." >&2
    exit 1
fi
if git rev-parse -q --verify "refs/tags/$expected" >/dev/null; then
    echo "::error::The tag $expected already exists." >&2
    exit 1
fi
printf '%s\n' "$expected"
