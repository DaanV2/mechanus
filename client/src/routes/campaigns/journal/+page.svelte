<script lang="ts">
  import { goto } from '$app/navigation';
  import { assetSource } from '#lib/api/assets_v1.ts';
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import Footer from '#lib/components/footer.svelte';
  import EntryForm, { type EntryDraft } from '#lib/components/journal/entry-form.svelte';
  import { journalError } from '#lib/components/journal/errors.ts';
  import Notes from '#lib/components/journal/notes.svelte';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Page from '#lib/components/page.svelte';
  import { hasRole } from '#lib/authentication/roles.ts';
  import { userHandler } from '#lib/handlers/user.ts';
  import {
    createAssetClient,
    createCampaignClient,
    createJournalClient,
    createSceneClient
  } from '#lib/stores/clients.ts';
  import { follow } from '#lib/updates/follow.ts';
  import { Badge, Button, Heading, Modal } from 'flowbite-svelte';
  import { Code, ConnectError } from '@connectrpc/connect';
  import { onDestroy, onMount } from 'svelte';
  import type { JournalEntry } from '../../../proto/campaigns/v1/journal_pb';
  import type { ActiveInfoBoard } from '../../../proto/scenes/v1/scenes_pb';

  let campaignId = $state('');
  let campaignName = $state('');
  let entries = $state<JournalEntry[]>([]);
  let loaded = $state(false);
  let loadError = $state<MechanusError>(null);
  let actionError = $state<MechanusError>(null);
  let isGM = $state(false);
  let canWrite = $state(false);

  // What the info boards of the active scene show, when they show this campaign's journal. GMs only
  let board = $state.raw<ActiveInfoBoard | undefined>(undefined);

  let images = $state<string[]>([]);
  let adding = $state(false);
  let editing = $state('');
  let deleting = $state<JournalEntry | undefined>(undefined);
  let deleteOpen = $state(false);

  const empty: EntryDraft = { title: '', text: '', image: '', hidden: false };

  // A read that was overtaken by a later one is dropped, it may be from before a change
  let latestRead = 0;
  let latestBoardRead = 0;
  let unfollow: (() => void) | undefined;
  let gone = false;

  async function load() {
    const read = ++latestRead;
    try {
      const resp = await createJournalClient().list({ campaignId });
      if (read !== latestRead) return;
      entries = resp.entries;
      loaded = true;
      loadError = null;
    } catch (err) {
      if (read !== latestRead) return;
      // What may not be read anymore, for example after being removed from the campaign, is taken away.
      // Anything else, such as a dropped connection, keeps the page and what is being typed on it
      if (lostAccess(err)) {
        entries = [];
        loaded = false;
      }
      loadError = journalError(err);
    }
  }

  function lostAccess(err: unknown): boolean {
    return (
      err instanceof ConnectError &&
      [Code.NotFound, Code.PermissionDenied, Code.Unauthenticated].includes(err.code)
    );
  }

  async function loadBoard() {
    if (!isGM) return;
    const read = ++latestBoardRead;
    try {
      const resp = await createSceneClient().getActive({});
      if (read !== latestBoardRead) return;
      const shown = resp.active?.infoBoard;
      board = shown?.campaignId === campaignId ? shown : undefined;
    } catch {
      // The journal works without it, only the info board controls are left out
      if (read === latestBoardRead) board = undefined;
    }
  }

  /** Shows the entry on the info boards, or none with an empty id. */
  async function show(entryId: string) {
    let failed: string[] = [];
    const done = await run(async () => {
      failed = (await createSceneClient().setHandout({ entryId })).deviceErrors;
    });
    if (done && failed.length > 0)
      actionError = `Not every screen was updated: ${failed.join(', ')}`;
  }

  async function run(action: () => Promise<unknown>): Promise<boolean> {
    actionError = null;
    try {
      await action();
    } catch (err) {
      actionError = journalError(err);
      await Promise.all([load(), loadBoard()]);

      return false;
    }
    await Promise.all([load(), loadBoard()]);

    return true;
  }

  async function loadImages() {
    try {
      const resp = await createAssetClient().list({ sceneId: '' });
      images = resp.assets.filter((a) => a.mediaType.startsWith('image/')).map((a) => a.reference);
    } catch (err) {
      actionError = journalError(err);
    }
  }

  async function create(draft: EntryDraft) {
    const saved = await run(() => createJournalClient().createEntry({ campaignId, ...draft }));
    if (saved) adding = false;

    return saved;
  }

  async function update(id: string, draft: EntryDraft) {
    const { title, text, image } = draft;
    const saved = await run(() => createJournalClient().updateEntry({ id, title, text, image }));
    if (saved) editing = '';

    return saved;
  }

  async function remove() {
    const id = deleting?.id ?? '';
    deleteOpen = false;
    await run(() => createJournalClient().deleteEntry({ id }));
  }

  onMount(async () => {
    const current = await userHandler.restore();
    if (!current.loggedin) return goto('/users/login');
    isGM = userHandler.isGM;
    canWrite = hasRole(current.data.user.roles, 'user');

    // The page is prerendered, so the id is read client side from the query string
    campaignId = new URLSearchParams(window.location.search).get('id') ?? '';
    if (campaignId === '') {
      loadError = 'No campaign selected';
      return;
    }

    try {
      campaignName =
        (await createCampaignClient().get({ id: campaignId })).campaign?.name ?? campaignName;
    } catch (err) {
      loadError = journalError(err);
      return;
    }
    await Promise.all([load(), loadBoard()]);
    if (gone) return;

    // Only GMs may follow the scene, which says what is on the info board
    unfollow = follow([
      { topic: 'journal', campaignId, read: load },
      ...(isGM ? [{ topic: 'scene' as const, read: loadBoard }] : [])
    ]);
  });

  onDestroy(() => {
    gone = true;
    unfollow?.();
  });
