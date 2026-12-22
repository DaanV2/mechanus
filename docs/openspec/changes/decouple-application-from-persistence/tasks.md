# Tasks

## 1. Not found errors

- [ ] 1.1 Return `xerrors.ErrNotExist` from the repositories, with integration tests for a missing record
- [ ] 1.2 Replace `persistence.IsNotExist` outside `persistence`; the component tests show the same error codes

## 2. Ports

- [ ] 2.1 Settle the open questions in design.md
- [ ] 2.2 Define the ports in `application` and use them in the campaign, character, journal, invite, user and device services
- [ ] 2.3 Run `just server checks` and the business rules tests

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
