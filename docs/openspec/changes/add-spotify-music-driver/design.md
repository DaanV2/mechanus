# Design

## Context

Mechanus is LAN-only and usually has no public HTTPS URL.

## Decisions

- The refresh token goes in secret storage ([`add-secret-storage`](../add-secret-storage/proposal.md))

Settle the rest before writing tasks.

## Open Questions

- How to complete Spotify OAuth without a public callback URL: project-hosted static HTTPS relay page (PKCE, user's own client ID), loopback redirect and paste the URL back, delegate to Home Assistant, or require TLS (roadmap TBD). Resolve before writing tasks for linking.
