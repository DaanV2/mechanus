<script lang="ts">
  import '../app.css';
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { site } from '$lib/site.js';
  import { sections, routeOf, type NavItem, type NavSection } from '$lib/nav.js';
  import Search from '$lib/components/Search.svelte';
  import ThemeToggle from '$lib/components/ThemeToggle.svelte';

  let { children } = $props();
  let open = $state(false);

  // Lets browser tests wait until the prerendered page is interactive.
  onMount(() => {
    document.documentElement.dataset.hydrated = 'true';
  });

  const here = (route: string) => page.url.pathname === `${site.base}/${route}/`;
</script>

<svelte:head>
  <meta name="description" content={site.description} />
</svelte:head>

<header
  class="sticky top-0 z-20 border-b border-stone-200 bg-white/90 backdrop-blur dark:border-stone-800 dark:bg-stone-950/90"
>
  <div class="mx-auto flex h-14 max-w-7xl items-center gap-4 px-4">
    <button
      class="rounded p-1 hover:bg-stone-100 lg:hidden dark:hover:bg-stone-800"
      aria-label="Toggle navigation"
      aria-expanded={open}
      onclick={() => (open = !open)}
    >
      <svg viewBox="0 0 24 24" class="size-6" fill="none" stroke="currentColor" stroke-width="2">
        <path d="M4 6h16M4 12h16M4 18h16" />
      </svg>
    </button>
    <a href={`${site.base}/`} class="text-lg font-semibold tracking-tight">
      <span class="text-primary">Mechanus</span> docs
    </a>
    <div class="ml-auto flex items-center gap-3">
      <Search />
      <a class="hover:text-primary text-sm text-stone-600 dark:text-stone-400" href={site.repo}>
        GitHub
      </a>
      <ThemeToggle />
    </div>
  </div>
</header>

<div class="mx-auto flex max-w-7xl gap-8 px-4">
  <nav
    aria-label="Documentation"
    class="fixed inset-y-14 left-0 z-10 w-64 shrink-0 overflow-y-auto border-r border-stone-200 bg-white p-4 lg:sticky lg:top-14 lg:block lg:h-[calc(100vh-3.5rem)] lg:border-0 lg:bg-transparent lg:px-0 dark:border-stone-800 dark:bg-stone-950"
    class:hidden={!open}
  >
    {#each sections as section (section.slug)}
      <p class="mt-4 mb-1 text-xs font-semibold tracking-wider text-stone-500 uppercase first:mt-0">
        {section.title}
      </p>
      <ul class="space-y-0.5">
        {#each section.items as item (item.slug)}
          <li>
            {@render link(section, item)}
            {#if item.children}
              <ul
                class="mt-0.5 ml-3 space-y-0.5 border-l border-stone-200 pl-2 dark:border-stone-800"
              >
                {#each item.children as child (child.slug)}
                  <li>{@render link(section, child)}</li>
                {/each}
              </ul>
            {/if}
          </li>
        {/each}
      </ul>
    {/each}
  </nav>

  <main class="min-w-0 flex-1 py-8">
    {@render children()}
  </main>
</div>

{#snippet link(section: NavSection, item: NavItem)}
  {@const route = routeOf(section, item)}
  <a
    href={`${site.base}/${route}/`}
    aria-current={here(route) ? 'page' : undefined}
    onclick={() => (open = false)}
    class="aria-[current=page]:bg-primary/10 aria-[current=page]:text-primary block rounded px-2 py-1 text-sm hover:bg-stone-100 aria-[current=page]:font-medium dark:hover:bg-stone-800"
  >
    {item.title}
  </a>
{/snippet}
