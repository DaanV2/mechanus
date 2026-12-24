import { Code, ConnectError } from '@connectrpc/connect';
import type { MechanusError } from '#lib/components/errors.ts';

export function journalError(err: unknown): MechanusError {
  if (err instanceof ConnectError) return err.rawMessage;

  return err instanceof Error ? err : new Error('An unexpected error occurred.');
}

/** Whether the server says the caller may not read this (anymore), rather than that it could not be reached */
export function lostAccess(err: unknown): boolean {
  return (
    err instanceof ConnectError &&
    [Code.NotFound, Code.PermissionDenied, Code.Unauthenticated].includes(err.code)
  );
}
