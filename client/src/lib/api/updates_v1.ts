import { createClient, type Client, type Transport } from '@connectrpc/connect';
import { UpdateService } from '../../proto/updates/v1/updates_pb';

export function createUpdateClient(transport: Transport): Client<typeof UpdateService> {
  return createClient(UpdateService, transport);
}
