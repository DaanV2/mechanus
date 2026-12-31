<script lang="ts">
  import { goto } from '$app/navigation';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import Footer from '#lib/components/footer.svelte';
  import Hue from '#lib/components/integrations/hue.svelte';
  import Mqtt from '#lib/components/integrations/mqtt.svelte';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Page from '#lib/components/page.svelte';
  import { userHandler } from '#lib/handlers/user.ts';
  import { createIntegrationClient } from '#lib/stores/clients.ts';
  import { onMount } from 'svelte';
  import type { Integration } from '../../proto/integrations/v1/integrations_pb';

  // Connections change on their own: a bridge that comes up, a broker that goes away
  const REFRESH_MS = 3000;

  let integrations = $state<Integration[]>([]);
  let errorObj = $state<MechanusError>(null);

  let hue = $derived(integrations.find((i) => i.id === 'hue'));
  let mqtt = $derived(integrations.find((i) => i.id === 'mqtt'));

  async function load() {
    try {
      integrations = (await createIntegrationClient().list({})).integrations;
      errorObj = null;
    } catch (err) {
      errorObj = err instanceof Error ? err : new Error('An unexpected error occurred.');
    }
  }

  onMount(() => {
    let timer: ReturnType<typeof setTimeout> | undefined;
    let left = false;

    async function refresh() {
      await load();
      if (!left) timer = setTimeout(refresh, REFRESH_MS);
    }

    async function start() {
      if (!(await userHandler.restore()).loggedin) {
        goto('/users/login');

        return;
      }
      if (!userHandler.isOperator) {
        goto('/users/profile');

        return;
      }
      await refresh();
    }
    start();

    return () => {
      left = true;
      clearTimeout(timer);
    };
  });
</script>

<svelte:head>
  <title>Integrations</title>
</svelte:head>

<NavBar />

<Page>
  <div class="space-y-4">
    <h1 class="text-ink text-2xl font-bold">Integrations</h1>
    <p class="text-muted">
      Connect the lights and devices your scenes use. Which light or device a scene drives is set in
      the room.
    </p>

    <ErrorMessage error={errorObj} title="Integrations error" />

    {#if hue}
      <Hue integration={hue} onchange={load} />
    {/if}
    {#if mqtt}
      <Mqtt integration={mqtt} onchange={load} />
    {/if}
  </div>
</Page>

<Footer />
