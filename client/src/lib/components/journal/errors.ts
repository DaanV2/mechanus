import { ConnectError } from '@connectrpc/connect';
import type { MechanusError } from '#lib/components/errors.ts';

export function journalError(err: unknown): MechanusError {
  if (err instanceof ConnectError) return err.rawMessage;

  return err instanceof Error ? err : new Error('An unexpected error occurred.');
}
