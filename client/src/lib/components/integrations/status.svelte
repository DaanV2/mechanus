<script lang="ts">
  import { Badge } from 'flowbite-svelte';
  import {
    IntegrationState,
    type Integration
  } from '../../../proto/integrations/v1/integrations_pb';

  let { integration }: { integration: Integration } = $props();

  // A record, so the type check fails when a state has no label
  const STATES: Record<
    Exclude<IntegrationState, IntegrationState.UNSPECIFIED>,
    { label: string; color: 'gray' | 'yellow' | 'green' | 'red' }
  > = {
    [IntegrationState.NOT_CONFIGURED]: { label: 'Not set up', color: 'gray' },
    [IntegrationState.CONNECTING]: { label: 'Connecting', color: 'yellow' },
    [IntegrationState.CONNECTED]: { label: 'Connected', color: 'green' },
    [IntegrationState.UNREACHABLE]: { label: 'Not reachable', color: 'red' }
  };
  let state = $derived(
    STATES[
      integration.state === IntegrationState.UNSPECIFIED
        ? IntegrationState.NOT_CONFIGURED
        : integration.state
    ]
  );
</script>

<Badge color={state.color}>{state.label}</Badge>
{#if integration.error}
  <p class="text-muted text-sm break-words">{integration.error}</p>
{/if}
