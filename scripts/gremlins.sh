#!/bin/sh
# Mutation-test Go packages with gremlins. Workers, the timeout and the efficacy
# floor come from .gremlins.yaml. With no arguments it covers the packages whose
# tests are fast enough to run on every change.
set -eu

if [ "$#" -eq 0 ]; then
  set -- ./cmd ./internal/textstat ./internal/vocabulary
fi

for path in "$@"; do
  if [ ! -d "$path" ]; then
    echo "gremlins: $path is not a directory" >&2
    exit 2
  fi
  echo "==> gremlins $path"
  gremlins unleash --output-statuses l "$path"
done
