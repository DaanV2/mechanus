import { createClient, type Client, type Transport } from '@connectrpc/connect';
import { AuthoringService } from '../../proto/scenes/v1/authoring_pb';
import { SceneService } from '../../proto/scenes/v1/scenes_pb';

export function createSceneClient(transport: Transport): Client<typeof SceneService> {
  return createClient(SceneService, transport);
}

export function createAuthoringClient(transport: Transport): Client<typeof AuthoringService> {
  return createClient(AuthoringService, transport);
}
