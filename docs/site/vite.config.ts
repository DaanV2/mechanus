import adapter from '@sveltejs/adapter-static';
import tailwindcss from '@tailwindcss/vite';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vitest/config';
import { docsMarkdown } from './src/lib/build/markdown.js';
import { fromEnv, site } from './src/lib/site.js';

export default defineConfig({
  plugins: [
    docsMarkdown(),
    tailwindcss(),
    sveltekit({
      preprocess: vitePreprocess(),
      adapter: adapter({
        pages: 'build',
        assets: 'build',
        fallback: '404.html',
        precompress: false,
        strict: true
      }),
      paths: { base: site.base as '' | `/${string}`, relative: false },
      prerender: {
        // A link to a page or heading that doesn't exist fails the build.
        handleHttpError: 'fail',
        handleMissingId: 'fail',
        handleUnseenRoutes: 'ignore'
      }
    })
  ],
  // The pages run in a browser, which has no environment: inline what src/lib/site.js reads from it.
  define: { __SITE__: JSON.stringify(fromEnv()) },
  server: {
    // The Markdown lives in docs/, one folder above this project.
    fs: { allow: ['..'] }
  },
  test: {
    include: ['src/**/*.test.ts', 'tests/unit/**/*.test.ts']
  }
});
