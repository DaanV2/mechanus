import { createClient, type Client, type Transport } from '@connectrpc/connect';
import { EventApiService } from '../../proto/events/v1/events_pb';

export function createEventApiClient(transport: Transport): Client<typeof EventApiService> {
  return createClient(EventApiService, transport);
}
