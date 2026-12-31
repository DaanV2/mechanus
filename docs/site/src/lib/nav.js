// The single source of the site's structure: sections, their pages, and which Markdown file
// in docs/ each page is rendered from. Pages without a `source` are routes of their own.
//
// A Markdown file that is linked to from a page but missing here fails the build, so
// nothing is published (or linked) by accident.

/**
 * @typedef {object} NavItem
 * @property {string} title
 * @property {string} slug  Route of the page, without the section: `docker` is `/get-started/docker/`.
 * @property {string} [source]  Markdown file, relative to docs/. Omitted for pages built as routes.
 * @property {string} [summary]
 * @property {string[]} [formerly]  Old paths that redirect here, besides the path of `source` in docs/.
 *   Add one when a page's slug, section or file changes.
 * @property {NavItem[]} [children]  Pages nested below this one in the sidebar. Routes stay flat: `docker` under `install` is still `/get-started/docker/`.
 */

/**
 * @typedef {object} NavSection
 * @property {string} title
 * @property {string} slug
 * @property {string} description
 * @property {NavItem[]} items
 */

/** @type {NavSection[]} */
export const sections = [
  {
    title: 'Get started',
    slug: 'get-started',
    description: 'Install Mechanus on a home network and get your first screen running.',
    items: [
      {
        title: 'Install',
        slug: 'install',
        source: 'getting-started/README.md',
        formerly: ['installation'],
        children: [
          { title: 'Docker', slug: 'docker', source: 'getting-started/docker.md' },
          {
            title: 'Run the app directly',
            slug: 'run-directly',
            source: 'getting-started/binaries.md',
            formerly: ['get-started/binaries']
          }
        ]
      },
      { title: 'Log in and connect', slug: 'connect', source: 'getting-started/connect.md' },
      {
        title: 'Set up a screen',
        slug: 'screen',
        source: 'getting-started/screen.md',
        children: [
          {
            title: 'Keep screens awake',
            slug: 'screen-sleep',
            source: 'getting-started/screen-sleep.md'
          }
        ]
      }
    ]
  },
  {
    title: 'Guides',
    slug: 'guides',
    description: 'Set up your room: scenes, battle maps, integrations and the database.',
    items: [
      { title: 'Battle maps', slug: 'battle-maps', source: 'configuration/battle-maps.md' },
      {
        title: 'Scene and room files',
        slug: 'scene-files',
        source: 'configuration/scene-files.md'
      },
      { title: 'Content packs', slug: 'content-packs', source: 'configuration/content-packs.md' },
      { title: 'Tokens', slug: 'tokens', source: 'configuration/tokens.md' },
      { title: 'Campaign journal', slug: 'journal', source: 'journal.md' },
      {
        title: 'Integrations',
        slug: 'integrations',
        source: 'configuration/integrations.md',
        children: [
          {
            title: 'Philips Hue',
            slug: 'philips-hue',
            source: 'configuration/integrations/philips-hue.md'
          },
          {
            title: 'Virtual lights',
            slug: 'virtual-lights',
            source: 'configuration/integrations/virtual-lights.md'
          },
          { title: 'MQTT', slug: 'mqtt', source: 'configuration/integrations/mqtt.md' }
        ]
      },
      { title: 'Database', slug: 'database', source: 'configuration/database.md' }
    ]
  },
  {
    title: 'Tools',
    slug: 'tools',
    description: 'Interactive helpers that build files for you.',
    items: [
      { title: 'Config builder', slug: 'config-builder', formerly: ['guides/config-builder'] }
    ]
  },
  {
    title: 'Reference',
    slug: 'reference',
    description: 'Every setting, file location and protocol, looked up rather than read.',
    items: [
      { title: 'Config file', slug: 'config-file', source: 'configuration/config-file.md' },
      { title: 'Settings', slug: 'settings' },
      { title: 'OpenTelemetry', slug: 'opentelemetry', source: 'configuration/opentelemetry.md' },
      { title: 'Web server API', slug: 'webserver', source: 'api/webserver.md' },
      { title: 'Screen WebSocket', slug: 'websocket', source: 'api/websocket.md' },
      { title: 'Event API', slug: 'event-api', source: 'api/events.md' }
    ]
  },
  {
    title: 'Concepts',
    slug: 'concepts',
    description: 'How Mechanus thinks: scenes, variants, targets and discovery.',
    items: [
      { title: 'Scenes and outputs', slug: 'scenes', source: 'architecture/scenes.md' },
      { title: 'LAN discovery (mDNS)', slug: 'mdns', source: 'architecture/mdns.md' }
    ]
  },
  {
    title: 'Developer',
    slug: 'developer',
    description: 'Architecture, protocols and how to work on Mechanus.',
    items: [
      { title: 'Architecture', slug: 'architecture', source: 'architecture/README.md' },
      { title: 'Server', slug: 'server', source: 'architecture/server.md' },
      {
        title: 'Scene service and drivers',
        slug: 'scene-service',
        source: 'architecture/scene-service.md'
      },
      { title: 'Client', slug: 'client', source: 'architecture/client.md' },
      {
        title: 'Communication',
        slug: 'communication',
        source: 'architecture/communication/README.md'
      },
      {
        title: 'ConnectRPC',
        slug: 'connectrpc',
        source: 'architecture/communication/connectrpc.md'
      },
      {
        title: 'Screen WebSocket protocol',
        slug: 'screen-protocol',
        source: 'architecture/communication/websocket.md'
      },
      {
        title: 'Updates for open pages',
        slug: 'page-updates',
        source: 'architecture/communication/updates.md'
      },
      {
        title: 'Scene assets',
        slug: 'scene-assets',
        source: 'architecture/communication/assets.md'
      },
      { title: 'MQTT', slug: 'mqtt', source: 'architecture/communication/mqtt.md' },
      { title: 'Authentication', slug: 'authentication', source: 'architecture/authentication.md' },
      { title: 'Database schema', slug: 'database-schema', source: 'architecture/database.md' },
      { title: 'Observability', slug: 'observability', source: 'architecture/observability.md' },
      { title: 'Development', slug: 'development', source: 'development.md' },
      { title: 'Contributing', slug: 'contributing', source: 'contributing.md' }
    ]
  }
];

