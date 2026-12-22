import { flatItems, redirects, routeOf, sections, type NavItem, type NavSection } from './nav.js';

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

const moved = redirects();

/** The page an old path such as `getting-started/docker` now lives at. */
export const pageForOldPath = (route: string) => moved.get(route);

/** The routes rendered from Markdown, and the old routes that redirect. */
export function allRoutes(): string[] {
  return [...pages.filter((p) => p.item.source).map((p) => p.route), ...moved.keys()];
}

export async function loadMarkdown(source: string): Promise<string> {
  const load = loaders.get(source);
  if (!load) throw new Error(`${source} is in nav.js but not found in docs/`);

  return (await load()).default;
}

export const sourceOf = (page: Page) => page.item.source;
