## 1. Dependencies

- [x] 1.1 Update the flagged npm packages in `client/`
- [x] 1.2 Update the flagged npm packages in `docs/site/`
- [x] 1.3 Update `github.com/go-chi/chi/v5` to 5.3.0 or later (already done on `main`: chi left the module graph, alert fixed 2026-12-20)
- [x] 1.4 Resolve or dismiss the `github.com/docker/docker` alert (already done on `main`: left the module graph, alerts fixed 2026-12-20, nothing dismissed)

## 2. Cleanup

- [x] 2.1 Commit the `go fix` rewrites (already done on `main`: `go fix -diff` is clean)
