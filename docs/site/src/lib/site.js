// Settings shared by the build config and the pages.
//
// They come from the environment of the build (`BASE_PATH`, `REPO_URL`, ...). Plain JS:
// svelte.config.js and the remark plugin import it in Node, where it reads the environment.
// vite.config.ts inlines the same object as `__SITE__`, which is what the pages use, as a
// browser has no `process.env`.

function fromEnv() {
  const env = process.env;

  return {
    title: 'Mechanus',
    description: 'Documentation for Mechanus, the server-driven UI for your tabletop RPG room.',
    /** The site's base path: `/mechanus` on GitHub Pages, empty on a custom domain or in dev. */
    base: (env.BASE_PATH ?? '').replace(/\/$/, ''),
    /** The repository the pages link back to. */
    repo: env.REPO_URL ?? 'https://github.com/DaanV2/mechanus',
    branch: env.REPO_BRANCH ?? 'main',
    /** Where schema.json is published, used as its $id and in the modeline of the builder. */
    schemaUrl: env.SCHEMA_URL ?? 'https://daanv2.github.io/mechanus/schema.json'
  };
}

/** @type {ReturnType<typeof fromEnv>} */
// @ts-expect-error __SITE__ only exists once vite.config.ts has defined it
export const site = typeof __SITE__ === 'undefined' ? fromEnv() : __SITE__;

export { fromEnv };
