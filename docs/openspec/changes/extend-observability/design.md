# Design

## Context

See proposal.md. The client handles most failures itself and writes them with `console.error`, so only watching for
uncaught errors would miss them.

## Goals / Non-Goals

**Goals:** a page that breaks in a tested flow fails the test.

**Non-Goals:** reporting browser errors to the server. An error on a real screen during a game is still only in that
browser's console. Decided on 2026-12-19: no new endpoint to protect against flooding and keep secrets out of, the
tests are enough.

## Decisions

- Both uncaught errors and `console.error` fail a test, in every context the test opens.
- Two browser notices are ignored: "Failed to load resource", written for every 4xx / 5xx response that tests provoke
  on purpose, and WebKit's "ResizeObserver loop completed with undelivered notifications", which only delays a resize.
  What the app can't handle it logs or throws itself.
- A test that provokes an error on purpose names it with the `allowedErrors` option, one expression per file.
- One fixture file per suite: `client/tests` and `tests/` are separate npm packages.
