<!-- The scene editor: /views/game-master/scene edits `?id=<scene id>`, or creates a scene without it. -->
<script lang="ts">
  import { beforeNavigate, goto } from '$app/navigation';
  import { page } from '$app/state';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Page from '#lib/components/page.svelte';
  import Instructions from '#lib/components/scenes/editor/instructions.svelte';
  import KeyValue from '#lib/components/scenes/editor/key-value.svelte';
  import Presets from '#lib/components/scenes/editor/presets.svelte';
  import SceneTokens from '#lib/components/scenes/editor/scene-tokens.svelte';
  import ScreenPreview from '#lib/components/scenes/editor/screen-preview.svelte';
  import { userHandler } from '#lib/handlers/user.ts';
  import type { TokenImage } from '#lib/components/tokens/token.ts';
  import {
    createAssetClient,
    createAuthoringClient,
    createCharacterClient,
    createTokenClient
  } from '#lib/stores/clients.ts';
  import { create, equals } from '@bufbuild/protobuf';
  import { ConnectError } from '@connectrpc/connect';
  import { Button, Checkbox, Heading, Input, Label, Modal, Select } from 'flowbite-svelte';
  import { onMount } from 'svelte';
  import {
    EntityConfigSchema,
    InstructionsConfigSchema,
    SceneConfigSchema,
    VariantConfigSchema,
    type EntityConfig,
    type PreviewSceneResponse,
    type SceneConfig
  } from '../../../../proto/scenes/v1/authoring_pb';
  import { EntityKind } from '../../../../proto/scenes/v1/scenes_pb';

  const KINDS = [
    { value: EntityKind.ENEMY, name: 'Enemy' },
    { value: EntityKind.NPC, name: 'NPC' },
    { value: EntityKind.PLAYER, name: 'Player' },
    { value: EntityKind.OBJECT, name: 'Object' }
  ];

  const emptyInstructions = () => create(InstructionsConfigSchema, {});

  /** Sub messages a file may not have are filled in, so the editor can bind to them. */
  function prepare(config: SceneConfig): SceneConfig {
    config.instructions ??= emptyInstructions();
    for (const variant of config.variants) variant.instructions ??= emptyInstructions();
    // A look without a size is one cell
    for (const look of config.tokens.flatMap((token) => token.looks)) {
      look.width ||= 1;
      look.height ||= 1;
    }
    return config;
  }

  let config = $state<SceneConfig | undefined>(undefined);
  // Empty while the scene has no file yet
  let revision = $state('');
  let readOnly = $state(false);
  let busy = $state(false);
  let saved = $state(false);
  let errorObj = $state<MechanusError>(null);

  // The scene as it was last read or saved, to tell whether there is something to lose
  let baseline: SceneConfig | undefined;
  const keep = () => (baseline = $state.snapshot(config) as SceneConfig | undefined);
  const unsaved = () =>
    !readOnly &&
    !!config &&
    !!baseline &&
    !equals(SceneConfigSchema, $state.snapshot(config) as SceneConfig, baseline);

  // Also asked by the browser when the tab is closed or reloaded
  beforeNavigate((navigation) => {
    if (!unsaved()) return;
    if (navigation.type === 'leave' || !confirm('Leave without saving your changes?')) {
      navigation.cancel();
    }
  });

  // What can be picked: the files of the scene and the shared ones, tokens and characters
  let assets = $state<string[]>([]);
  let images = $state<TokenImage[]>([]);
  let sharedTokens = $state<{ id: string; name: string }[]>([]);
  let characters = $state<{ id: string; name: string }[]>([]);

  // A scene without a file has no folder to list yet
  async function loadChoices(sceneId: string) {
    const client = createAssetClient();
    const [shared, own, tokens, list] = await Promise.all([
      client.list({}),
      sceneId ? client.list({ sceneId }) : undefined,
      createTokenClient().list({}),
      createCharacterClient().list({})
    ]);
    // A scene can also use the shared files of a content pack
    const packs = await Promise.all(shared.packs.map((pack) => client.list({ pack })));
    const lists = [...(own ? [own] : []), shared, ...packs];
    assets = lists.flatMap((l) => [...l.assets.map((a) => a.reference), ...l.battleMaps]);
    images = lists
      .flatMap((l) => l.assets)
      .filter((a) => a.mediaType.startsWith('image/'))
      .map((a) => ({ asset: a.reference, name: a.reference, url: a.url }));
    sharedTokens = tokens.tokens;
    characters = list.characters;
  }

  /** The tokens an entity can look like, one it already has stays selectable. */
  function tokenItems(entity: EntityConfig) {
    const own = config?.tokens ?? [];
    const items = [
      { value: '', name: 'None' },
      ...own.map((t) => ({ value: `t:${t.id}`, name: `${t.name || t.id} (scene)` })),
      ...sharedTokens
        .filter((t) => !own.some((o) => o.id === t.id))
        .map((t) => ({ value: `t:${t.id}`, name: `${t.name} (shared)` })),
      ...characters.map((c) => ({ value: `c:${c.id}`, name: `${c.name} (character)` }))
    ];
    const current = tokenValue(entity);
    if (!items.some((item) => item.value === current)) {
      items.push({ value: current, name: current.slice(2) });
    }

    return items;
  }

  const tokenValue = (entity: EntityConfig) =>
    entity.characterToken ? `c:${entity.characterToken}` : entity.token ? `t:${entity.token}` : '';

  function setToken(entity: EntityConfig, value: string) {
    entity.token = value.startsWith('t:') ? value.slice(2) : '';
    entity.characterToken = value.startsWith('c:') ? value.slice(2) : '';
  }

  // Entities of a removed token lose it, unless a shared token of the ID takes over
  function removeToken(id: string) {
    if (sharedTokens.some((t) => t.id === id)) return;
    for (const entity of config?.entities ?? []) {
      if (entity.token === id) entity.token = '';
    }
  }

  let customTargets = $derived([
    ...new Set(
      [config?.instructions, ...(config?.variants ?? []).map((v) => v.instructions)].flatMap((i) =>
        Object.keys(i?.custom ?? {})
      )
    )
  ]);

  let deleteOpen = $state(false);
  let deleteError = $state<MechanusError>(null);

  async function remove() {
    deleteError = null;
    busy = true;
    try {
      await createAuthoringClient().deleteSceneConfig({ sceneId: config?.id ?? '', revision });
      baseline = undefined;
      await goto('/views/game-master');
    } catch (err) {
      deleteError = toError(err);
    } finally {
      busy = false;
    }
  }

  // Which instructions are edited: empty for the base, otherwise the index of a variant plus one
  let tab = $state(0);
  let variant = $derived(tab > 0 ? config?.variants[tab - 1] : undefined);
  let variantId = $state('');

  let preview = $state.raw<PreviewSceneResponse | undefined>(undefined);
  let previewVariant = $state('');
  // Screens are drawn anew for every preview
  let previewNumber = $state(0);

  let variantItems = $derived(
    (config?.variants ?? []).map((v) => ({ value: v.id, name: v.name || v.id }))
  );

  const toError = (err: unknown): MechanusError =>
    err instanceof ConnectError
      ? err.rawMessage
      : err instanceof Error
        ? err
        : new Error('An unexpected error occurred.');

  async function run(action: () => Promise<void>) {
    errorObj = null;
    saved = false;
    busy = true;
    try {
      await action();
    } catch (err) {
      errorObj = toError(err);
    } finally {
      busy = false;
    }
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    return run(async () => {
      const sent = $state.snapshot(config) as SceneConfig;
      // An emptied size field is one cell
      for (const look of sent.tokens.flatMap((token) => token.looks)) {
        look.width = Number(look.width) || 1;
        look.height = Number(look.height) || 1;
      }
      const resp = await createAuthoringClient().saveSceneConfig({ config: sent, revision });
      if (resp.config) config = prepare(resp.config);
      revision = resp.revision;
      saved = true;
      keep();
      // Reloading the page edits the file that now exists
      await goto(`?id=${encodeURIComponent(config?.id ?? '')}`, { shallow: true, replace: true });
      // The scene now has a folder
      await loadChoices(config?.id ?? '');
    });
  }

  const showPreview = () =>
    run(async () => {
      preview = undefined;
      preview = await createAuthoringClient().previewScene({
        config: $state.snapshot(config) as SceneConfig,
        variantId: previewVariant
      });
      previewNumber++;
    });

  function addVariant() {
    const id = variantId.trim();
    if (!config || !id || config.variants.some((v) => v.id === id)) return;

    config.variants.push(
      create(VariantConfigSchema, { id, name: id, instructions: emptyInstructions() })
    );
    tab = config.variants.length;
    variantId = '';
  }

  function removeVariant() {
    if (!config || !variant) return;

    if (config.defaultVariant === variant.id) config.defaultVariant = '';
    if (previewVariant === variant.id) previewVariant = '';
    config.variants.splice(tab - 1, 1);
    tab = 0;
  }

  const addEntity = () =>
    config?.entities.push(create(EntityConfigSchema, { kind: EntityKind.ENEMY }));

  onMount(async () => {
    if (!(await userHandler.restore()).loggedin) {
      return goto('/users/login');
    }
    if (!userHandler.isGM) {
      return goto('/users/profile');
    }

    const id = page.url.searchParams.get('id');
    if (!id) {
      config = prepare(create(SceneConfigSchema, {}));
      keep();
      return run(() => loadChoices(''));
    }
    await run(async () => {
      const resp = await createAuthoringClient().getSceneConfig({ sceneId: id });
      if (!resp.config) return;
      config = prepare(resp.config);
      revision = resp.revision;
      readOnly = resp.readOnly;
      keep();
      await loadChoices(id);
    });
  });
