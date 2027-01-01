<script lang="ts">
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import { CONDITION_ICONS, conditionIcon } from '#lib/conditions.ts';
  import { createPrimitiveClient } from '#lib/stores/clients.ts';
  import { Button, Heading, Input, Select } from 'flowbite-svelte';
  import { onMount } from 'svelte';
  import { BarVisibility, type Definitions } from '../../../proto/scenes/v1/primitives_pb';

  let { campaignId }: { campaignId: string } = $props();

  const visibilities = [
    { value: BarVisibility.EVERYONE, name: 'Everyone' },
    { value: BarVisibility.OWNER, name: 'Controlling player and GM' },
    { value: BarVisibility.GM, name: 'GM only' }
  ];
  const icons = Object.keys(CONDITION_ICONS).map((name) => ({
    value: name,
    name: `${conditionIcon(name)} ${name}`
  }));

  let bars = $state<{ id: string; name: string; visibility: BarVisibility }[]>([]);
  let conditions = $state<{ id: string; name: string; icon: string }[]>([]);
  let loaded = $state(false);
  let saved = $state('');
  let error = $state<MechanusError>(null);

  const show = (definitions: Definitions | undefined) => {
    bars = (definitions?.bars ?? []).map(({ id, name, visibility }) => ({ id, name, visibility }));
    conditions = (definitions?.conditions ?? []).map(({ id, name, icon }) => ({ id, name, icon }));
  };
  const toError = (err: unknown) =>
    err instanceof Error ? err : new Error('Something went wrong');

  onMount(async () => {
    try {
      show((await createPrimitiveClient().getDefinitions({ campaignId })).definitions);
      loaded = true;
    } catch (err) {
      error = toError(err);
    }
  });

  async function save(event: SubmitEvent) {
    event.preventDefault();
    error = null;
    saved = '';
    try {
      const resp = await createPrimitiveClient().setDefinitions({
        campaignId,
        definitions: {
          bars: bars.map((b) => ({ ...b, visibility: Number(b.visibility) })),
          conditions
        }
      });
      show(resp.definitions);
      saved = 'Bars and conditions saved';
    } catch (err) {
      error = toError(err);
    }
  }
</script>

<form class="panel space-y-3" onsubmit={save} aria-label="Bars and conditions">
  <Heading tag="h3" class="text-ink dark:text-ink text-lg">Bars and conditions</Heading>

  {#each bars as bar, i (bar)}
    <div class="flex flex-wrap items-center gap-2">
      <Input class="w-48" required maxlength={64} aria-label="Bar name" bind:value={bar.name} />
      <Select
        class="w-64"
        aria-label="Who sees the bar"
        items={visibilities}
        bind:value={bar.visibility}
      />
      <Button size="xs" color="alternative" onclick={() => bars.splice(i, 1)}>Remove</Button>
    </div>
  {/each}
  <Button
    size="sm"
    color="alternative"
    onclick={() => bars.push({ id: '', name: '', visibility: BarVisibility.OWNER })}
  >
    Add bar
  </Button>

  {#each conditions as tag, i (tag)}
    <div class="flex flex-wrap items-center gap-2">
      <Input
        class="w-48"
        required
        maxlength={64}
        aria-label="Condition name"
        bind:value={tag.name}
      />
      <Select class="w-64" aria-label="Icon" items={icons} bind:value={tag.icon} />
      <Button size="xs" color="alternative" onclick={() => conditions.splice(i, 1)}>Remove</Button>
    </div>
  {/each}
  <Button
    size="sm"
    color="alternative"
    onclick={() => conditions.push({ id: '', name: '', icon: 'other' })}
  >
    Add condition
  </Button>

  <p class="text-muted text-sm">Removing one also takes it off every character and entity.</p>
  <ActionButton intent="create" type="submit" disabled={!loaded}>
    Save bars and conditions
  </ActionButton>
  {#if saved}
    <p class="text-ok-700 dark:text-ok-400 text-sm" role="status">{saved}</p>
  {/if}
  <ErrorMessage title="Bars and conditions" {error} />
</form>
