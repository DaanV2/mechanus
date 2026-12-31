# Design

## Context

The event bus tells what happened but not who did it. Messages of the event API are kept in memory only.

## Open Questions

- What is logged: scene changes, event API messages, edits to campaigns, journals and characters?
- How long is it kept, and can it be exported to a file?
- Who may read it besides GMs?
