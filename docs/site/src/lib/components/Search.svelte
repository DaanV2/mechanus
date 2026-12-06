<script lang="ts">
  import { site } from '$lib/site.js';

  type Result = { url: string; title: string; excerpt: string };
  type Pagefind = {
    options: (options: { baseUrl: string }) => Promise<void>;
    search: (q: string) => Promise<{
      results: {
        data: () => Promise<{ url: string; meta: { title?: string }; excerpt: string }>;
      }[];
    }>;
  };

  let query = $state('');
  let results = $state<Result[]>([]);
  let unavailable = $state(false);
  let pagefind: Pagefind | undefined;

  async function load() {
    if (pagefind || unavailable) return;
    try {
      // Created by `pagefind` after the build, so it doesn't exist in `npm run dev`.
      const loaded: Pagefind = await import(/* @vite-ignore */ `${site.base}/pagefind/pagefind.js`);
      // The index was built from the site root, so its URLs lack the base path of Pages.
      await loaded.options({ baseUrl: `${site.base}/` });
      pagefind = loaded;
    } catch {
      unavailable = true;
    }
  }

  async function search() {
    await load();
    if (!pagefind || query.trim().length < 2) {
      results = [];

      return;
    }

    const found = await pagefind.search(query);
    results = await Promise.all(
      found.results.slice(0, 8).map(async (r) => {
        const d = await r.data();

        return { url: d.url, title: d.meta.title ?? d.url, excerpt: d.excerpt };
      })
    );
  }
</script>

<div class="relative">
  <input
    type="search"
    placeholder="Search docs"
    aria-label="Search the documentation"
    bind:value={query}
    oninput={search}
    onfocus={load}
    class="w-40 rounded border border-stone-300 bg-transparent px-2 py-1 text-sm sm:w-56 dark:border-stone-700"
  />
  {#if query.trim().length >= 2}
    <div
      class="absolute right-0 mt-2 w-80 max-w-[90vw] rounded-lg border border-stone-200 bg-white p-2 shadow-lg dark:border-stone-700 dark:bg-stone-900"
    >
      {#if unavailable}
        <p class="p-2 text-sm text-stone-500">
          Search is built with the site; it isn't available in dev.
        </p>
      {:else if results.length === 0}
        <p class="p-2 text-sm text-stone-500">No results.</p>
      {:else}
        {#each results as r (r.url)}
          <a href={r.url} class="block rounded p-2 hover:bg-stone-100 dark:hover:bg-stone-800">
            <span class="block text-sm font-medium">{r.title}</span>
            <!-- eslint-disable-next-line svelte/no-at-html-tags -- Pagefind's own excerpt markup -->
            <span class="block text-xs text-stone-500">{@html r.excerpt}</span>
          </a>
        {/each}
      {/if}
    </div>
  {/if}
</div>
