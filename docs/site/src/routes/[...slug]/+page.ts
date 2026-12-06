import { error } from '@sveltejs/kit';
import { base } from '$app/paths';
import { allRoutes, loadMarkdown, pageAt, pageForLegacy } from '$lib/docs';
import type { EntryGenerator, PageLoad } from './$types';

export const prerender = true;

export const entries: EntryGenerator = () => allRoutes().map((slug) => ({ slug }));

export const load: PageLoad = async ({ params }) => {
  const route = params.slug.replace(/\/$/, '');

  const page = pageAt(route);
  if (!page?.item.source) {
    // A path from before the site had sections: tell the visitor, and send them to where the page moved.
    // GitHub Pages can't redirect, so this is a page with a canonical link and a refresh.
    const moved = pageForLegacy(route);
    if (moved) {
      return { movedTo: `${base}/${moved.route}/`, title: moved.item.title } as const;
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
