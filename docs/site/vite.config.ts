import tailwindcss from '@tailwindcss/vite';
import { docsMarkdown } from './src/lib/build/markdown.js';
import { fromEnv } from './src/lib/site.js';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [docsMarkdown(), tailwindcss(), sveltekit()],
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
