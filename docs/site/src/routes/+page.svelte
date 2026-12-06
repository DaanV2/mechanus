<script lang="ts">
  import { site } from '$lib/site.js';
  import { sections, routeOf } from '$lib/nav.js';
</script>

<svelte:head>
  <title>{site.title} documentation</title>
</svelte:head>

<div data-pagefind-body>
  <h1 class="text-4xl font-bold tracking-tight">Mechanus documentation</h1>
  <p class="mt-3 max-w-2xl text-lg text-stone-600 dark:text-stone-400">
    Mechanus runs the screens, lights and music of a local tabletop RPG room from one server. Pick
    where you are: installing it, setting up your room, looking something up, or working on it.
  </p>

  <div class="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
    {#each sections as section (section.slug)}
      <section class="rounded-lg border border-stone-200 p-5 dark:border-stone-800">
        <h2 class="text-lg font-semibold">
          <a
            class="hover:text-primary"
            href={`${site.base}/${routeOf(section, section.items[0])}/`}
          >
            {section.title}
          </a>
        </h2>
        <p class="mt-1 text-sm text-stone-600 dark:text-stone-400">{section.description}</p>
        <ul class="mt-3 space-y-1 text-sm">
          {#each section.items.slice(0, 4) as item (item.slug)}
            <li>
              <a
                class="text-primary hover:underline"
                href={`${site.base}/${routeOf(section, item)}/`}
              >
                {item.title}
              </a>
            </li>
          {/each}
        </ul>
      </section>
    {/each}
  </div>
</div>
