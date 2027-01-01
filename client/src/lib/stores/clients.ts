import * as assets from '#lib/api/assets_v1.ts';
import * as campaigns from '#lib/api/campaigns_v1.ts';
import * as devices from '#lib/api/devices_v1.ts';
import * as events from '#lib/api/events_v1.ts';
import * as integrations from '#lib/api/integrations_v1.ts';
import * as scenes from '#lib/api/scenes_v1.ts';
import * as tokens from '#lib/api/tokens_v1.ts';
import { createClient } from '#lib/api/client.ts';
import * as users from '#lib/api/users_v1.ts';
import type { Transport } from '@connectrpc/connect';

let trans: Transport | undefined = undefined;
export function grpcTransport(): Transport {
  if (!trans) trans = createClient();

  return trans;
}

export const createAssetClient = () => assets.createAssetClient(grpcTransport());
export const createUserClient = () => users.createUserClient(grpcTransport());
export const createLoginClient = () => users.createLoginClient(grpcTransport());
export const createInviteClient = () => users.createInviteClient(grpcTransport());
export const createCampaignClient = () => campaigns.createCampaignClient(grpcTransport());
export const createCharacterClient = () => campaigns.createCharacterClient(grpcTransport());
export const createJournalClient = () => campaigns.createJournalClient(grpcTransport());
export const createSceneClient = () => scenes.createSceneClient(grpcTransport());
export const createTokenClient = () => tokens.createTokenClient(grpcTransport());
export const createDeviceClient = () => devices.createDeviceClient(grpcTransport());
export const createEventApiClient = () => events.createEventApiClient(grpcTransport());
export const createAuthoringClient = () => scenes.createAuthoringClient(grpcTransport());
export const createIntegrationClient = () => integrations.createIntegrationClient(grpcTransport());
export const createPrimitiveClient = () => scenes.createPrimitiveClient(grpcTransport());
