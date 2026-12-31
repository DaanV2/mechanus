import rehypeStringify from 'rehype-stringify';
import remarkParse from 'remark-parse';
import remarkRehype from 'remark-rehype';
import { unified } from 'unified';
import { expect, test } from 'vitest';
import { rehypeMermaid } from '../../src/lib/build/rehype-mermaid.js';

const render = async (markdown: string) =>
  String(
    await unified()
      .use(remarkParse)
      .use(remarkRehype)
      .use(rehypeMermaid)
      .use(rehypeStringify)
      .process(markdown)
  );

test('a mermaid fence keeps its source for the browser to draw', async () => {
  expect(await render('```mermaid\nflowchart LR\n  a --> b\n```')).toBe(
    '<pre class="mermaid not-prose">flowchart LR\n  a --> b\n</pre>'
  );
});

test('other fences are left as code', async () => {
  expect(await render('```text\na --> b\n```')).toContain('<code class="language-text">');
});
