<script lang="ts">
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import { createIntegrationClient } from '#lib/stores/clients.ts';
  import { Input, Label } from 'flowbite-svelte';
  import { untrack } from 'svelte';
  import {
    IntegrationSource,
    type Integration
  } from '../../../proto/integrations/v1/integrations_pb';
  import Status from './status.svelte';

  let { integration, onchange }: { integration: Integration; onchange: () => Promise<void> } =
    $props();

  // Closing the old connection can take the server a while
  const CHANGE_TIMEOUT_MS = 20_000;

  // Filled once with what is saved, a later refresh must not overwrite what is being typed
  let broker = $state(untrack(() => integration.address));
  let username = $state(untrack(() => integration.username));
  let password = $state('');
  let saving = $state(false);
  let message = $state('');
  let errorObj = $state<MechanusError>(null);

  let readOnly = $derived(integration.source === IntegrationSource.SERVER);
  let saved = $derived(integration.source === IntegrationSource.SAVED);
  let keepsPassword = $derived(
    saved &&
      integration.hasSecret &&
      broker.trim() === integration.address &&
      username === integration.username
  );

  function toError(err: unknown): MechanusError {
    return err instanceof Error ? err : new Error('An unexpected error occurred.');
  }

  async function save(event: Event) {
    event.preventDefault();
    errorObj = null;
    message = '';
    saving = true;
    try {
      await createIntegrationClient().saveMqtt(
        { broker: broker.trim(), username, password },
        { timeoutMs: CHANGE_TIMEOUT_MS }
      );
      password = '';
      message = 'Saved.';
      await onchange();
    } catch (err) {
      errorObj = toError(err);
    } finally {
      saving = false;
    }
  }

  async function remove() {
    errorObj = null;
    message = '';
    try {
      await createIntegrationClient().remove(
        { id: integration.id },
        { timeoutMs: CHANGE_TIMEOUT_MS }
      );
      broker = '';
      username = '';
      password = '';
      await onchange();
    } catch (err) {
      errorObj = toError(err);
    }
  }
</script>

<section class="panel space-y-3" aria-labelledby="mqtt-title">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h2 id="mqtt-title" class="text-ink text-lg font-bold">MQTT</h2>
    <div class="flex flex-wrap items-center gap-2"><Status {integration} /></div>
  </div>
  <p class="text-muted text-sm">Your own devices, such as a fog machine, through an MQTT broker.</p>

  {#if readOnly}
    <p class="text-ink text-sm">Broker <code>{integration.address}</code></p>
    <p class="text-muted text-sm">
      Set by the server configuration. Change it there, this page cannot.
    </p>
  {:else}
    <form class="space-y-3" onsubmit={save}>
      <Label class="space-y-2">
        <span class="text-ink">Broker address</span>
        <Input type="text" required placeholder="tcp://192.168.1.10:1883" bind:value={broker} />
      </Label>
      <Label class="space-y-2">
        <span class="text-ink">Username (optional)</span>
        <Input type="text" autocomplete="off" bind:value={username} />
      </Label>
      <Label class="space-y-2">
        <span class="text-ink">Password</span>
        <Input
          type="password"
          autocomplete="new-password"
          disabled={!username}
          placeholder={keepsPassword ? 'Leave empty to keep the saved password' : ''}
          bind:value={password}
        />
      </Label>
      <ActionButton intent="create" type="submit" disabled={saving}>Save</ActionButton>
    </form>
    {#if message}
      <p class="text-ink text-sm" role="status">{message}</p>
    {/if}
    {#if saved}
      <ActionButton intent="delete" size="xs" onclick={remove}>Remove</ActionButton>
    {/if}
  {/if}

  <ErrorMessage error={errorObj} title="MQTT error" />
</section>
