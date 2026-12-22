# Proposal

## Why

Parking lot (no milestone). The campaign, character, journal, invite, user and device services in `application` take concrete repositories and return `persistence/models`. The gRPC handlers therefore work with database models and recognise a missing record with `persistence.IsNotExist`, a GORM check. `CampaignRepository.Get` says it returns `xerrors.ErrNotExist`, but returns the error of GORM. The scene, authoring and map import services already use ports.

## What Changes

- Repositories return `xerrors.ErrNotExist` for a missing record, so nothing outside `persistence` knows the errors of GORM
- The services use ports defined in `application`
- No behaviour change

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- server/application, server/infrastructure/persistence/repositories, server/infrastructure/transport/grpc, server/components/build.go
