// Subprotocols negotiated with the server's WebSockets, must match its authentication package.
const SUBPROTOCOL = 'mechanus.v1';
const BEARER_SUBPROTOCOL_PREFIX = 'mechanus.bearer.';
const DEVICE_SUBPROTOCOL_PREFIX = 'mechanus.device.';

/**
 * Browsers can't set an Authorization header on `new WebSocket(...)`, so the token of the logged in user or paired device
 * is passed as a subprotocol instead. The server always selects {@link SUBPROTOCOL}, never echoing the token back.
 * @param user the access token, with or without its `Bearer ` prefix
 */
export function subprotocols(token: {
  user?: string | null;
  device?: string;
}): string[] | undefined {
  if (token.device) return [SUBPROTOCOL, DEVICE_SUBPROTOCOL_PREFIX + token.device];

  const user = token.user?.replace(/^Bearer /, '');
  if (!user) return undefined;

  return [SUBPROTOCOL, BEARER_SUBPROTOCOL_PREFIX + user];
}
