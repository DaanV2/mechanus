import { stringify } from 'yaml';
import type { Setting } from './schema';

/** The line editors read to validate and complete the file, see docs/configuration. */
export const modeline = (schemaUrl: string) => `# yaml-language-server: $schema=${schemaUrl}`;

export type Values = Record<string, Setting['default'] | undefined>;

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/** The settings whose value differs from their default, the only ones worth writing down. */
export function changed(settings: Setting[], values: Values): Setting[] {
  return settings.filter((s) => values[s.key] !== undefined && !same(values[s.key], s.default));
}

/**
 * The config.yaml for these values: only what differs from the defaults, nested on the dots of
 * the keys, under a `$schema` modeline.
 */
export function toYaml(settings: Setting[], values: Values, schemaUrl: string): string {
  const tree: Record<string, unknown> = {};

  for (const s of changed(settings, values)) {
    const path = s.key.split('.');
    let node = tree;
    for (const part of path.slice(0, -1)) {
      node = (node[part] ??= {}) as Record<string, unknown>;
    }
    node[path[path.length - 1]] = values[s.key];
  }

  const body = Object.keys(tree).length ? stringify(tree) : '# Everything is at its default.\n';

  return `${modeline(schemaUrl)}\n${body}`;
}
