<script lang="ts">
  import { goto } from '$app/navigation';
  import { assetSource, uploadAsset } from '#lib/api/assets_v1.ts';
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import NavBar from '#lib/components/nav-bar.svelte';
  import PackBadge from '#lib/components/scenes/pack-badge.svelte';
  import Page from '#lib/components/page.svelte';
  import { userHandler } from '#lib/handlers/user.ts';
  import { createAssetClient, createSceneClient } from '#lib/stores/clients.ts';
  import {
    Fileupload,
    Input,
    Label,
    Modal,
    Select,
    Table,
    TableBody,
    TableBodyCell,
    TableBodyRow,
    TableHead,
    TableHeadCell
  } from 'flowbite-svelte';
  import { onMount } from 'svelte';
  import type { Asset } from '../../../../proto/assets/v1/assets_pb';
  import type { Scene } from '../../../../proto/scenes/v1/scenes_pb';

  /** The server reads the files to hash them, which takes longer than other requests for large videos */
  const TIMEOUT_MS = 60_000;
  const ACCEPT = '.avif,.gif,.jpeg,.jpg,.png,.svg,.webp,.mp4,.webm';

  let scenes = $state<Scene[]>([]);
  let packs = $state<string[]>([]);
  // A scene's ID, empty for the shared assets, or a pack's ID followed by ':' for its shared assets
  let location = $state('');
  let target = $derived(
    location.endsWith(':')
      ? { sceneId: '', pack: location.slice(0, -1) }
      : { sceneId: location, pack: '' }
  );
  let assets = $state<Asset[] | undefined>(undefined);
  let maxUploadSize = $state(0);
  let busy = $state(false);
  let errorObj = $state<MechanusError>(null);
  let uploadErrors = $state<string[]>([]);

  let folder = $state('maps');
  let files = $state<FileList | undefined>(undefined);
  let fileInput = $state<HTMLInputElement | undefined>(undefined);
  let uploading = $state('');

  let locations = $derived([
    { value: '', name: 'Shared (all scenes)' },
    ...packs.map((pack) => ({ value: `${pack}:`, name: `Pack ${pack}: shared` })),
    ...scenes.map((scene) => ({
      value: scene.id,
      name: `Scene: ${scene.name || scene.id}${scene.pack ? ` (pack ${scene.pack})` : ''}`
    }))
  ]);

  function toError(err: unknown): MechanusError {
    return err instanceof Error ? err : new Error('An unexpected error occurred.');
  }

  function formatSize(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KiB`;

    return `${(bytes / (1024 * 1024)).toFixed(1)} MiB`;
  }

  // Only the answer for the location picked last is shown, a slower earlier one is dropped
  let loads = 0;
  async function load() {
    const current = ++loads;
    try {
      const resp = await createAssetClient().list(target, { timeoutMs: TIMEOUT_MS });
      if (current !== loads) return;
      assets = resp.assets;
      packs = resp.packs;
      maxUploadSize = Number(resp.maxUploadSize);
    } catch (err) {
      if (current !== loads) return;
      assets = [];
      errorObj = toError(err);
    }
  }

  function selectLocation() {
    assets = undefined;
    errorObj = null;
    uploadErrors = [];
    void load();
  }

  async function upload(event: SubmitEvent) {
    event.preventDefault();
    if (!files?.length) return;

    errorObj = null;
    uploadErrors = [];
    busy = true;
    const { sceneId, pack } = target;
    const prefix = folder.trim().replace(/^\/+|\/+$/g, '');
    // One at a time, and a file that is refused doesn't stop the others
    for (const file of Array.from(files)) {
      const path = prefix ? `${prefix}/${file.name}` : file.name;
      uploading = file.name;
      try {
        if (maxUploadSize > 0 && file.size > maxUploadSize) {
          throw new Error(`file is too large, the limit is ${formatSize(maxUploadSize)}`);
        }
        await uploadAsset(sceneId, pack, path, file);
      } catch (err) {
        uploadErrors.push(`${path}: ${err instanceof Error ? err.message : 'upload failed'}`);
      }
    }
    uploading = '';
    files = undefined;
    if (fileInput) fileInput.value = '';
    await load();
    busy = false;
  }

  // Rename dialog
  let renameAsset = $state<Asset | undefined>(undefined);
  let renameOpen = $state(false);
  let newPath = $state('');
  let renameError = $state<MechanusError>(null);

  function askRename(asset: Asset) {
    renameAsset = asset;
    newPath = asset.path;
    renameError = null;
    renameOpen = true;
  }

  async function rename(event: SubmitEvent) {
    event.preventDefault();
    if (!renameAsset) return;
    renameError = null;
    busy = true;
    try {
      await createAssetClient().rename(
        {
          sceneId: renameAsset.sceneId,
          pack: renameAsset.pack,
          path: renameAsset.path,
          newPath: newPath.trim()
        },
        { timeoutMs: TIMEOUT_MS }
      );
      renameOpen = false;
      await load();
    } catch (err) {
      renameError = toError(err);
    } finally {
      busy = false;
    }
  }

  // Delete dialog
  let deleteAsset = $state<Asset | undefined>(undefined);
  let deleteOpen = $state(false);
  const askDelete = (asset: Asset) => ((deleteAsset = asset), (deleteOpen = true));

  async function remove() {
    if (!deleteAsset) return;
    const { sceneId, pack, path } = deleteAsset;
    deleteOpen = false;
    errorObj = null;
    busy = true;
    try {
      await createAssetClient().delete({ sceneId, pack, path });
    } catch (err) {
      errorObj = toError(err);
    }
    await load();
    busy = false;
  }

  onMount(async () => {
    if (!(await userHandler.restore()).loggedin) {
      return goto('/users/login');
    }
    if (!userHandler.isGM) {
      return goto('/users/profile');
    }

    try {
      scenes = (await createSceneClient().list({})).scenes;
    } catch (err) {
      errorObj = toError(err);
    }
    await load();
  });
</script>

<svelte:head>
  <title>Assets</title>
</svelte:head>

<NavBar />

<Page width="wide">
  <div class="space-y-4">
    <h1 class="text-ink text-2xl font-bold">Assets</h1>
    <p class="text-muted">
      The images and videos of your scenes. A scene refers to its own assets by their path, and to
      shared assets with <code class="bg-surface text-ink rounded px-1">shared:/</code> in front.
      Content packs bring scenes and shared assets of their own.
      <a class="underline" href="/views/game-master">Back to the scenes</a>
    </p>

    <Label class="max-w-sm space-y-2">
      <span class="text-ink">Location</span>
      <Select
        items={locations}
        placeholder=""
        disabled={busy}
        bind:value={location}
        onchange={selectLocation}
      />
    </Label>

    <form class="panel flex flex-wrap items-end gap-3" aria-label="Upload assets" onsubmit={upload}>
      <Label class="space-y-2">
        <span class="text-ink">Folder</span>
        <Input type="text" maxlength={255} placeholder="No folder" bind:value={folder} />
      </Label>
      <Label class="grow space-y-2">
        <span class="text-ink">Files</span>
        <Fileupload multiple required accept={ACCEPT} bind:files bind:elementRef={fileInput} />
      </Label>
      <ActionButton intent="create" type="submit" disabled={busy || !files?.length}>
        Upload
      </ActionButton>
      {#if uploading}
        <p class="text-muted w-full text-sm" role="status">Uploading {uploading}...</p>
      {/if}
    </form>

    {#if uploadErrors.length > 0}
      <ul class="text-sm text-red-600 dark:text-red-400" role="alert">
        {#each uploadErrors as uploadError, i (i)}
          <li>{uploadError}</li>
        {/each}
      </ul>
    {/if}

    <ErrorMessage error={errorObj} title="Asset error" />

    {#if assets === undefined}
      <p class="text-muted p-4">Loading assets...</p>
    {:else}
      <Table class="border-line overflow-hidden rounded-lg border">
        <TableHead>
          <TableHeadCell>Preview</TableHeadCell>
          <TableHeadCell>Reference</TableHeadCell>
          <TableHeadCell>Size</TableHeadCell>
          <TableHeadCell><span class="sr-only">Actions</span></TableHeadCell>
        </TableHead>
        <TableBody>
          {#each assets as asset (asset.path)}
            <TableBodyRow data-testid={`asset-${asset.path}`}>
              <TableBodyCell>
                <a href={assetSource(asset)} target="_blank" rel="noreferrer">
                  {#if asset.mediaType.startsWith('video/')}
                    <video
                      class="h-12 w-20 object-contain"
                      src={assetSource(asset)}
                      aria-label={`Preview of ${asset.path}`}
                      preload="metadata"
                      muted
                    ></video>
                  {:else}
                    <img
                      class="h-12 w-20 object-contain"
                      src={assetSource(asset)}
                      alt={`Preview of ${asset.path}`}
                      loading="lazy"
                    />
                  {/if}
                </a>
              </TableBodyCell>
              <TableBodyCell class="whitespace-normal">
                <code class="break-all">{asset.reference}</code>
                <PackBadge pack={asset.pack} />
              </TableBodyCell>
              <TableBodyCell>{formatSize(Number(asset.size))}</TableBodyCell>
              <TableBodyCell class="space-x-1 text-right">
                <ActionButton size="xs" disabled={busy} onclick={() => askRename(asset)}>
                  Rename
                </ActionButton>
                <ActionButton
                  size="xs"
                  intent="delete"
                  disabled={busy}
                  onclick={() => askDelete(asset)}
                >
                  Delete
                </ActionButton>
              </TableBodyCell>
            </TableBodyRow>
          {:else}
            <TableBodyRow>
              <TableBodyCell colspan={4}>No assets here yet</TableBodyCell>
            </TableBodyRow>
          {/each}
        </TableBody>
      </Table>
    {/if}
  </div>
</Page>

<Modal title="Rename asset" bind:open={renameOpen} size="sm">
  <form class="space-y-4" onsubmit={rename}>
    <p>
      Scene files that refer to <code class="break-all">{renameAsset?.reference}</code> are not updated.
    </p>
    <Label class="space-y-2">
      <span>New path</span>
      <Input type="text" required maxlength={512} bind:value={newPath} />
    </Label>
    <ErrorMessage error={renameError} title="Could not rename" />
    <div class="flex gap-2">
      <ActionButton intent="create" type="submit" disabled={busy}>Save</ActionButton>
      <ActionButton onclick={() => (renameOpen = false)}>Cancel</ActionButton>
    </div>
  </form>
</Modal>

<Modal title="Delete asset" bind:open={deleteOpen} size="sm">
  <p>
    Delete <code class="break-all">{deleteAsset?.reference}</code>? Scenes that use it will miss it.
    This can't be undone.
  </p>
  <div class="flex gap-2">
    <ActionButton intent="delete" onclick={remove}>Delete</ActionButton>
    <ActionButton onclick={() => (deleteOpen = false)}>Cancel</ActionButton>
  </div>
</Modal>
