import { describe, expect, it } from 'vitest';
import { flatItems, redirects, routeOf, sections } from '../../src/lib/nav.js';

// Written out by hand: a list derived from nav.js would forget a path the moment its page moves.
// Add to it when a page is published under a new path, never remove from it.
const oldPaths = [
  // The Markdown files of docs/ before the site.
  'installation',
  'getting-started',
  'getting-started/docker',
  'getting-started/binaries',
  'getting-started/screen-sleep',
  'configuration/battle-maps',
  'configuration/config-file',
  'configuration/database',
  'configuration/integrations',
  'configuration/opentelemetry',
  'configuration/scene-files',
  'api/webserver',
  'api/websocket',
  'architecture',
  'architecture/authentication',
  'architecture/client',
  'architecture/communication',
  'architecture/database',
  'architecture/mdns',
  'architecture/observability',
  'architecture/scenes',
  'architecture/server',
  'contributing',
  'development',
  // Pages added after the site, readable on GitHub at these paths.
  'configuration/content-packs',
  'journal',
  'configuration/integrations/mqtt',
  'configuration/integrations/philips-hue',
  'configuration/integrations/virtual-lights',
  // Routes the site published and later renamed.
  'get-started/binaries',
  'guides/config-builder'
];

const routes = sections.flatMap((s) => flatItems(s).map((i) => routeOf(s, i)));

describe('redirects', () => {
  it.each(oldPaths)('sends %s to a page', (path) => {
    const target = redirects().get(path)?.route ?? path;

    expect(routes).toContain(target);
  });
});
