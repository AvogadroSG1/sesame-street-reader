#!/bin/sh
# Prints the version a labelled pull request releases.
#
# Usage: release-plan.sh <labels-json>
#   <labels-json>  the pull request's label names as a JSON array
#
# The pull request must carry exactly one of release:patch, release:minor and
# release:major. The base is the highest v* tag in the checkout, or v0.0.0.
# Exits 2 when the labels do not name exactly one bump.
set -eu

if [ "$#" -ne 1 ]; then
    echo "usage: release-plan.sh <labels-json>" >&2
    exit 2
fi

bumps="$(printf '%s' "$1" | jq -r '.[] | select(startswith("release:")) | ltrimstr("release:")')"
if [ "$(printf '%s\n' "$bumps" | grep -c .)" -ne 1 ]; then
    echo "error: a release needs exactly one release label, got: $(printf '%s' "$bumps" | tr '\n' ' ')" >&2
    exit 2
fi

latest="$(git tag -l 'v[0-9]*.[0-9]*.[0-9]*' --sort=-v:refname | head -n 1)"
"$(dirname "$0")/next-version.sh" "${latest:-v0.0.0}" "$bumps"