</script>

<svelte:head>
  <title>{campaignName ? `Journal - ${campaignName}` : 'Journal'}</title>
</svelte:head>

<NavBar />

<Page>
  <a href="/campaigns/view/?id={campaignId}" class="link mb-4 inline-block text-sm">
    &larr; Back to the campaign
  </a>
  <Heading tag="h2" class="text-ink dark:text-ink pb-3">Journal</Heading>
  {#if campaignName}
    <p class="text-muted pb-3">{campaignName}</p>
  {/if}

  <div class="space-y-6">
    <ErrorMessage title="Journal" error={loadError} />
    <ErrorMessage title="Journal" error={actionError} />

    {#if isGM && loaded}
      <section class="panel space-y-3">
        {#if adding}
          <EntryForm
            label="New entry"
            initial={empty}
            {images}
            askHidden
            onsave={create}
            oncancel={() => (adding = false)}
          />
        {:else}
          <ActionButton intent="create" onclick={() => ((adding = true), loadImages())}>
            New entry
          </ActionButton>
        {/if}
      </section>
    {/if}

    {#if board && board.handoutId.length > 0}
      <section class="panel flex flex-wrap items-center gap-2">
        <p class="text-ink">The info board shows a handout.</p>
        <Button size="xs" color="alternative" onclick={() => show('')}>Clear info board</Button>
      </section>
    {/if}

    {#each entries as entry (entry.id)}
      <article class="panel space-y-3" aria-label={entry.title}>
        {#if editing === entry.id}
          <EntryForm
            label="Edit entry"
            initial={{ ...entry }}
            {images}
            onsave={(draft) => update(entry.id, draft)}
            oncancel={() => (editing = '')}
          />
        {:else}
          <div class="flex flex-wrap items-center gap-2">
            <Heading tag="h3" class="text-ink dark:text-ink w-auto text-lg break-words">
              {entry.title}
            </Heading>
            {#if entry.hidden}
              <Badge color="yellow">Hidden</Badge>
            {/if}
            {#if board?.handoutId.includes(entry.id)}
              <Badge color="green">On the info board</Badge>
            {/if}
          </div>
          {#if entry.imageUrl}
            <img
              class="max-h-96 max-w-full rounded-lg"
              src={assetSource({ url: entry.imageUrl })}
              alt={entry.title}
            />
          {/if}
          {#if entry.text}
            <p class="text-ink break-words whitespace-pre-line">{entry.text}</p>
          {/if}
          {#if isGM}
            <p class="text-muted text-xs break-all">Entry ID: <code>{entry.id}</code></p>
            <div class="flex flex-wrap gap-2">
              {#if board && !entry.hidden}
                <Button size="xs" color="alternative" onclick={() => show(entry.id)}>
                  Show on info board
                </Button>
              {/if}
              <Button
                size="xs"
                color="alternative"
                onclick={() => ((editing = entry.id), loadImages())}
              >
                Edit entry
              </Button>
              <Button
                size="xs"
                color="alternative"
                onclick={() =>
                  run(() =>
                    createJournalClient().setEntryHidden({ id: entry.id, hidden: !entry.hidden })
                  )}
              >
                {entry.hidden ? 'Unhide' : 'Hide'}
              </Button>
              <ActionButton
                intent="delete"
                size="xs"
                onclick={() => ((deleting = entry), (deleteOpen = true))}
              >
                Delete entry
              </ActionButton>
            </div>
          {/if}
        {/if}
        <Notes {entry} {canWrite} {run} />
      </article>
    {:else}
      {#if loaded}
        <p class="text-muted">The journal is empty.</p>
      {/if}
    {/each}
  </div>

  <Modal title="Delete entry" bind:open={deleteOpen} size="sm">
    <p>Delete <strong>{deleting?.title}</strong> and the notes on it?</p>
    <div class="flex gap-2">
      <ActionButton intent="delete" onclick={remove}>Delete</ActionButton>
      <Button color="alternative" onclick={() => (deleteOpen = false)}>Cancel</Button>
    </div>
  </Modal>
</Page>

<Footer />
