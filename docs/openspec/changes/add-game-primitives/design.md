# Design

## Context

Primitives live in scene state (per entity) and campaign settings (bar definitions). See proposal.md for scope.

## Decisions

- No rules engine and no dice: values are entered by people, the system only tracks and shows them

## Open Questions

- What lowers a condition's round counter, now that rounds belong to `add-initiative-tracker`?