/** Every page of a section, nested ones included, in sidebar order. @returns {NavItem[]} */
export const flatItems = (/** @type {NavSection} */ section) =>
  section.items.flatMap((item) => [item, ...(item.children ?? [])]);

/** Full route of a page, without base path or slashes: `get-started/docker`. */
export const routeOf = (/** @type {NavSection} */ section, /** @type {NavItem} */ item) =>
  `${section.slug}/${item.slug}`;

/** Every page that is rendered from a Markdown file, by file. @returns {Map<string, string>} */
export function sourceRoutes() {
  /** @type {Map<string, string>} */
  const map = new Map();
  for (const section of sections) {
    for (const item of flatItems(section)) {
      if (item.source) map.set(item.source, routeOf(section, item));
    }
  }

  return map;
}

/**
 * The path a page of docs/ had before the site existed, read as a URL: `getting-started/docker`.
 * Visitors with an old link land on the page's route through a redirect.
 */
export const legacyRoute = (/** @type {string} */ source) =>
  source.replace(/\.md$/, '').replace(/\/README$/, '');

/**
 * Every old path that redirects, with the page it now points to: the pre-site path of each
 * Markdown page, and what a page lists under `formerly`.
 * @returns {Map<string, { route: string, title: string }>}
 */
export function redirects() {
  const pages = sections.flatMap((section) =>
    flatItems(section).map((item) => ({ item, route: routeOf(section, item) }))
  );
  const routes = new Set(pages.map((p) => p.route));

  /** @type {Map<string, { route: string, title: string }>} */
  const map = new Map();
  for (const { item, route } of pages) {
    const old = [...(item.source ? [legacyRoute(item.source)] : []), ...(item.formerly ?? [])];
    for (const from of old) {
      if (!routes.has(from)) map.set(from, { route, title: item.title });
    }
  }

  return map;
}
