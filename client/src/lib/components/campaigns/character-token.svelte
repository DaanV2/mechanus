<script lang="ts">
  import { uploadCharacterImage } from '#lib/api/assets_v1.ts';
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import TokenEditor from '#lib/components/tokens/token-editor.svelte';
  import { draftLooks, savedLooks, type TokenImage } from '#lib/components/tokens/token.ts';
  import { createAssetClient, createCharacterClient } from '#lib/stores/clients.ts';
  import { ConnectError } from '@connectrpc/connect';
  import { Fileupload, Label } from 'flowbite-svelte';
  import { onMount } from 'svelte';
  import type { Character } from '../../../proto/campaigns/v1/character_pb';

  interface Props {
    character: Character;
    /** GMs may also use any shared image */
    isGM: boolean;
    onsaved: () => Promise<unknown>;
  }

  let { character, isGM, onsaved }: Props = $props();

  // svelte-ignore state_referenced_locally
  let looks = $state(draftLooks(character.looks));
  let own = $state<TokenImage[]>([]);
  let shared = $state<TokenImage[]>([]);
  let errorObj = $state<MechanusError>(null);
  let busy = $state(false);
  let saved = $state(false);

  let images = $derived([...own, ...shared.filter((s) => !own.some((o) => o.asset === s.asset))]);

  async function run(action: () => Promise<unknown>) {
    errorObj = null;
    saved = false;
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
    own = (await createCharacterClient().listImages({ id: character.id })).images;
    if (!isGM) return;
    const list = await createAssetClient().list({ sceneId: '' });
    shared = list.assets
      .filter((asset) => !asset.pack && asset.mediaType.startsWith('image/'))
      .map((asset) => ({ asset: asset.reference, name: asset.path, url: asset.url }));
  }

  async function upload(event: Event & { currentTarget: HTMLInputElement }) {
    const input = event.currentTarget;
    const file = input.files?.[0];
    if (!file) return;
    await run(async () => {
      await uploadCharacterImage(character.id, file.name, file);
      await load();
    });
    input.value = '';
  }

  const remove = (name: string) =>
    run(async () => {
      await createCharacterClient().deleteImage({ id: character.id, name });
      await load();
    });

  const save = () =>
    run(async () => {
      const resp = await createCharacterClient().setToken({
        id: character.id,
        looks: savedLooks(looks)
      });
      looks = draftLooks(resp.character?.looks ?? []);
      saved = true;
      await onsaved();
    });

  onMount(() => {
    run(load);
  });
</script>

<div class="w-full space-y-3 pt-3">
  <Label class="text-ink dark:text-ink space-y-1">
    <span>Upload an image for {character.name}</span>
    <Fileupload class="cursor-pointer" accept="image/*" disabled={busy} onchange={upload} />
  </Label>
  {#if own.length > 0}
    <ul class="flex flex-wrap gap-2" aria-label={`Images of ${character.name}`}>
      {#each own as image (image.asset)}
        <li class="flex items-center gap-1 text-sm">
          <span>{image.name}</span>
          <ActionButton
            intent="delete"
            size="xs"
            disabled={busy}
            aria-label={`Delete image ${image.name}`}
            onclick={() => remove(image.name)}
          >
            Delete
          </ActionButton>
        </li>
      {/each}
    </ul>
  {/if}
  <TokenEditor subject={character.name} bind:looks {images} {busy} onsave={save} />
  {#if saved}
    <p class="text-muted text-sm" role="status">Token saved</p>
  {/if}
  <ErrorMessage title="Token" error={errorObj} />
</div>
