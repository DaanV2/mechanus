import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import { site } from './src/lib/site.js';

/** @type {import('@sveltejs/kit').Config} */
const config = {
  preprocess: vitePreprocess(),
  kit: {
    adapter: adapter({
      pages: 'build',
      assets: 'build',
      fallback: '404.html',
      precompress: false,
      strict: true
    }),
    paths: { base: site.base, relative: false },
    prerender: {
      // A link to a page or heading that doesn't exist fails the build.
      handleHttpError: 'fail',
      handleMissingId: 'fail',
      handleUnseenRoutes: 'ignore'
    }
  }
};

export default config;
