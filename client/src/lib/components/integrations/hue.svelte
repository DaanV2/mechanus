<script lang="ts">
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import { createIntegrationClient } from '#lib/stores/clients.ts';
  import { sleep } from '#lib/timings/sleep.ts';
  import { Input, Label, Radio } from 'flowbite-svelte';
  import { onDestroy, untrack } from 'svelte';
  import {
    IntegrationSource,
    type HueBridge,
    type Integration
  } from '../../../proto/integrations/v1/integrations_pb';
  import Status from './status.svelte';

  let { integration, onchange }: { integration: Integration; onchange: () => Promise<void> } =
    $props();

  // How long the server gets to search or pair, and how long the button can be pressed
  const SEARCH_TIMEOUT_MS = 20_000;
  const PAIR_ATTEMPTS = 15;
  const PAIR_INTERVAL_MS = 2000;

  let mode = $state<'guided' | 'manual'>('guided');
  let bridges = $state<HueBridge[] | undefined>(undefined);
  let address = $state('');
  let appKey = $state('');
  let searching = $state(false);
  let pairing = $state(false);
  let saving = $state(false);
  let message = $state('');
  let errorObj = $state<MechanusError>(null);
  // A newer attempt, cancelling or leaving the page ends the one before
  let attempt = 0;

  let readOnly = $derived(integration.source === IntegrationSource.SERVER);
  let saved = $derived(integration.source === IntegrationSource.SAVED);
  let keepsKey = $derived(saved && integration.hasSecret && address.trim() === integration.address);

  function toError(err: unknown): MechanusError {
    return err instanceof Error ? err : new Error('An unexpected error occurred.');
  }

  async function search() {
    errorObj = null;
    message = '';
    searching = true;
    try {
      const response = await createIntegrationClient().discoverHueBridges(
        {},
        { timeoutMs: SEARCH_TIMEOUT_MS }
      );
      bridges = response.bridges;
      if (response.bridges.length === 1) address = response.bridges[0].address;
    } catch (err) {
      errorObj = toError(err);
    } finally {
      searching = false;
    }
  }

  async function pair(event: Event) {
    event.preventDefault();
    errorObj = null;
    const current = ++attempt;
    pairing = true;
    message = 'Press the button on top of the bridge.';

    try {
      for (let i = 0; i < PAIR_ATTEMPTS && current === attempt; i++) {
        const response = await createIntegrationClient().pairHue(
          { bridge: address.trim() },
          { timeoutMs: SEARCH_TIMEOUT_MS }
        );
        if (!response.buttonNotPressed) {
          message = 'Paired with the bridge.';
          await onchange();

          return;
        }
        await sleep(PAIR_INTERVAL_MS);
      }
      if (current === attempt) message = 'The button was not pressed in time. Try again.';
    } catch (err) {
      message = '';
      errorObj = toError(err);
    } finally {
      if (current === attempt) pairing = false;
    }
  }

  function cancel() {
    attempt++;
    pairing = false;
    message = '';
  }

  async function save(event: Event) {
    event.preventDefault();
    errorObj = null;
    message = '';
    saving = true;
    try {
      await createIntegrationClient().saveHue(
        { bridge: address.trim(), appKey },
        { timeoutMs: SEARCH_TIMEOUT_MS }
      );
      appKey = '';
      message = 'Saved.';
      await onchange();
    } catch (err) {
      errorObj = toError(err);
    } finally {
      saving = false;
    }
  }

  async function remove() {
    cancel();
    errorObj = null;
    try {
      await createIntegrationClient().remove(
        { id: integration.id },
        { timeoutMs: SEARCH_TIMEOUT_MS }
      );
      await onchange();
    } catch (err) {
      errorObj = toError(err);
    }
  }

  // Another way of setting up starts clean
  $effect(() => {
    if (mode) {
      untrack(() => {
        cancel();
        errorObj = null;
      });
    }
  });

  onDestroy(() => attempt++);
</script>

<section class="panel space-y-3" aria-labelledby="hue-title">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h2 id="hue-title" class="text-ink text-lg font-bold">Philips Hue</h2>
    <div class="flex flex-wrap items-center gap-2"><Status {integration} /></div>
  </div>
  <p class="text-muted text-sm">Lights, rooms, zones and entertainment areas of one Hue bridge.</p>

  {#if integration.address}
    <p class="text-ink text-sm">
      Bridge <code>{integration.address}</code>, application key
      {integration.hasSecret ? 'set' : 'not set'}
    </p>
  {/if}

  {#if readOnly}
    <p class="text-muted text-sm">
      Set by the server configuration. Change it there, this page cannot.
    </p>
  {:else}
    <div class="flex flex-wrap gap-4">
      <Radio name="hue-mode" value="guided" bind:group={mode}>Guided setup</Radio>
      <Radio name="hue-mode" value="manual" bind:group={mode}>I have an application key</Radio>
    </div>

    {#if mode === 'guided'}
      <form class="space-y-3" onsubmit={pair}>
        <ActionButton type="button" onclick={search} disabled={searching || pairing}>
          {searching ? 'Searching…' : 'Search for bridges'}
        </ActionButton>
        {#if bridges}
          {#if bridges.length === 0}
            <p class="text-muted text-sm">No bridge found. Enter its address below.</p>
          {:else}
            <fieldset class="space-y-2">
              <legend class="text-ink mb-2 text-sm">Bridges found</legend>
              {#each bridges as bridge (bridge.address)}
                <Radio value={bridge.address} bind:group={address}>
                  {bridge.name || 'Hue bridge'} ({bridge.address})
                </Radio>
              {/each}
            </fieldset>
          {/if}
        {/if}
        <Label class="space-y-2">
          <span class="text-ink">Bridge address</span>
          <Input type="text" required placeholder="192.168.1.20" bind:value={address} />
        </Label>
        <div class="flex gap-2">
          <ActionButton intent="create" type="submit" disabled={pairing}>Pair</ActionButton>
          {#if pairing}
            <ActionButton type="button" onclick={cancel}>Cancel</ActionButton>
          {/if}
        </div>
      </form>
    {:else}
      <form class="space-y-3" onsubmit={save}>
        <Label class="space-y-2">
          <span class="text-ink">Bridge address</span>
          <Input type="text" required placeholder="192.168.1.20" bind:value={address} />
        </Label>
        <Label class="space-y-2">
          <span class="text-ink">Application key</span>
          <Input
            type="password"
            autocomplete="off"
            required={!keepsKey}
            placeholder={keepsKey ? 'Leave empty to keep the saved key' : ''}
            bind:value={appKey}
          />
        </Label>
        <ActionButton intent="create" type="submit" disabled={saving}>Save</ActionButton>
      </form>
    {/if}

    {#if message}
      <p class="text-ink text-sm" role="status">{message}</p>
    {/if}
    {#if saved}
      <ActionButton intent="delete" size="xs" onclick={remove}>Remove</ActionButton>
    {/if}
  {/if}

  <ErrorMessage error={errorObj} title="Philips Hue error" />
</section>
