#!/usr/bin/env bash
# Reads the `needs` context as JSON and fails unless every job succeeded or was skipped. When there
# is a `changes` job it must have succeeded: if it fails, everything that depends on it is skipped.
set -euo pipefail

jq -r 'to_entries[] | "\(.key): \(.value.result)"' <<< "${NEEDS:?}"
jq -e '
  (if has("changes") then .changes.result == "success" else true end)
  and all(.[]; .result == "success" or .result == "skipped")
' <<< "$NEEDS" > /dev/null || {
  echo "::error::Not every check succeeded, see the summary"
  exit 1
}
