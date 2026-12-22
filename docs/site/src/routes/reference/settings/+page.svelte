<script lang="ts">
  import { site } from '#lib/site.js';
  import { flatten, groups, showDefault } from '#lib/schema.ts';

  const all = groups(flatten());
  const total = all.reduce((n, g) => n + g.settings.length, 0);
</script>

<svelte:head>
  <title>Settings · Reference · {site.title}</title>
</svelte:head>

<p class="text-primary mb-1 text-sm font-medium tracking-wide uppercase">Reference</p>
<div data-pagefind-body>
  <h1 class="text-3xl font-bold tracking-tight">Settings</h1>
  <p class="mt-2 max-w-3xl text-stone-600 dark:text-stone-400">
    All {total} settings, generated from the server's code with <code>mechanus config schema</code>.
    Each can be set in <code>config.yaml</code>, with a command line flag (<code>--key</code>) or
    with an environment variable. The
    <a class="text-primary hover:underline" href={`${site.base}/tools/config-builder/`}>
      config builder
    </a>
    writes the file for you, and the
    <a class="text-primary hover:underline" href={`${site.base}/schema.json`}>schema</a> gives your editor
    completion.
  </p>

  <nav aria-label="Setting groups" class="mt-4 flex flex-wrap gap-2 text-sm">
    {#each all as group (group.name)}
      <a
        class="hover:border-primary hover:text-primary rounded border border-stone-300 px-2 py-0.5 dark:border-stone-700"
        href={`#${group.name}`}
      >
        {group.name}
      </a>
    {/each}
  </nav>

  {#each all as group (group.name)}
    <section class="mt-8">
      <h2 id={group.name} class="text-xl font-semibold capitalize">{group.name}</h2>
      <div class="mt-3 overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead
            class="border-b border-stone-300 text-xs text-stone-500 uppercase dark:border-stone-700"
          >
            <tr>
              <th class="py-2 pr-4">Setting</th>
              <th class="py-2 pr-4">Default</th>
              <th class="py-2">Description</th>
            </tr>
          </thead>
          <tbody>
            {#each group.settings as s (s.key)}
              <tr id={s.key} class="border-b border-stone-200 align-top dark:border-stone-800">
                <td class="py-2 pr-4">
                  <code class="font-semibold">{s.key}</code>
                  <div class="text-xs text-stone-500">
                    {s.duration ? 'duration' : s.type} · <code>--{s.flag}</code> ·
                    <code>{s.env}</code>
                  </div>
                </td>
                <td class="py-2 pr-4"><code>{showDefault(s)}</code></td>
                <td class="py-2">{s.description}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </section>
  {/each}
</div>
