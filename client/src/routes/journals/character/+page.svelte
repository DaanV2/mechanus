<script lang="ts">
  import { goto } from '$app/navigation';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import Footer from '#lib/components/footer.svelte';
  import { characterJournal } from '#lib/components/journal/characters.ts';
  import { journalError, lostAccess } from '#lib/components/journal/errors.ts';
  import Notes from '#lib/components/journal/notes.svelte';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Page from '#lib/components/page.svelte';
  import { hasRole } from '#lib/authentication/roles.ts';
  import { userHandler } from '#lib/handlers/user.ts';
  import {
    createCampaignClient,
    createCharacterClient,
    createJournalClient
  } from '#lib/stores/clients.ts';
  import { follow } from '#lib/updates/follow.ts';
  import { Heading } from 'flowbite-svelte';
  import { onDestroy, onMount } from 'svelte';
  import type { Character } from '../../../proto/campaigns/v1/character_pb';
  import type { JournalEntry } from '../../../proto/campaigns/v1/journal_pb';

  let campaignId = $state('');
  let characterId = '';
  let campaignName = $state('');
  let character = $state<Character | undefined>(undefined);
  let entries = $state<JournalEntry[]>([]);
  let loaded = $state(false);
  let loadError = $state<MechanusError>(null);
  let actionError = $state<MechanusError>(null);
  // Who is logged in, empty when they may not write
  let writerId = $state('');

  let journal = $derived(character ? characterJournal(entries, character.ownerId) : []);
  // Only the player of the character adds notes here, those of others would not be listed
  let canWrite = $derived(writerId !== '' && character?.ownerId === writerId);

  // A read that was overtaken by a later one is dropped, it may be from before a change
  let latestRead = 0;
  let unfollow: (() => void) | undefined;
  let gone = false;

  async function load() {
    const read = ++latestRead;
    try {
      const [list, resp] = await Promise.all([
        createCharacterClient().list({ campaignId }),
        createJournalClient().list({ campaignId })
      ]);
      if (read !== latestRead) return;
      character = list.characters.find((c) => c.id === characterId);
      entries = resp.entries;
      loaded = character !== undefined;
      loadError = character ? null : 'This character does not exist';
    } catch (err) {
      if (read !== latestRead) return;
      // What may not be read anymore is taken away, a dropped connection keeps the page
      if (lostAccess(err)) {
        character = undefined;
        entries = [];
        loaded = false;
      }
      loadError = journalError(err);
    }
  }

  async function run(action: () => Promise<unknown>): Promise<boolean> {
    actionError = null;
    try {
      await action();
    } catch (err) {
      actionError = journalError(err);
      await load();

      return false;
    }
    await load();

    return true;
  }

  onMount(async () => {
    const current = await userHandler.restore();
    if (!current.loggedin) return goto('/users/login');
    writerId = hasRole(current.data.user.roles, 'user') ? current.data.user.id : '';

    // The page is prerendered, so the ids are read client side from the query string
    const query = new URLSearchParams(window.location.search);
    campaignId = query.get('campaign') ?? '';
    characterId = query.get('id') ?? '';
    if (campaignId === '' || characterId === '') {
      loadError = 'No character selected';
      return;
    }

    try {
      campaignName =
        (await createCampaignClient().get({ id: campaignId })).campaign?.name ?? campaignName;
    } catch (err) {
      loadError = journalError(err);
      return;
    }
    await load();
    if (gone) return;

    unfollow = follow([{ topic: 'journal', campaignId, read: load }]);
  });

  onDestroy(() => {
    gone = true;
    unfollow?.();
  });
</script>

<svelte:head>
  <title>{character ? `Journal - ${character.name}` : 'Journal'}</title>
</svelte:head>

<NavBar />

<Page>
  <a href="/journals/?id={campaignId}" class="link mb-4 inline-block text-sm">
    &larr; Back to the journals
  </a>
  <Heading tag="h2" class="text-ink dark:text-ink pb-3 break-words">
    {character ? `Journal of ${character.name}` : 'Journal'}
  </Heading>
  {#if campaignName}
    <p class="text-muted pb-3">{campaignName}</p>
  {/if}

  <div class="space-y-6">
    <ErrorMessage title="Journal" error={loadError} />
    <ErrorMessage title="Journal" error={actionError} />

    {#if loaded}
      <p class="text-muted text-sm">
        {#if canWrite}
          The notes of this character's player. Add to an entry here, a first note on another entry
          is written in the
        {:else}
          The notes of this character's player. New notes are written in the
        {/if}
        <a href="/campaigns/journal/?id={campaignId}" class="link">campaign journal</a>.
      </p>
    {/if}

    {#each journal as entry (entry.id)}
      <article class="panel space-y-3" aria-label={entry.title}>
        <Heading tag="h3" class="text-ink dark:text-ink text-lg break-words">{entry.title}</Heading>
        <Notes {entry} {canWrite} {run} />
      </article>
    {:else}
      {#if loaded}
        <p class="text-muted">There are no notes you can see.</p>
      {/if}
    {/each}
  </div>
</Page>

<Footer />
