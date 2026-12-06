import schemaJson from '../../static/schema.json';

/** A node of schema.json, see `mechanus config schema`. */
type Node = {
  type?: string;
  description?: string;
  default?: unknown;
  pattern?: string;
  properties?: Record<string, Node>;
  'x-mechanus-flag'?: string;
  'x-mechanus-env'?: string;
  'x-mechanus-config-set'?: string;
};

export type Setting = {
  /** The key in config.yaml, dotted: `server.static.folder`. */
  key: string;
  type: 'string' | 'integer' | 'boolean' | 'array';
  /** Set for durations, which are strings with a pattern. */
  duration: boolean;
  default: string | number | boolean | string[];
  description: string;
  flag: string;
  env: string;
  /** The config set it belongs to, which groups the settings: `server`, `auth`, ... */
  group: string;
};

export type Group = { name: string; settings: Setting[] };

/** The value a setting has when config.yaml doesn't mention it: schema.json leaves out zero defaults. */
function defaultOf(type: Setting['type'], value: unknown): Setting['default'] {
  if (value !== undefined) return value as Setting['default'];

  return { string: '', integer: 0, boolean: false, array: [] as string[] }[type];
}

/** Every setting of a schema, flattened and sorted by key. */
export function flatten(
  node: Node = schemaJson as Node,
  prefix = '',
  out: Setting[] = []
): Setting[] {
  for (const [name, child] of Object.entries(node.properties ?? {})) {
    const key = prefix + name;
    if (child.properties) {
      flatten(child, `${key}.`, out);
    } else if (child['x-mechanus-flag']) {
      const type = child.type as Setting['type'];
      out.push({
        key,
        type,
        duration: Boolean(child.pattern),
        default: defaultOf(type, child.default),
        description: child.description ?? '',
        flag: child['x-mechanus-flag'],
        env: child['x-mechanus-env'] ?? '',
        group: child['x-mechanus-config-set'] ?? key.split('.')[0]
      });
    }
  }

  return out.sort((a, b) => a.key.localeCompare(b.key));
}

export function groups(settings: Setting[] = flatten()): Group[] {
  const byName = new Map<string, Setting[]>();
  for (const s of settings) {
    byName.set(s.group, [...(byName.get(s.group) ?? []), s]);
  }

  return [...byName].map(([name, list]) => ({ name, settings: list }));
}

/** How a default is shown to a reader: empty values read as "empty" instead of nothing. */
export function showDefault(s: Setting): string {
  if (Array.isArray(s.default)) return s.default.length ? s.default.join(', ') : 'none';
  if (s.default === '') return 'empty';

  return String(s.default);
}
