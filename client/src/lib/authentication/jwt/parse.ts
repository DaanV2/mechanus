export interface JWTClaims {
  iss: string;
  sub: string;
  aud: string;
  exp: number;
  nbf: number;
  jti: string;
  user: JWtUser;
  grant: 'password' | 'refresh';
  scope: '*' | 'refresh';
}

export interface JWtUser {
  id: string;
  name: string;
  roles: string[];
  Campaigns: string[];
}

export function parseJwt(token: string): JWTClaims {
  const base64Url = token.replace(/^Bearer /, '').split('.')[1];
  const base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/');
  // atob gives one character per byte, the payload itself is UTF-8
  const bytes = Uint8Array.from(window.atob(base64), (c) => c.charCodeAt(0));

  return JSON.parse(new TextDecoder('utf-8', { fatal: true }).decode(bytes));
}

/** Seconds until the token expires, negative once expired */
export function secondsUntilExpiry(claims: Pick<JWTClaims, 'exp'>): number {
  return claims.exp - Date.now() / 1000;
}

/** Whether the token expired, or will within the given margin in seconds */
export function isExpired(claims: Pick<JWTClaims, 'exp'>, marginSeconds = 0): boolean {
  return typeof claims.exp !== 'number' || secondsUntilExpiry(claims) <= marginSeconds;
}
