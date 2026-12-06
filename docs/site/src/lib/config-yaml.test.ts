import { parse } from 'yaml';
import { describe, expect, it } from 'vitest';
import { toYaml } from './config-yaml';
import type { Setting } from './schema';

const setting = (over: Partial<Setting> & Pick<Setting, 'key' | 'type'>): Setting => ({
  duration: false,
  default: '',
  description: 'a setting',
  flag: over.key,
  env: over.key.toUpperCase(),
  group: over.key.split('.')[0],
  ...over
});

const settings = [
  setting({ key: 'server.port', type: 'integer', default: 8080 }),
  setting({ key: 'server.host', type: 'string', default: '' }),
  setting({ key: 'server.static.folder', type: 'string', default: 'web' }),
  setting({ key: 'auth.signup-enabled', type: 'boolean', default: false }),
  setting({ key: 'cors.origins', type: 'array', default: [] }),
  setting({ key: 'auth.key-rotation', type: 'string', duration: true, default: '720h0m0s' })
];
const url = 'https://example.test/schema.json';

describe('toYaml', () => {
  it('starts with the schema modeline', () => {
    expect(toYaml(settings, {}, url).split('\n')[0]).toBe(`# yaml-language-server: $schema=${url}`);
  });

  it('omits settings at their default', () => {
    const out = toYaml(
      settings,
      { 'server.port': 8080, 'server.static.folder': 'web', 'cors.origins': [] },
      url
    );
    expect(out).toContain('Everything is at its default');
    expect(parse(out)).toBeNull();
  });

  it('nests on the dots and keeps types', () => {
    const out = toYaml(
      settings,
      {
        'server.port': 9000,
        'server.static.folder': '/srv/web',
        'auth.signup-enabled': true,
        'cors.origins': ['https://a.test', 'https://b.test'],
        'auth.key-rotation': '24h'
      },
      url
    );

    expect(parse(out)).toEqual({
      server: { port: 9000, static: { folder: '/srv/web' } },
      auth: { 'signup-enabled': true, 'key-rotation': '24h' },
      cors: { origins: ['https://a.test', 'https://b.test'] }
    });
  });

  it('quotes strings that would read as something else', () => {
    const out = toYaml(settings, { 'server.host': 'true' }, url);

    expect(parse(out)).toEqual({ server: { host: 'true' } });
  });
});
