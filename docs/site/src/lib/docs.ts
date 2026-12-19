import { flatItems, legacyRoute, routeOf, sections, type NavItem, type NavSection } from './nav.js';

// The Markdown of docs/ sits one folder above this project; the docsMarkdown Vite plugin renders each file to HTML.
const modules = import.meta.glob<{ default: string }>(
  ['../../../**/*.md', '!../../../site/**', '!../../../openspec/**'],
  { eager: false }
);

/** The loaders by file path relative to docs/, such as `getting-started/docker.md`. */
const loaders = new Map(
  Object.entries(modules).map(([file, load]) => [file.replace(/^(\.\.\/)+/, ''), load])
);

export type Page = { section: NavSection; item: NavItem; route: string };

const pages: Page[] = sections.flatMap((section) =>
  flatItems(section).map((item) => ({ section, item, route: routeOf(section, item) }))
);

/** The page at a route such as `get-started/docker`. */
export const pageAt = (route: string) => pages.find((p) => p.route === route);

/** The page a pre-site docs path such as `getting-started/docker` now lives at. */
export function pageForLegacy(route: string) {
  return pages.find((p) => p.item.source && legacyRoute(p.item.source) === route);
}

/** The routes rendered from Markdown, and the old routes that redirect to them. */
export function allRoutes(): string[] {
  const routes = pages.filter((p) => p.item.source).map((p) => p.route);
  const legacy = pages
    .filter((p) => p.item.source)
    .map((p) => legacyRoute(p.item.source as string))
    .filter((r) => !routes.includes(r));

  return [...routes, ...legacy];
}

export async function loadMarkdown(source: string): Promise<string> {
  const load = loaders.get(source);
  if (!load) throw new Error(`${source} is in nav.js but not found in docs/`);

  return (await load()).default;
}

export const sourceOf = (page: Page) => page.item.source;
