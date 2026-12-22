/** The roles of a user, from most to least permissions. The `device` role of paired devices is not one of them */
export const ROLES = ['admin', 'operator', 'gm', 'user', 'viewer'] as const;

export type Role = (typeof ROLES)[number];

/** Whether the roles include the required role, or one above it, like the server's role ranking */
export function hasRole(roles: readonly string[] | undefined, required: Role): boolean {
  const sufficient: readonly string[] = ROLES.slice(0, ROLES.indexOf(required) + 1);

  return roles?.some((role) => sufficient.includes(role)) ?? false;
}