</script>

<svelte:head>
  <title>Scene editor</title>
</svelte:head>

<NavBar />

<Page width="wide">
  <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
    <Heading tag="h2" class="w-auto">
      {revision ? `Edit ${config?.name || config?.id}` : 'New scene'}
    </Heading>
    <div class="flex gap-2">
      {#if revision && !readOnly}
        <Button
          size="sm"
          color="red"
          outline
          disabled={busy}
          onclick={() => ((deleteError = null), (deleteOpen = true))}
        >
          Delete scene
        </Button>
      {/if}
      <Button size="sm" color="alternative" href="/views/game-master">Back to scenes</Button>
    </div>
  </div>

  <Modal title="Delete scene" bind:open={deleteOpen} size="sm">
    <p>
      Delete <strong>{config?.name || config?.id}</strong>? Its file and the progress every campaign
      saved for it are removed. Images in its folder stay on disk. This can't be undone.
    </p>
    <div class="flex gap-2">
      <Button color="red" disabled={busy} onclick={remove}>Delete</Button>
      <Button color="alternative" onclick={() => (deleteOpen = false)}>Cancel</Button>
    </div>
    <ErrorMessage error={deleteError} />
  </Modal>

  <ErrorMessage title="Scene" error={errorObj} />

  {#if config}
    <form class="space-y-6" onsubmit={save} aria-label="Scene">
      {#if readOnly}
        <p class="text-muted" role="status">
          This scene is from a content pack and can't be changed. You can preview it.
        </p>
      {:else}
        <p class="text-muted text-sm">
          Saving rewrites the scene's file, comments in it are lost. A scene that is being played
          changes when you activate or reset it again.
        </p>
      {/if}

      <fieldset class="space-y-6" disabled={readOnly || busy}>
        <div class="flex flex-wrap gap-3">
          <Label class="space-y-1">
            <span>ID (file name)</span>
            <Input
              type="text"
              required
              pattern="[A-Za-z0-9_\-:]+"
              maxlength={64}
              readonly={revision !== ''}
              bind:value={config.id}
            />
          </Label>
          <Label class="space-y-1">
            <span>Name</span>
            <Input type="text" bind:value={config.name} />
          </Label>
          <Label class="min-w-64 grow space-y-1">
            <span>Description</span>
            <Input type="text" bind:value={config.description} />
          </Label>
          <Label class="w-48 space-y-1">
            <span>Default variant</span>
            <Select
              items={[{ value: '', name: 'Base' }, ...variantItems]}
              bind:value={config.defaultVariant}
              placeholder=""
            />
          </Label>
        </div>

        <section class="space-y-2" aria-label="Entities">
          <Heading tag="h3" class="text-xl">Entities</Heading>
          {#each config.entities as entity, i (entity)}
            <div class="flex flex-wrap items-end gap-2" data-testid={`entity-row-${i}`}>
              <Label class="space-y-1">
                <span>Entity ID</span>
                <Input type="text" size="sm" required bind:value={entity.id} />
              </Label>
              <Label class="space-y-1">
                <span>Entity name</span>
                <Input type="text" size="sm" bind:value={entity.name} />
              </Label>
              <Label class="w-32 space-y-1">
                <span>Kind</span>
                <Select size="sm" items={KINDS} bind:value={entity.kind} placeholder="" />
              </Label>
              <Label class="w-48 space-y-1">
                <span>Token</span>
                <Select
                  size="sm"
                  items={tokenItems(entity)}
                  value={tokenValue(entity)}
                  onchange={(event) => setToken(entity, event.currentTarget.value)}
                  placeholder=""
                />
              </Label>
              <Checkbox bind:checked={entity.hidden}>Hidden</Checkbox>
              <Button size="xs" color="red" outline onclick={() => config?.entities.splice(i, 1)}>
                Remove entity
              </Button>
            </div>
          {/each}
          <Button size="xs" color="alternative" onclick={addEntity}>Add entity</Button>
        </section>

        <SceneTokens bind:tokens={config.tokens} {images} onremove={removeToken} />

        <Presets bind:presets={config.presets} targets={customTargets} />
      </fieldset>

      <!-- The variant tabs stay usable for a read only scene, the fields do not -->
      <div>
        <section class="space-y-2" aria-label="Instructions">
          <Heading tag="h3" class="text-xl">Instructions</Heading>
          <div class="flex flex-wrap items-center gap-2">
            <Button
              size="sm"
              color={tab === 0 ? 'primary' : 'alternative'}
              onclick={() => (tab = 0)}
            >
              Base
            </Button>
            {#each config.variants as v, i (v)}
              <Button
                size="sm"
                color={tab === i + 1 ? 'primary' : 'alternative'}
                onclick={() => (tab = i + 1)}
              >
                {v.name || v.id}
              </Button>
            {/each}
            <fieldset class="flex items-center gap-2" disabled={readOnly || busy}>
              <div class="w-40">
                <Input
                  type="text"
                  size="sm"
                  aria-label="New variant ID"
                  placeholder="night"
                  bind:value={variantId}
                  onkeydown={(event: KeyboardEvent) => {
                    if (event.key !== 'Enter') return;
                    event.preventDefault();
                    addVariant();
                  }}
                />
              </div>
              <Button size="sm" color="alternative" onclick={addVariant}>Add variant</Button>
            </fieldset>
          </div>

          <fieldset class="space-y-2" disabled={readOnly || busy}>
            {#if variant?.instructions}
              <div class="flex flex-wrap items-end gap-2">
                <Label class="space-y-1">
                  <span>Variant name</span>
                  <Input type="text" size="sm" bind:value={variant.name} />
                </Label>
                <Button size="sm" color="red" outline onclick={removeVariant}>
                  Remove variant
                </Button>
              </div>
              {#key variant}
                <KeyValue bind:values={variant.tags} label="Tags" />
              {/key}
              <p class="text-muted text-sm">
                Only the targets listed here differ from the base instructions.
              </p>
              {#key variant}
                <Instructions
                  bind:instructions={variant.instructions}
                  base={config.instructions}
                  {assets}
                />
              {/key}
            {:else if config.instructions}
              <Instructions bind:instructions={config.instructions} {assets} />
            {/if}
          </fieldset>
        </section>
      </div>

      {#if !readOnly}
        <div class="flex items-center gap-3">
          <Button type="submit" disabled={busy}>Save</Button>
          {#if saved}
            <span class="text-sm text-green-700 dark:text-green-400" role="status">Saved</span>
          {/if}
        </div>
      {/if}
    </form>

    <section class="mt-6 space-y-3" aria-label="Preview">
      <Heading tag="h3" class="text-xl">Preview</Heading>
      <p class="text-muted text-sm">
        Shows the scene as it is in this editor. No device in the room is changed.
      </p>
      <div class="flex flex-wrap items-end gap-2">
        <Label class="w-48 space-y-1">
          <span>Variant to preview</span>
          <Select
            size="sm"
            items={[{ value: '', name: 'Default' }, ...variantItems]}
            bind:value={previewVariant}
            placeholder=""
          />
        </Label>
        <Button size="sm" color="alternative" disabled={busy} onclick={showPreview}>Preview</Button>
      </div>

      {#if preview}
        <div class="grid gap-3 md:grid-cols-2">
          {#each preview.screens as screen (`${previewNumber} ${screen.target}`)}
            <figure class="space-y-1" data-testid={`preview-screen-${screen.target}`}>
              <figcaption class="font-medium">Screen: {screen.target}</figcaption>
              {#if screen.state}
                <ScreenPreview state={screen.state} />
              {:else}
                <p class="text-sm text-red-600 dark:text-red-400">{screen.error}</p>
              {/if}
            </figure>
          {/each}
        </div>
        <ul class="space-y-1 text-sm">
          {#each Object.entries(preview.instructions?.lights ?? {}) as [target, light] (target)}
            <li class="flex items-center gap-2" data-testid={`preview-light-${target}`}>
              <span
                class="border-line inline-block h-4 w-4 rounded border"
                style:background-color={light.on ? light.color || '#ffffff' : '#000000'}
              ></span>
              Light {target}: {light.on ? `on, ${Math.round(light.brightness * 100)}%` : 'off'}
              {light.effect}
            </li>
          {/each}
          {#each Object.entries(preview.instructions?.music ?? {}) as [target, music] (target)}
            <li data-testid={`preview-music-${target}`}>
              Music {target}: {music.action}
              {music.source} at {Math.round(music.volume * 100)}%
            </li>
          {/each}
          {#each Object.entries(preview.instructions?.custom ?? {}) as [target, custom] (target)}
            <li data-testid={`preview-custom-${target}`}>
              Custom {target}: <code>{custom.payloadJson}</code>
            </li>
          {/each}
        </ul>
      {/if}
    </section>
  {:else if !errorObj}
    <p class="text-muted">Loading scene...</p>
  {/if}
</Page>
