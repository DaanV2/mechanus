<script lang="ts">
  import { goto } from '$app/navigation';
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Page from '#lib/components/page.svelte';
  import TokenEditor from '#lib/components/tokens/token-editor.svelte';
  import { draftLooks, savedLooks, type TokenImage } from '#lib/components/tokens/token.ts';
  import { userHandler } from '#lib/handlers/user.ts';
  import { createAssetClient, createTokenClient } from '#lib/stores/clients.ts';
  import { ConnectError } from '@connectrpc/connect';
  import { Button, Input, Label, Listgroup, ListgroupItem, Modal } from 'flowbite-svelte';
  import { onMount } from 'svelte';
  import type { SharedToken } from '../../../../proto/tokens/v1/token_pb';

  let tokens = $state<SharedToken[] | undefined>(undefined);
  let images = $state<TokenImage[]>([]);
  let errorObj = $state<MechanusError>(null);
  let busy = $state(false);
  let status = $state('');

  // The token being edited, create for one that doesn't exist yet
  let editing = $state<{ create: boolean } | undefined>(undefined);
  let id = $state('');
  let name = $state('');
  let looks = $state(draftLooks([]));

  async function run(action: () => Promise<unknown>) {
    errorObj = null;
    status = '';
    busy = true;
    try {
      await action();
    } catch (err) {
      errorObj =
        err instanceof ConnectError
          ? err.rawMessage
          : err instanceof Error
            ? err
            : new Error('An unexpected error occurred.');
    } finally {
      busy = false;
    }
  }

  async function load() {
    tokens = (await createTokenClient().list({})).tokens;
  }

  function edit(token?: SharedToken) {
    editing = { create: !token };
    id = token?.id ?? '';
    name = token?.name ?? '';
    looks = draftLooks(token?.looks ?? []);
    errorObj = null;
    status = '';
  }

  const save = () =>
    run(async () => {
      if (!editing) return;
      await createTokenClient().save({
        id: id.trim(),
        name: name.trim(),
        looks: savedLooks(looks),
        create: editing.create
      });
      editing = { create: false };
      status = 'Token saved';
      await load();
    });

  // Delete dialog
  let deleteToken = $state<SharedToken | undefined>(undefined);
  let deleteOpen = $state(false);
  const askDelete = (token: SharedToken) => ((deleteToken = token), (deleteOpen = true));

  async function remove() {
    const target = deleteToken?.id ?? '';
    deleteOpen = false;
    await run(async () => {
      await createTokenClient().delete({ id: target });
      if (id === target) editing = undefined;
      await load();
    });
  }

  onMount(async () => {
    if (!(await userHandler.restore()).loggedin) {
      return goto('/users/login');
    }
    if (!userHandler.isGM) {
      return goto('/users/profile');
    }

    await run(async () => {
      const assets = await createAssetClient().list({ sceneId: '' });
      images = assets.assets
        .filter((asset) => !asset.pack && asset.mediaType.startsWith('image/'))
        .map((asset) => ({ asset: asset.reference, name: asset.path, url: asset.url }));
      await load();
    });
  });
</script>

<svelte:head>
  <title>Tokens</title>
</svelte:head>

<NavBar />

<Page width="wide">
  <div class="space-y-4">
    <h1 class="text-ink text-2xl font-bold">Tokens</h1>
    <p class="text-muted">
      The tokens every scene can use. Their images are shared assets, upload them in
      <a class="underline" href="/views/game-master/assets">the asset browser</a>. A change is used
      from the next time a scene is activated.
      <a class="underline" href="/views/game-master">Back to the scenes</a>
    </p>

    <Listgroup aria-label="Shared tokens" class="bg-surface border-line dark:bg-surface">
      {#each tokens ?? [] as token (token.id)}
        <ListgroupItem class="text-ink">
          <div class="flex w-full items-center justify-between gap-2">
            <span>
              <span>{token.name}</span>
              <span class="text-muted text-sm">{token.id}</span>
            </span>
            {#if token.editable}
              <span class="flex gap-1">
                <Button
                  size="xs"
                  color="alternative"
                  disabled={busy}
                  aria-label={`Edit ${token.id}`}
                  onclick={() => edit(token)}
                >
                  Edit
                </Button>
                <ActionButton
                  intent="delete"
                  size="xs"
                  disabled={busy}
                  aria-label={`Delete ${token.id}`}
                  onclick={() => askDelete(token)}
                >
                  Delete
                </ActionButton>
              </span>
            {:else}
              <span class="text-muted text-sm">From a content pack</span>
            {/if}
          </div>
        </ListgroupItem>
      {:else}
        <ListgroupItem class="text-muted">
          {tokens ? 'No shared tokens yet' : 'Loading...'}
        </ListgroupItem>
      {/each}
    </Listgroup>

    <ActionButton intent="create" disabled={busy || !tokens} onclick={() => edit()}>
      New token
    </ActionButton>

    {#if editing}
      <section class="panel space-y-3" aria-label={editing.create ? 'New token' : 'Edit token'}>
        <div class="flex flex-wrap gap-2">
          <Label class="space-y-1">
            <span class="text-ink">ID</span>
            <Input
              size="sm"
              placeholder="monsters/goblin"
              readonly={!editing.create}
              bind:value={id}
            />
          </Label>
          <Label class="space-y-1">
            <span class="text-ink">Token name</span>
            <Input size="sm" maxlength={64} placeholder="Goblin" bind:value={name} />
          </Label>
        </div>
        <TokenEditor subject={name || 'the new token'} bind:looks {images} {busy} onsave={save} />
      </section>
    {/if}
    {#if status}
      <p class="text-muted text-sm" role="status">{status}</p>
    {/if}
    <ErrorMessage title="Tokens" error={errorObj} />
  </div>
</Page>

<Modal bind:open={deleteOpen} size="sm" title="Delete token">
  <p class="text-ink">
    Delete <strong>{deleteToken?.name}</strong>? Scenes that use it draw a placeholder instead.
  </p>
  <div class="flex justify-end gap-2">
    <Button color="alternative" onclick={() => (deleteOpen = false)}>Cancel</Button>
    <ActionButton intent="delete" onclick={remove}>Delete token</ActionButton>
  </div>
</Modal>
