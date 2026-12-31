// Vite plugin that turns the Markdown of docs/ into HTML at build time. A page module exports
// `html` (the rendered page) and `headings`. The HTML is rendered by the layout, so text in the
// docs such as `<uuid>` or `{screenId}` never has to be valid Svelte, which is what an
// mdsvex-style "Markdown as component" setup can't promise for pages written for GitHub.
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import rehypeAutolinkHeadings from 'rehype-autolink-headings';
import rehypeShiki from '@shikijs/rehype';
import rehypeSlug from 'rehype-slug';
import rehypeStringify from 'rehype-stringify';
import remarkGfm from 'remark-gfm';
import remarkParse from 'remark-parse';
import remarkRehype from 'remark-rehype';
import { unified } from 'unified';
import { rehypeMermaid } from './rehype-mermaid.js';
import { remarkDocs } from './remark-docs.js';

const docsRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../../..');

const processor = unified()
  .use(remarkParse)
  .use(remarkGfm)
  .use(remarkDocs)
  .use(remarkRehype)
  .use(rehypeMermaid)
  .use(rehypeShiki, {
    themes: { light: 'github-light', dark: 'github-dark' },
    // Fences in the docs tagged with an unknown language (`text`, `ascii`, ...) stay plain.
    fallbackLanguage: 'text'
  })
  .use(rehypeSlug)
  .use(rehypeAutolinkHeadings, { behavior: 'wrap' })
  .use(rehypeStringify);

/** @returns {import('vite').Plugin} */
export function docsMarkdown() {
  return {
    name: 'mechanus-docs-markdown',
    enforce: 'pre',
    async transform(code, id) {
      const file = id.split('?')[0];
      if (!file.endsWith('.md')) return null;

      const abs = path.resolve(file);
      if (!abs.startsWith(docsRoot + path.sep) || abs.includes(`${path.sep}node_modules${path.sep}`)) {
        return null;
      }

      const result = await processor.process({ value: code, path: abs });

      return { code: `export default ${JSON.stringify(String(result))};`, map: null };
    }
  };
}
