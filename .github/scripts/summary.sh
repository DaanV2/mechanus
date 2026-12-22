#!/usr/bin/env bash
# Reads "name<TAB>conclusion<TAB>url" lines of a run's jobs and writes a Markdown report: failed
# jobs first, then successful ones. Skipped jobs and jobs still running are left out.
set -euo pipefail

failed=()
passed=()
while IFS=$'\t' read -r name conclusion url; do
  case "$conclusion" in
    success) passed+=("- ✅ [$name]($url)") ;;
    running | skipped | neutral) ;;
    *) failed+=("- ❌ [$name]($url): $conclusion") ;;
  esac
done

echo "## Checks: ${#passed[@]} successful, ${#failed[@]} failed"
if ((${#failed[@]})); then
  printf '\n### Failed\n\n'
  printf '%s\n' "${failed[@]}"
fi
if ((${#passed[@]})); then
  printf '\n### Successful\n\n'
  printf '%s\n' "${passed[@]}"
fi
