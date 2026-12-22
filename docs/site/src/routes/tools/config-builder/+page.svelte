<script lang="ts">
  import { site } from '#lib/site.js';
  import { groups, showDefault, flatten, type Setting } from '#lib/schema.ts';
  import { changed, toYaml, type Values } from '#lib/config-yaml.ts';

  const settings = flatten();
  const all = groups(settings);
  const durationPattern = /^([0-9]+(\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$/;

  let values = $state<Values>({});
  let filter = $state('');
  let copied = $state(false);

  const yaml = $derived(toYaml(settings, values, site.schemaUrl));
  const count = $derived(changed(settings, values).length);
  const shown = (s: Setting) =>
    !filter.trim() ||
    `${s.key} ${s.description}`.toLowerCase().includes(filter.trim().toLowerCase());

  const valueOf = (s: Setting) => values[s.key] ?? s.default;
  const invalid = (s: Setting) =>
    s.duration &&
    typeof values[s.key] === 'string' &&
    values[s.key] !== '' &&
    !durationPattern.test(values[s.key] as string);

  function set(s: Setting, value: Setting['default']) {
    values[s.key] = value;
  }

  function setNumber(s: Setting, raw: string) {
    // An empty or half-typed number goes back to the default instead of becoming NaN in the file.
    const n = Number.parseInt(raw, 10);
    set(s, Number.isNaN(n) ? (s.default as number) : n);
  }

  function setList(s: Setting, raw: string) {
    set(
      s,
      raw
        .split('\n')
        .map((l) => l.trim())
        .filter(Boolean)
    );
  }

  async function copy() {
    await navigator.clipboard.writeText(yaml);
    copied = true;
    setTimeout(() => (copied = false), 1500);
  }

  function download() {
    const url = URL.createObjectURL(new Blob([yaml], { type: 'text/yaml' }));
    const a = Object.assign(document.createElement('a'), { href: url, download: 'config.yaml' });
    a.click();
    URL.revokeObjectURL(url);
  }

  const locations = [
    ['Linux', '~/.config/mechanus/config.yaml'],
    ['macOS', '~/Library/Application Support/mechanus/config.yaml'],
    ['Windows', '%APPDATA%\\mechanus\\config.yaml'],
    ['Docker', 'config.yaml in the folder you mount at /app/.config']
  ];
</script>

<svelte:head>
  <title>Config builder · Tools · {site.title}</title>
</svelte:head>

<p class="text-primary mb-1 text-sm font-medium tracking-wide uppercase">Tools</p>
<h1 class="text-3xl font-bold tracking-tight">Config builder</h1>
<p class="mt-2 max-w-3xl text-stone-600 dark:text-stone-400">
  Change the settings you care about and copy the <code>config.yaml</code>. Only settings that
  differ from their default are written, and the first line makes editors validate the file against
  the
  <a class="text-primary hover:underline" href={`${site.base}/schema.json`}>published schema</a>.
  Nothing leaves your browser.
</p>

<div class="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_24rem]" data-pagefind-body>
  <div>
    <input
      type="search"
      placeholder="Filter settings"
      aria-label="Filter settings"
      bind:value={filter}
      class="mb-4 w-full rounded border border-stone-300 bg-transparent px-3 py-2 text-sm dark:border-stone-700"
    />

    {#each all as group (group.name)}
      {@const visible = group.settings.filter(shown)}
      {#if visible.length}
        <details
          class="mb-3 rounded-lg border border-stone-200 dark:border-stone-800"
          open={Boolean(filter) || group.name === 'server'}
        >
          <summary class="cursor-pointer px-4 py-2 font-medium">
            {group.name}
            <span class="text-sm font-normal text-stone-500">({visible.length})</span>
          </summary>
          <div class="space-y-4 border-t border-stone-200 p-4 dark:border-stone-800">
            {#each visible as s (s.key)}
              <div>
                <label for={s.key} class="block font-mono text-sm font-medium">{s.key}</label>
                <p class="mb-1 text-xs text-stone-500">
                  {s.description} Default: <code>{showDefault(s)}</code>
                </p>
                {#if s.type === 'boolean'}
                  <input
                    id={s.key}
                    type="checkbox"
                    checked={valueOf(s) as boolean}
                    onchange={(e) => set(s, e.currentTarget.checked)}
                  />
                {:else if s.type === 'integer'}
                  <input
                    id={s.key}
                    type="number"
                    value={valueOf(s) as number}
                    oninput={(e) => setNumber(s, e.currentTarget.value)}
                    class="w-40 rounded border border-stone-300 bg-transparent px-2 py-1 text-sm dark:border-stone-700"
                  />
                {:else if s.type === 'array'}
                  <textarea
                    id={s.key}
                    rows="3"
                    placeholder="One per line"
                    value={(valueOf(s) as string[]).join('\n')}
                    oninput={(e) => setList(s, e.currentTarget.value)}
                    class="w-full rounded border border-stone-300 bg-transparent px-2 py-1 text-sm dark:border-stone-700"
                  ></textarea>
                {:else}
                  <input
                    id={s.key}
                    type="text"
                    placeholder={s.duration ? 'such as 90m or 36h' : undefined}
                    value={valueOf(s) as string}
                    oninput={(e) => set(s, e.currentTarget.value)}
                    aria-invalid={invalid(s)}
                    class="w-full rounded border border-stone-300 bg-transparent px-2 py-1 text-sm aria-[invalid=true]:border-red-500 dark:border-stone-700"
                  />
                  {#if invalid(s)}
                    <p class="mt-1 text-xs text-red-600">
                      Not a duration, use units like 90m or 36h.
                    </p>
                  {/if}
                {/if}
              </div>
            {/each}
          </div>
        </details>
      {/if}
    {/each}
  </div>

  <aside class="lg:sticky lg:top-20 lg:self-start">
    <div class="flex items-center justify-between">
      <h2 class="font-semibold">
        config.yaml <span class="text-sm font-normal text-stone-500">({count} changed)</span>
      </h2>
      <div class="flex gap-2">
        <button
          class="rounded border border-stone-300 px-2 py-1 text-sm hover:bg-stone-100 dark:border-stone-700 dark:hover:bg-stone-800"
          onclick={copy}
        >
          {copied ? 'Copied' : 'Copy'}
        </button>
        <button
          class="bg-primary rounded px-2 py-1 text-sm text-white hover:opacity-90"
          onclick={download}
        >
          Download
        </button>
      </div>
    </div>
    <pre
      aria-label="config.yaml preview"
      class="mt-2 max-h-[60vh] overflow-auto rounded-lg bg-stone-100 p-3 text-xs dark:bg-stone-900"><code
        >{yaml}</code
      ></pre>

    <h3 class="mt-4 text-sm font-semibold">Where to put it</h3>
    <ul class="mt-1 space-y-1 text-xs text-stone-600 dark:text-stone-400">
      {#each locations as [os, where] (os)}
        <li><strong>{os}:</strong> <code>{where}</code></li>
      {/each}
    </ul>
    <p class="mt-2 text-xs text-stone-500">
      <code>mechanus config paths</code> prints the folders on your machine, and the
      <a class="text-primary hover:underline" href={`${site.base}/reference/config-file/`}>
        config file reference
      </a> lists them all.
    </p>
  </aside>
</div>
