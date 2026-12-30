<script lang="ts">
  import { goto } from '$app/navigation';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import Footer from '#lib/components/footer.svelte';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Page from '#lib/components/page.svelte';
  import { userHandler } from '#lib/handlers/user.ts';
  import { createCampaignClient, createCharacterClient } from '#lib/stores/clients.ts';
  import { ConnectError } from '@connectrpc/connect';
  import { onMount } from 'svelte';
  import type { Campaign } from '../../proto/campaigns/v1/campaign_pb';
  import type { Character } from '../../proto/campaigns/v1/character_pb';

  let characters = $state<Character[] | undefined>(undefined);
  let campaigns = $state<Campaign[]>([]);
  let errorObj = $state<MechanusError>(null);

  const campaignName = (id: string) => campaigns.find((c) => c.id === id)?.name ?? '';

  onMount(async () => {
    const current = await userHandler.restore();
    if (!current.loggedin) return goto('/users/login');

    try {
      const [list, resp] = await Promise.all([
        createCharacterClient().list({ own: true }),
        createCampaignClient().list({})
      ]);
      campaigns = resp.campaigns;
      characters = list.characters;
    } catch (err) {
      errorObj =
        err instanceof ConnectError
          ? err.rawMessage
          : err instanceof Error
            ? err
            : new Error('An unexpected error occurred.');
    }
  });
</script>

<svelte:head>
  <title>Characters</title>
</svelte:head>

<NavBar />

<Page title="Your characters">
  <ErrorMessage title="Characters" error={errorObj} />

  {#if characters === undefined}
    {#if !errorObj}
      <p class="text-muted p-4">Loading characters...</p>
    {/if}
  {:else if characters.length === 0}
    <p class="text-muted p-4">
      You have no characters yet. Add one on the page of a <a href="/campaigns" class="link">
        campaign
      </a>.
    </p>
  {:else}
    <ul
      class="bg-surface border-line divide-line divide-y overflow-hidden rounded-lg border"
      aria-label="Characters"
    >
      {#each characters as character (character.id)}
        <li>
          <a
            href={`/characters/edit/?id=${encodeURIComponent(character.id)}`}
            class="hover:bg-page group flex items-center justify-between gap-4 px-5 py-4 transition-colors"
          >
            <span class="text-ink group-hover:text-accent min-w-0 font-semibold break-words">
              {character.name}
            </span>
            <span class="text-muted flex min-w-0 items-center gap-2 text-sm break-words">
              {campaignName(character.campaignId)}
              <span aria-hidden="true">&rsaquo;</span>
            </span>
          </a>
        </li>
      {/each}
    </ul>
  {/if}
</Page>

<Footer />
