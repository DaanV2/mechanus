<script lang="ts">
  import { site } from '#lib/site.js';
  import Mermaid from '#lib/components/Mermaid.svelte';

  let { data } = $props();
  let article = $state<HTMLElement>();
</script>

<svelte:head>
  {#if 'movedTo' in data}
    <title>{data.title} has moved · {site.title}</title>
    <meta http-equiv="refresh" content={`0;url=${data.movedTo}`} />
    <link rel="canonical" href={data.movedTo} />
    <meta name="robots" content="noindex" />
  {:else}
    <title>{data.title} · {data.section} · {site.title}</title>
  {/if}
</svelte:head>

{#if 'movedTo' in data}
  <h1 class="text-2xl font-semibold">This page has moved</h1>
  <p class="mt-2">
    <a class="text-primary hover:underline" href={data.movedTo}>{data.title}</a> is now at
    <code>{data.movedTo}</code>. You are being redirected.
  </p>
{:else}
  <p class="text-primary mb-1 text-sm font-medium tracking-wide uppercase">{data.section}</p>
  <article
    bind:this={article}
    class="prose dark:prose-invert prose-a:text-primary prose-code:before:content-none prose-code:after:content-none max-w-none"
    data-pagefind-body
  >
    <!-- eslint-disable-next-line svelte/no-at-html-tags -- rendered from the repo's own Markdown at build time -->
    {@html data.html}
  </article>
  <Mermaid container={article} html={data.html} />
  <p class="mt-12 border-t border-stone-200 pt-4 text-sm dark:border-stone-800">
    <a
      class="hover:text-primary text-stone-500"
      href={`${site.repo}/edit/${site.branch}/docs/${data.source}`}
    >
      Edit this page on GitHub
    </a>
  </p>
{/if}
