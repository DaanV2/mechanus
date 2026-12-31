import { createClient, type Client, type Transport } from '@connectrpc/connect';
import { IntegrationService } from '../../proto/integrations/v1/integrations_pb';

export function createIntegrationClient(transport: Transport): Client<typeof IntegrationService> {
  return createClient(IntegrationService, transport);
}
