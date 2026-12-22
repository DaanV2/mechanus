import { error } from '@sveltejs/kit';
import { allRoutes, loadMarkdown, pageAt, pageForOldPath } from '#lib/docs.ts';
import { site } from '#lib/site.js';
import type { EntryGenerator, PageLoad } from './$types';

export const prerender = true;

export const entries: EntryGenerator = () => allRoutes().map((slug) => ({ slug }));

export const load: PageLoad = async ({ params }) => {
  const route = params.slug.replace(/\/$/, '');

  const page = pageAt(route);
  if (!page?.item.source) {
    // A path from before the page moved: tell the visitor, and send them to where the page moved.
    // GitHub Pages can't redirect, so this is a page with a canonical link and a refresh.
    const moved = pageForOldPath(route);
    if (moved) {
      return { movedTo: `${site.base}/${moved.route}/`, title: moved.title } as const;
    }

    error(404, 'Page not found');
  }

  return {
    title: page.item.title,
    section: page.section.title,
    source: page.item.source,
    html: await loadMarkdown(page.item.source)
  };
};
