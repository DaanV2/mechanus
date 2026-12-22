# Design

## Context

Two steps that can ship apart: the not found error first, as it is small and removes GORM from the handlers, then the ports.

## Open Questions

- Do the ports return `persistence/models`, or domain types in `engine` that the repositories convert to? Domain types remove the last import of `persistence` from `application`, at the cost of a conversion per model.
- `DeviceService` also takes the concrete `JWTService` and `JTIService`: do these get ports too?
