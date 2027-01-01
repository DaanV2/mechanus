<script lang="ts">
  import { conditionIcon } from '#lib/conditions.ts';
  import { createPrimitiveClient } from '#lib/stores/clients.ts';
  import { Button, Heading, Input, Select } from 'flowbite-svelte';
  import { onMount, untrack } from 'svelte';
  import type { Definitions, EntityValues } from '../../../proto/scenes/v1/primitives_pb';

  interface Props {
    /** A GM sees every entity and starts new rounds */
    gm?: boolean;
    /** The values are read again whenever this changes */
    changed?: unknown;
    /** How often they are read again on a timer, for who isn't told about changes */
    pollMs?: number;
  }

  let { gm = false, changed = undefined, pollMs = 0 }: Props = $props();

  let entities = $state<EntityValues[]>([]);
  let definitions = $state<Definitions | undefined>(undefined);
  let error = $state('');
  let rounds = $state<Record<string, number>>({}); // Typed per entity, for the next condition
  let open = $state(true);
  let reads = 0;

  const defined = $derived(
    !!definitions && (definitions.bars.length > 0 || definitions.conditions.length > 0)
  );
  const barName = (id: string) => definitions?.bars.find((b) => b.id === id)?.name ?? '';
  const condition = (id: string) => definitions?.conditions.find((c) => c.id === id);

  async function read() {
    const read = ++reads;
    try {
      const resp = await createPrimitiveClient().listEntityValues({});
      if (read !== reads) return; // A newer read is on its way
      entities = resp.entities;
      definitions = resp.definitions;
    } catch (err) {
      console.warn('could not read the bars and conditions', err);
    }
  }

  async function run(action: () => Promise<unknown>) {
    error = '';
    try {
      await action();
    } catch (err) {
      error = err instanceof Error ? err.message : 'Something went wrong';
    }
    await read();
  }

  const setBar = (entityId: string, barId: string, current: number, max: number) =>
    run(() => createPrimitiveClient().setBar({ entityId, barId, value: { current, max } }));
  const removeBar = (entityId: string, barId: string) =>
    run(() => createPrimitiveClient().setBar({ entityId, barId }));
  const setCondition = (entityId: string, conditionId: string, value: number) =>
    run(() => createPrimitiveClient().setCondition({ entityId, conditionId, rounds: value }));
  const removeCondition = (entityId: string, conditionId: string) =>
    run(() => createPrimitiveClient().setCondition({ entityId, conditionId }));
  const nextRound = () => run(() => createPrimitiveClient().nextRound({}));

  $effect(() => {
    void changed;
    untrack(read);
  });

  onMount(() => {
    if (!pollMs) return;
    const timer = setInterval(read, pollMs);

    return () => clearInterval(timer);
  });
</script>

{#if defined && entities.length > 0}
  <section class="panel space-y-3" aria-label="Bars and conditions">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <Heading tag="h3" class="w-auto text-xl">Bars and conditions</Heading>
      {#if gm}
        <Button size="sm" onclick={nextRound}>Next round</Button>
      {:else}
        <Button size="xs" color="alternative" onclick={() => (open = !open)}>
          {open ? 'Hide' : 'Show'}
        </Button>
      {/if}
    </div>
    {#if error}
      <p class="text-sm text-red-600 dark:text-red-400" role="alert">{error}</p>
    {/if}

    {#if open}
      {#each entities as entity (entity.entityId)}
        <div class="border-line space-y-2 border-t pt-2" data-testid="values-{entity.entityId}">
          <p class="text-ink font-medium">
            {entity.name}{#if entity.hidden}<span class="text-muted text-sm"> (hidden)</span>{/if}
          </p>

          {#each entity.bars as bar (bar.barId)}
            <div class="text-ink flex items-center gap-2">
              <span class="w-24 truncate">{barName(bar.barId)}</span>
              <Input
                type="number"
                class="w-24"
                aria-label="{entity.name} {barName(bar.barId)} current"
                value={bar.value?.current}
                onchange={(event) =>
                  setBar(
                    entity.entityId,
                    bar.barId,
                    Number(event.currentTarget.value),
                    bar.value?.max ?? 0
                  )}
              />
              <span>/</span>
              <Input
                type="number"
                min="0"
                class="w-24"
                aria-label="{entity.name} {barName(bar.barId)} max"
                value={bar.value?.max}
                onchange={(event) =>
                  setBar(
                    entity.entityId,
                    bar.barId,
                    bar.value?.current ?? 0,
                    Number(event.currentTarget.value)
                  )}
              />
              <Button
                size="xs"
                color="alternative"
                aria-label="Remove {barName(bar.barId)} of {entity.name}"
                onclick={() => removeBar(entity.entityId, bar.barId)}
              >
                ✕
              </Button>
            </div>
          {/each}

          <div class="flex flex-wrap gap-1">
            {#each entity.conditions as tag (tag.conditionId)}
              <Button
                size="xs"
                color="alternative"
                aria-label="Remove {condition(tag.conditionId)?.name} of {entity.name}"
                onclick={() => removeCondition(entity.entityId, tag.conditionId)}
              >
                {conditionIcon(condition(tag.conditionId)?.icon ?? '')}
                {condition(tag.conditionId)?.name}{tag.rounds > 0 ? ` (${tag.rounds})` : ''} ✕
              </Button>
            {/each}
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <Select
              size="sm"
              class="w-40"
              aria-label="Add a bar to {entity.name}"
              placeholder="Add bar"
              value=""
              items={(definitions?.bars ?? [])
                .filter((b) => !entity.bars.some((have) => have.barId === b.id))
                .map((b) => ({ value: b.id, name: b.name }))}
              onchange={(event) => {
                const id = event.currentTarget.value;
                event.currentTarget.value = '';
                if (id) void setBar(entity.entityId, id, 10, 10);
              }}
            />
            <Select
              size="sm"
              class="w-40"
              aria-label="Add a condition to {entity.name}"
              placeholder="Add condition"
              value=""
              items={(definitions?.conditions ?? []).map((c) => ({
                value: c.id,
                name: `${conditionIcon(c.icon)} ${c.name}`
              }))}
              onchange={(event) => {
                const id = event.currentTarget.value;
                event.currentTarget.value = '';
                if (id)
                  void setCondition(entity.entityId, id, Number(rounds[entity.entityId]) || 0);
              }}
            />
            <Input
              type="number"
              min="0"
              class="w-28"
              placeholder="Rounds"
              aria-label="Rounds of the next condition of {entity.name}"
              bind:value={rounds[entity.entityId]}
            />
          </div>
        </div>
      {/each}
    {/if}
  </section>
{/if}
