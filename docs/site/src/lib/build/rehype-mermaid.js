// Rehype plugin that leaves ```mermaid fences as `<pre class="mermaid">` holding their source,
// for the page to draw in the browser (see Mermaid.svelte). It runs before Shiki, which would
// otherwise highlight them as code.
import { visit } from 'unist-util-visit';

/** @returns {(tree: import('hast').Root) => void} */
export function rehypeMermaid() {
  return (tree) => {
    visit(tree, 'element', (node) => {
      const [code] = node.children;
      if (node.tagName !== 'pre' || code?.type !== 'element' || code.tagName !== 'code') return;

      const classes = code.properties.className;
      if (!Array.isArray(classes) || !classes.includes('language-mermaid')) return;

      node.properties = { className: ['mermaid', 'not-prose'] };
      node.children = code.children;
    });
  };
}
