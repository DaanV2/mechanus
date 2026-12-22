#!/usr/bin/env bash
# Tests of changes.sh, verdict.sh and summary.sh: `bash .github/scripts/test.sh`
set -euo pipefail
cd "$(dirname "$0")"

fail=0
expect() { # expect <name> <expected> <actual>
  [[ "$2" == "$3" ]] && return
  printf 'FAIL %s\n  expected: %s\n  actual:   %s\n' "$1" "$2" "$3"
  fail=1
}

areas() { printf '%s\n' "$@" | bash changes.sh | sed -n 's/=true$//p' | paste -sd' '; }
every="workflows proto server client docker multiarch e2e release openspec docs"

expect "openspec only" "openspec" "$(areas docs/openspec/changes/x/tasks.md)"
expect "agent files" "" "$(areas CLAUDE.md .claude/skills/x/SKILL.md .github/labeler.yml)"
expect "documentation" "docs" "$(areas docs/development.md CLAUDE.md)"
expect "client" "client docker e2e release" "$(areas client/src/app.css)"
expect "server engine" "server docker e2e release" "$(areas server/engine/a.go)"
expect "server cmd" "server docker e2e release docs" "$(areas server/cmd/a.go)"
expect "go dependencies" "proto server docker multiarch e2e release godeps" "$(areas server/go.sum)"
expect "proto" "proto server client docker e2e release" "$(areas shared/proto/a/v1/a.proto)"
expect "examples" "server docker e2e docs" "$(areas docs/examples/battlemap/a.json)"
expect "tests" "docker e2e" "$(areas tests/tests/a.spec.ts)"
expect "dockerfile" "docker multiarch e2e image" "$(areas Dockerfile)"
expect "workflows" "$every" "$(areas .github/workflows/pr.yaml)"
expect "unknown path" "$every" "$(areas something-new/file)"
expect "all" "$every" "$(bash changes.sh all < /dev/null | sed -n 's/=true$//p' | paste -sd' ')"

verdict() { NEEDS="$1" bash verdict.sh > /dev/null 2>&1 && echo pass || echo block; }
ok='"changes":{"result":"success"}'
expect "skips are ignored" pass "$(verdict "{$ok,\"a\":{\"result\":\"success\"},\"b\":{\"result\":\"skipped\"}}")"
expect "failure blocks" block "$(verdict "{$ok,\"a\":{\"result\":\"failure\"}}")"
expect "cancel blocks" block "$(verdict "{$ok,\"a\":{\"result\":\"cancelled\"}}")"
expect "no detection blocks" block "$(verdict '{"changes":{"result":"skipped"},"a":{"result":"skipped"}}')"

report="$(printf 'A\tsuccess\tu\nB\tfailure\tu\nC\tskipped\tu\nD\trunning\tu\n' | bash summary.sh)"
expect "summary counts" "## Checks: 1 successful, 1 failed" "$(head -1 <<< "$report")"
expect "summary order" "- ❌ [B](u): failure|- ✅ [A](u)" "$(grep '^- ' <<< "$report" | paste -sd'|')"

((fail)) || echo "All script tests passed"
exit "$fail"
