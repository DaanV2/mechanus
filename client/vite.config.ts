import adapter from '@sveltejs/adapter-static';
import tailwindcss from '@tailwindcss/vite';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vite';
import { licenses } from './scripts/vite-plugin-licenses.ts';

export default defineConfig({
  plugins: [
    tailwindcss(),
    sveltekit({
      // Consult https://svelte.dev/docs/kit/integrations
      // for more information about preprocessors
      preprocess: vitePreprocess(),
      // See https://svelte.dev/docs/kit/adapter-static
      adapter: adapter({
        pages: 'build',
        assets: 'build',
        fallback: 'error.html',
        precompress: false,
        strict: true
      })
    }),
    licenses()
  ]
});
