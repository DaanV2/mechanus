#!/usr/bin/env bash
# Reads changed file paths on stdin and prints `area=true|false` for every area, which decides the
# jobs that run. With `all` as argument, or a path it does not know, every area is true.
set -euo pipefail

areas=(workflows proto server client docker multiarch e2e release openspec docs godeps npmdeps image)
declare -A on
for area in "${areas[@]}"; do on[$area]=false; done

mark() { for area in "$@"; do on[$area]=true; done; }
# godeps, npmdeps and image (the Dockerfile) only matter for refreshing caches on main
all() { mark workflows proto server client docker multiarch e2e release openspec docs; }

[[ "${1:-}" == "all" ]] && all

while IFS= read -r path; do
  [[ -z "$path" ]] && continue

  # Dependencies, on top of the area the file is in
  case "$path" in
    server/go.mod | server/go.sum) mark godeps multiarch proto ;;
    client/package.json | client/package-lock.json) mark npmdeps multiarch ;;
    Dockerfile | .dockerignore) mark image ;;
    server/proto/* | client/src/proto/*) mark proto ;;
    server/cmd/* | server/infrastructure/*) mark docs ;;
    docs/examples/*) mark server docker e2e ;; # read by a server test, mounted by the e2e tests
  esac

  case "$path" in
    .github/workflows/* | .github/actions/* | .github/scripts/* | .justfile) all ;;
    CLAUDE.md | AGENTS.md | .claude/* | .agents/* | .vscode/* | .github/* | docker/*) ;;
    docker-compose.yaml | .gitignore | .gitattributes | .editorconfig) ;;
    shared/proto/* | buf*.yaml) mark proto server client docker e2e release ;;
    server/* | go.work*) mark server docker e2e release ;;
    client/*) mark client docker e2e release ;;
    tests/*) mark docker e2e ;;
    Dockerfile | .dockerignore) mark docker multiarch e2e ;;
    .goreleaser.yaml | LICENSE | README.md) mark release ;;
    docs/openspec/*) mark openspec ;;
    docs/*) mark docs ;;
    *) all ;;
  esac
done

for area in "${areas[@]}"; do echo "$area=${on[$area]}"; done
