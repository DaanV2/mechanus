import { expect } from '@playwright/test';
import { hasRole, ROLES } from '../src/lib/authentication/roles';
import { test } from './fixtures';

test.describe('roles', () => {
  test('a role includes itself and the roles below it, not those above', () => {
    for (const [i, held] of ROLES.entries()) {
      for (const [j, required] of ROLES.entries()) {
        expect(hasRole([held], required), `${held} as ${required}`).toBe(i <= j);
      }
    }
  });

  test('the highest role counts', () => {
    expect(hasRole(['viewer', 'operator'], 'gm')).toBe(true);
    expect(hasRole(['viewer', 'user'], 'gm')).toBe(false);
  });

  test('no, unknown and device roles include nothing', () => {
    for (const roles of [undefined, [], ['wizard'], ['device']]) {
      expect(hasRole(roles, 'viewer')).toBe(false);
    }
  });
});
