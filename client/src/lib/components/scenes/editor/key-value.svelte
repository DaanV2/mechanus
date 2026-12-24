<!-- Editor of a map of texts, such as the tags of a variant or the params of a screen. -->
<script lang="ts">
  import { Button, Input } from 'flowbite-svelte';
  import { untrack } from 'svelte';

  interface Props {
    values: { [key: string]: string };
    /** What the entries are, used in the labels */
    label: string;
  }
  let { values = $bindable(), label }: Props = $props();

  // Rows of their own, so renaming a key doesn't move the row or overwrite another one while typing
  let rows = $state(untrack(() => Object.entries(values).map(([key, value]) => ({ key, value }))));

  const write = () =>
    (values = Object.fromEntries(rows.filter((r) => r.key).map((r) => [r.key, r.value])));

  const taken = (i: number) => rows.some((r, j) => j < i && r.key === rows[i].key);

  // Blocks saving, as only one of two entries with a key would be kept
  const unique = (used: boolean) => (input: HTMLInputElement) =>
    input.setCustomValidity(used ? 'This name is used twice' : '');
</script>

<div class="space-y-1" role="group" aria-label={label}>
  <span class="text-sm font-medium">{label}</span>
  {#each rows as row, i (row)}
    <div class="flex flex-wrap items-center gap-2">
      <input
        class="border-line w-40 rounded-lg border bg-transparent p-2 text-sm"
        aria-label={`${label} name`}
        required
        bind:value={row.key}
        oninput={write}
        {@attach unique(taken(i))}
      />
      <div class="min-w-40 grow">
        <Input
          type="text"
          size="sm"
          aria-label={`${label} value`}
          bind:value={row.value}
          oninput={write}
        />
      </div>
      <Button
        size="xs"
        color="red"
        outline
        aria-label={`Remove from ${label}`}
        onclick={() => (rows.splice(i, 1), write())}
      >
        Remove
      </Button>
    </div>
  {/each}
  <Button size="xs" color="alternative" onclick={() => rows.push({ key: '', value: '' })}>
    Add to {label.toLowerCase()}
  </Button>
</div>
