<script lang="ts">
  import { goto, replaceState } from '$app/navigation';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import Footer from '#lib/components/footer.svelte';
  import { characterJournal } from '#lib/components/journal/characters.ts';
  import { journalError, lostAccess } from '#lib/components/journal/errors.ts';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Page from '#lib/components/page.svelte';
  import { userHandler } from '#lib/handlers/user.ts';
  import {
    createCampaignClient,
    createCharacterClient,
    createJournalClient
  } from '#lib/stores/clients.ts';
  import { follow } from '#lib/updates/follow.ts';
  import { Label, Select } from 'flowbite-svelte';
  import { onDestroy, onMount } from 'svelte';
  import type { Campaign } from '../../proto/campaigns/v1/campaign_pb';
  import type { Character } from '../../proto/campaigns/v1/character_pb';
  import type { JournalEntry } from '../../proto/campaigns/v1/journal_pb';

  let campaigns = $state<Campaign[] | undefined>(undefined);
  let campaignId = $state('');
  let characters = $state<Character[]>([]);
  let entries = $state<JournalEntry[]>([]);
  let loaded = $state(false);
  let errorObj = $state<MechanusError>(null);

  let campaign = $derived(campaigns?.find((c) => c.id === campaignId));
  // Only the characters with something in their journal that the user may see
  let journals = $derived(
    characters
      .map((character) => ({
        character,
        notes: characterJournal(entries, character.ownerId).reduce(
          (total, entry) => total + entry.notes.length,
          0
        )
      }))
      .filter((journal) => journal.notes > 0)
  );

  // A read that was overtaken by a later one is dropped, it may be of another campaign
  let latestRead = 0;
  let selections = 0;
  let unfollow: (() => void) | undefined;
  let gone = false;

  const playerName = (id: string) =>
    campaign?.members.find((member) => member.id === id)?.name ?? 'left the campaign';

  async function load() {
    const read = ++latestRead;
    const id = campaignId;
    try {
      const [journal, list] = await Promise.all([
        createJournalClient().list({ campaignId: id }),
        createCharacterClient().list({ campaignId: id })
      ]);
      if (read !== latestRead) return;
      entries = journal.entries;
      characters = list.characters;
      loaded = true;
      errorObj = null;
    } catch (err) {
      if (read !== latestRead) return;
      // What may not be read anymore is taken away, a dropped connection keeps the page
      if (lostAccess(err)) {
        entries = [];
        characters = [];
        loaded = false;
      }
      errorObj = journalError(err);
    }
  }

  async function select(id: string) {
    const selection = ++selections;
    unfollow?.();
    unfollow = undefined;
    campaignId = id;
    entries = [];
    characters = [];
    loaded = false;
    errorObj = null;
    if (id === '') return;

    await load();
    // Another campaign may have been picked, or the page left, while reading
    if (gone || selection !== selections) return;
    unfollow = follow([{ topic: 'journal', campaignId: id, read: load }]);
  }

  function pick(id: string) {
    // Kept in the address, so going back from a journal returns to this campaign
    replaceState(`/journals/?id=${encodeURIComponent(id)}`, {});
    select(id);
  }

  onMount(async () => {
    const current = await userHandler.restore();
    if (!current.loggedin) return goto('/users/login');

    try {
      campaigns = (await createCampaignClient().list({})).campaigns;
    } catch (err) {
      errorObj = journalError(err);
      return;
    }

    // The page is prerendered, so the id is read client side from the query string
    const asked = new URLSearchParams(window.location.search).get('id') ?? '';
    const only = campaigns.length === 1 ? campaigns[0].id : '';
    await select(asked || only);
  });

  onDestroy(() => {
    gone = true;
    unfollow?.();
  });
</script>

<svelte:head>
  <title>Journals</title>
</svelte:head>

<NavBar />

<Page title="Journals">
  <div class="space-y-6">
    <ErrorMessage title="Journals" error={errorObj} />

    {#if campaigns === undefined}
      <p class="text-muted">Loading campaigns...</p>
    {:else if campaigns.length === 0}
      <p class="text-muted">You are not in any campaigns yet.</p>
    {:else}
      <Label class="text-ink dark:text-ink space-y-2">
        <span>Campaign</span>
        <Select
          placeholder="Select a campaign"
          items={campaigns.map((c) => ({ value: c.id, name: c.name }))}
          value={campaignId}
          onchange={(event) => pick(event.currentTarget.value)}
        />
      </Label>
    {/if}

    {#if loaded}
      <ul
        class="bg-surface border-line divide-line divide-y overflow-hidden rounded-lg border"
        aria-label="Journals"
      >
        <li>
          <a
            href="/campaigns/journal/?id={encodeURIComponent(campaignId)}"
            class="hover:bg-page group flex items-center justify-between gap-4 px-5 py-4 transition-colors"
          >
            <span class="text-ink group-hover:text-accent font-semibold">Campaign journal</span>
            <span class="text-muted flex shrink-0 items-center gap-2 text-sm">
              {entries.length} entr{entries.length === 1 ? 'y' : 'ies'}
              <span aria-hidden="true">&rsaquo;</span>
            </span>
          </a>
        </li>
        {#each journals as { character, notes } (character.id)}
          <li>
            <a
              href="/journals/character/?campaign={encodeURIComponent(
                campaignId
              )}&id={encodeURIComponent(character.id)}"
              class="hover:bg-page group flex items-center justify-between gap-4 px-5 py-4 transition-colors"
            >
              <span class="min-w-0 break-words">
                <span class="text-ink group-hover:text-accent font-semibold">{character.name}</span>
                <span class="text-muted text-sm">({playerName(character.ownerId)})</span>
              </span>
              <span class="text-muted flex shrink-0 items-center gap-2 text-sm">
                {notes} note{notes === 1 ? '' : 's'}
                <span aria-hidden="true">&rsaquo;</span>
              </span>
            </a>
          </li>
        {/each}
      </ul>
      {#if journals.length === 0}
        <p class="text-muted">No character has notes you can see yet.</p>
      {/if}
    {/if}
  </div>
</Page>

<Footer />
