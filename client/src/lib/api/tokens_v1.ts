import { createClient, type Client, type Transport } from '@connectrpc/connect';
import { TokenService } from '../../proto/tokens/v1/token_pb';

export function createTokenClient(transport: Transport): Client<typeof TokenService> {
  return createClient(TokenService, transport);
}
