<!--
  Draws the `<pre class="mermaid">` blocks of a rendered page, in the colours of the theme.
  Mermaid is large, so it is only loaded on a page that has a diagram.
-->
<script lang="ts">
  import { onMount } from 'svelte';

  let { container, html }: { container: HTMLElement | undefined; html: string } = $props();

  let dark = $state(false);

  // ThemeToggle only flips the class on <html>.
  onMount(() => {
    const root = document.documentElement;
    const read = () => (dark = root.classList.contains('dark'));
    const observer = new MutationObserver(read);
    observer.observe(root, { attributes: true, attributeFilter: ['class'] });
    read();

    return () => observer.disconnect();
  });

  // Rendering replaces a block's text with the SVG, so the source is kept for the next theme.
  const sources = new WeakMap<HTMLElement, string>();
  let queue = Promise.resolve();

  $effect(() => {
    // Draw again for another page, and for another theme.
    void html;
    const theme = dark ? 'dark' : 'default';
    const blocks = [...(container?.querySelectorAll<HTMLElement>('pre.mermaid') ?? [])];
    if (blocks.length === 0) return;

    let stale = false;
    // One run at a time: Mermaid keeps its configuration globally.
    queue = queue
      .then(async () => {
        const { default: mermaid } = await import('mermaid');
        if (stale) return;

        mermaid.initialize({ startOnLoad: false, theme });
        for (const block of blocks) {
          const source = sources.get(block) ?? block.textContent ?? '';
          sources.set(block, source);
          block.textContent = source;
          block.removeAttribute('data-processed');
        }
        await mermaid.run({ nodes: blocks });
      })
      // The block keeps showing what Mermaid left, the next page still gets drawn.
      .catch((error) => console.error('mermaid:', error));

    return () => {
      stale = true;
    };
  });
</script>
