<script lang="ts">
  import { goto } from '$app/navigation';
  import SimpleCard from '#lib/components/cards/simple.svelte';
  import Fluid from '#lib/components/collections/fluid.svelte';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Messages from '#lib/components/scenes/messages.svelte';
  import Adjustments from '#lib/components/scenes/adjustments.svelte';
  import EntityValues from '#lib/components/scenes/entity-values.svelte';
  import PackBadge from '#lib/components/scenes/pack-badge.svelte';
  import { userHandler } from '#lib/handlers/user.ts';
  import {
    createCampaignClient,
    createCharacterClient,
    createEventApiClient,
    createSceneClient,
    createUserClient
  } from '#lib/stores/clients.ts';
  import { follow } from '#lib/updates/follow.ts';
  import {
    Badge,
    Button,
    Checkbox,
    Heading,
    Hr,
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
  import type { MessageInitShape } from '@bufbuild/protobuf';
  import { Code, ConnectError } from '@connectrpc/connect';
  import { onDestroy, onMount } from 'svelte';
  import {
    DeviceState,
    EntityKind,
    TargetKind,
    type AdjustRequestSchema,
    type ConfigFileError,
    type DeviceStatus,
    type ActiveScene,
    type Entity,
    type Scene
  } from '../../../proto/scenes/v1/scenes_pb';
  import type { Campaign } from '../../../proto/campaigns/v1/campaign_pb';
  import type { ExternalMessage } from '../../../proto/events/v1/events_pb';

  const KINDS = [
    { value: EntityKind.ENEMY, name: 'Enemy' },
    { value: EntityKind.NPC, name: 'NPC' },
    { value: EntityKind.PLAYER, name: 'Player' },
    { value: EntityKind.OBJECT, name: 'Object' }
  ];
  const kindName = (kind: EntityKind) => KINDS.find((k) => k.value === kind)?.name ?? 'Unknown';

  let scenes = $state<Scene[] | undefined>(undefined);
  let active = $state<ActiveScene | undefined>(undefined);
  let deviceErrors = $state<string[]>([]);
  let configErrors = $state<ConfigFileError[]>([]);
  let acting = $state(0); // Actions waiting for their answer
  const busy = $derived(acting > 0);
  // Scenes are played by a campaign: each one keeps its own state of them, empty until one is selected
  let campaigns = $state<Campaign[]>([]);
  let campaignId = $state('');
  let errorObj = $state<MechanusError>(null);

  // Device statuses: refreshed after every change and on a timer, since devices also drop out on their own
  const STATUS_REFRESH_MS = 10_000;
  const STATES: Record<DeviceState, { name: string; color: 'green' | 'red' | 'gray' }> = {
    [DeviceState.ONLINE]: { name: 'Online', color: 'green' },
    [DeviceState.OFFLINE]: { name: 'Offline', color: 'red' },
    [DeviceState.UNSPECIFIED]: { name: 'Unknown', color: 'gray' }
  };
  let deviceStatuses = $state<DeviceStatus[] | undefined>(undefined);
  let statusTimer: ReturnType<typeof setInterval> | undefined;
  let unfollow: (() => void) | undefined;
  let gone = false;

  // Failing to read the statuses doesn't get in the way of scene control
  async function loadStatuses() {
    try {
      deviceStatuses = (await createSceneClient().listDeviceStatuses({})).devices;
    } catch (err) {
      console.warn('could not read the device statuses', err);
    }
  }

  // What external clients sent, see the event API
  let messages = $state<ExternalMessage[] | undefined>(undefined);

  async function loadMessages() {
    try {
      messages = (await createEventApiClient().listMessages({})).messages;
    } catch (err) {
      if (
        err instanceof ConnectError &&
        [Code.Unauthenticated, Code.PermissionDenied].includes(err.code)
      ) {
        messages = undefined;
        return;
      }
      console.warn('could not read the messages', err);
    }
  }

  // The characters entities can be linked to, from every campaign
  let characterItems = $state<{ value: string; name: string }[]>([]);

  async function loadCharacters() {
    const [characters, list] = await Promise.all([
      createCharacterClient().list({}),
      createCampaignClient().list({})
    ]);
    campaigns = list.campaigns;
    characterItems = [
      { value: '', name: 'None' },
      ...characters.characters.map((character) => ({
        value: character.id,
        name: `${character.name} (${campaigns.find((c) => c.id === character.campaignId)?.name ?? '?'})`
      }))
    ];
  }

  // The accounts that can be given control of an entity
  let users = $state<{ id: string; name: string }[]>([]);
  const userName = (id: string) => users.find((user) => user.id === id)?.name ?? 'Unknown user';

  async function loadUsers() {
    users = (await createUserClient().list({})).users;
  }

  async function load() {
    const [list] = await Promise.all([createSceneClient().list({}), readActive()]);
    scenes = list.scenes;
    configErrors = list.configErrors;
  }

  // Both a read and the answer to an action bring the active scene, and either can be the older one by the time it
  // arrives. So an action drops the read that is going on, and reading waits until the actions are done
  let reads = 0;
  let reading = false;
  let behind = false; // Something may have changed that isn't shown

  async function readActive() {
    if (busy) {
      behind = true;
      return;
    }
    const read = ++reads;
    reading = true;
    try {
      const current = await createSceneClient().getActive({});
      if (read !== reads) return;
      active = current.active;
      campaignId = current.campaignId;
    } finally {
      if (read === reads) reading = false;
    }
  }

  // Keeps what is shown when it can't be read, unless it may not be seen anymore
  async function followActive() {
    try {
      await readActive();
      // Somebody can switch to a campaign that was made after this page was opened
      if (campaignId && !campaigns.some((campaign) => campaign.id === campaignId)) {
        await loadCharacters();
      }
    } catch (err) {
      if (
        err instanceof ConnectError &&
        [Code.Unauthenticated, Code.PermissionDenied].includes(err.code)
      ) {
        active = undefined;
        errorObj = err;
        return;
      }
      console.warn('could not read the active scene', err);
    }
  }

  /** Does the action and shows its answer. The campaign is the one being played after it. */
  async function run(
    action: () => Promise<{ active?: ActiveScene; deviceErrors: string[] }>,
    campaign?: string
  ) {
    errorObj = null;
    acting++;
    reads++;
    behind ||= reading || acting > 1; // The answers of two actions can arrive in the wrong order
    reading = false;
    try {
      const resp = await action();
      active = resp.active;
      campaignId = campaign ?? campaignId;
      deviceErrors = resp.deviceErrors;
      void loadStatuses();
    } catch (err) {
      errorObj = err instanceof Error ? err : new Error('An unexpected error occurred.');
      behind = true; // It may have been done, or have failed because of what somebody else did
    } finally {
      acting--;
    }
    if (behind && !busy) {
      behind = false;
      await followActive();
    }
  }

  async function switchCampaign(select: HTMLSelectElement) {
    const next = select.value;
    await run(() => createSceneClient().switchCampaign({ campaignId: next }), next);
    select.value = campaignId; // Where the server is, also when it failed
  }

  const activate = (scene: Scene) => run(() => createSceneClient().activate({ sceneId: scene.id }));
  const setVariant = (variantId: string) =>
    run(() => createSceneClient().setVariant({ variantId }));
  const setHidden = (entity: Entity, hidden: boolean) =>
    run(() => createSceneClient().setEntityHidden({ entityId: entity.id, hidden }));
  const setCharacter = (entity: Entity, characterId: string) =>
    run(() => createSceneClient().setEntityCharacter({ entityId: entity.id, characterId }));
  const setControllers = (entity: Entity, userIds: string[]) =>
    run(() => createSceneClient().setEntityControllers({ entityId: entity.id, userIds }));
  const setLock = (locked: boolean) => run(() => createSceneClient().setMovementLock({ locked }));
  const setTouchLock = (locked: boolean) => run(() => createSceneClient().setTouchLock({ locked }));
  const setLayerGroup = (group: string, visible: boolean) =>
    run(() => createSceneClient().setLayerGroupVisible({ group, visible }));
  const remove = (entity: Entity) =>
    run(() => createSceneClient().removeEntity({ entityId: entity.id }));

  const adjust = (request: MessageInitShape<typeof AdjustRequestSchema>) =>
    run(() => createSceneClient().adjust(request));
  const clearAdjustment = (kind: TargetKind, target: string) =>
    run(() => createSceneClient().clearAdjustment({ kind, target }));

  // Reset: throws away what happened in a scene during play, asked for in a modal first
  let resetScene = $state<Scene | undefined>(undefined);
  let resetOpen = $state(false);
  const askReset = (scene: Scene) => ((resetScene = scene), (resetOpen = true));

  async function reset() {
    const sceneId = resetScene?.id ?? '';
    resetOpen = false;
    await run(() => createSceneClient().reset({ sceneId }));
  }

  // Place form: a character, with its token and controlled by its player
  let placeId = $state('');
  let placeX = $state(0);
  let placeY = $state(0);

  async function placeCharacter(event: SubmitEvent) {
    event.preventDefault();
    if (!placeId) return;
    await run(() =>
      createSceneClient().placeCharacter({
        characterId: placeId,
        position: { x: Number(placeX), y: Number(placeY) }
      })
    );
  }

  // Spawn form: a new entity, by default hidden so the GM can place it before revealing it
  let spawnId = $state('');
  let spawnName = $state('');
  let spawnKind = $state(EntityKind.ENEMY);
  let spawnHidden = $state(true);
  let spawnX = $state(0);
  let spawnY = $state(0);

  async function spawn(event: SubmitEvent) {
    event.preventDefault();
    const entityId = spawnId.trim();
    await run(() =>
      createSceneClient().spawnEntity({
        entityId,
        name: spawnName.trim() || entityId,
        kind: Number(spawnKind),
        hidden: spawnHidden,
        position: { x: Number(spawnX), y: Number(spawnY) }
      })
    );
    if (!errorObj) {
      spawnId = '';
      spawnName = '';
    }
  }

  onMount(async () => {
    if (!(await userHandler.restore()).loggedin) {
      return goto('/users/login');
    }
    if (!userHandler.isGM) {
      return goto('/users/profile');
    }

    try {
      await Promise.all([load(), loadCharacters(), loadUsers()]);
    } catch (err) {
      errorObj = err instanceof Error ? err : new Error('An unexpected error occurred.');
    }
    await loadStatuses();
    if (gone) return;
    statusTimer = setInterval(loadStatuses, STATUS_REFRESH_MS);
    unfollow = follow([
      { topic: 'scene', read: followActive },
      { topic: 'messages', read: loadMessages }
    ]);
  });

  onDestroy(() => {
    gone = true;
    clearInterval(statusTimer);
    unfollow?.();
  });
</script>

<svelte:head>
  <title>Game master</title>
</svelte:head>

<NavBar />

<div class="flex flex-wrap items-center justify-between gap-2 px-5 py-3">
  <Heading tag="h2" class="w-auto">Scenes</Heading>
  <div class="flex flex-wrap items-center gap-2">
    <Label class="flex items-center gap-2">
      <span>Campaign</span>
      <Select
        size="sm"
        class="w-56"
        data-testid="campaign-switcher"
        items={campaigns.map((campaign) => ({ value: campaign.id, name: campaign.name }))}
        placeholder="Select a campaign"
        value={campaignId}
        disabled={busy}
        onchange={(event) => switchCampaign(event.currentTarget)}
      />
    </Label>
    <Button size="sm" href="/views/game-master/scene">New scene</Button>
    <Button size="sm" color="alternative" href="/views/game-master/room">Edit room</Button>
    <Button size="sm" color="alternative" href="/views/game-master/assets">Manage assets</Button>
    <Button size="sm" color="alternative" href="/views/game-master/tokens">Manage tokens</Button>
  </div>
</div>
<Hr />

<div class="flex flex-col items-center">
  <ErrorMessage title="Scenes" error={errorObj} />
  <Messages {messages} />

  {#if configErrors.length > 0}
    <section
      class="my-3 w-full max-w-3xl rounded-lg border border-red-300 bg-red-50 px-5 py-3 text-sm text-red-800 dark:border-red-800 dark:bg-gray-800 dark:text-red-400"
      aria-label="Invalid config files"
      role="alert"
    >
      <p class="font-medium">
        These scene or room files could not be loaded and are skipped. They are read again when this
        page loads.
      </p>
      <ul class="mt-2 space-y-1">
        {#each configErrors as configError (configError.file)}
          <li><code>{configError.file}</code>: {configError.message}</li>
        {/each}
      </ul>
    </section>
  {/if}

  {#if scenes !== undefined && !campaignId}
    <p class="text-muted p-4" role="status">
      {#if campaigns.length === 0}
        <a class="underline" href="/campaigns">Create a campaign</a> to play scenes.
      {:else}
        Select a campaign to play scenes.
      {/if}
    </p>
  {/if}

  {#if active?.scene}
    <div class="w-full max-w-3xl px-5">
      <SimpleCard title={`Active: ${active.scene.name || active.scene.id}`}>
        <div class="mb-2 empty:hidden"><PackBadge pack={active.scene.pack} /></div>
        <div class="flex flex-wrap gap-2">
          <Button
            size="sm"
            color={active.variantId === '' ? 'primary' : 'alternative'}
            disabled={busy}
            aria-pressed={active.variantId === ''}
            onclick={() => setVariant('')}
          >
            Base
          </Button>
          {#each active.scene.variants as variant (variant.id)}
            <Button
              size="sm"
              color={active.variantId === variant.id ? 'primary' : 'alternative'}
              disabled={busy}
              aria-pressed={active.variantId === variant.id}
              onclick={() => setVariant(variant.id)}
            >
              {variant.name || variant.id}
            </Button>
          {/each}
          <Button
            size="sm"
            color="red"
            outline
            class="ms-auto"
            disabled={busy}
            onclick={() => active?.scene && askReset(active.scene)}
          >
            Reset scene
          </Button>
        </div>
        {#if deviceErrors.length > 0}
          <ul class="mt-3 text-sm text-red-600 dark:text-red-400">
            {#each deviceErrors as deviceError, i (i)}
              <li>{deviceError}</li>
            {/each}
          </ul>
        {/if}
      </SimpleCard>
    </div>

    <div class="w-full max-w-3xl px-5 pt-3">
      <Adjustments {active} {busy} onadjust={adjust} onclear={clearAdjustment} />
    </div>

    <div class="w-full max-w-3xl px-5 pt-3">
      <EntityValues gm changed={active} />
    </div>

    {#if active.layerGroups.length > 0}
      <div class="w-full max-w-3xl px-5 py-3">
        <Heading tag="h3" class="py-2 text-xl">Map layers</Heading>
        <div class="flex flex-wrap gap-2" data-testid="layer-groups">
          {#each active.layerGroups as group (group.name)}
            <Button
              size="sm"
              color={group.visible ? 'primary' : 'alternative'}
              disabled={busy}
              aria-pressed={group.visible}
              data-testid={`layer-group-${group.name}`}
              onclick={() => setLayerGroup(group.name, !group.visible)}
            >
              {group.name}: {group.visible ? 'shown' : 'hidden'}
            </Button>
          {/each}
        </div>
      </div>
    {/if}

    <div class="w-full max-w-5xl px-5 py-3">
      <div class="flex flex-wrap items-center justify-between gap-2 py-2">
        <Heading tag="h3" class="w-auto text-xl">Entities</Heading>
        <div class="flex flex-wrap gap-2">
          <Button
            size="sm"
            color={active.touchLocked ? 'red' : 'alternative'}
            disabled={busy}
            aria-pressed={active.touchLocked}
            onclick={() => setTouchLock(!active?.touchLocked)}
          >
            {active.touchLocked ? 'Unlock touch screens' : 'Lock touch screens'}
          </Button>
          <Button
            size="sm"
            color={active.movementLocked ? 'red' : 'alternative'}
            disabled={busy}
            aria-pressed={active.movementLocked}
            onclick={() => setLock(!active?.movementLocked)}
          >
            {active.movementLocked ? 'Unlock player movement' : 'Lock player movement'}
          </Button>
        </div>
      </div>
      <Table>
        <TableHead>
          <TableHeadCell>Name</TableHeadCell>
          <TableHeadCell>Kind</TableHeadCell>
          <TableHeadCell>Status</TableHeadCell>
          <TableHeadCell>Character</TableHeadCell>
          <TableHeadCell>Controlled by</TableHeadCell>
          <TableHeadCell><span class="sr-only">Actions</span></TableHeadCell>
        </TableHead>
        <TableBody>
          {#each active.entities as entity (entity.id)}
            <TableBodyRow data-testid={`entity-${entity.id}`}>
              <TableBodyCell>{entity.name || entity.id}</TableBodyCell>
              <TableBodyCell>{kindName(entity.kind)}</TableBodyCell>
              <TableBodyCell>
                <Badge color={entity.hidden ? 'gray' : 'green'}>
                  {entity.hidden ? 'Hidden' : 'Visible'}
                </Badge>
              </TableBodyCell>
              <TableBodyCell>
                <Select
                  size="sm"
                  aria-label={`Character of ${entity.name || entity.id}`}
                  items={characterItems}
                  placeholder=""
                  value={entity.characterId}
                  disabled={busy}
                  onchange={(event) => setCharacter(entity, event.currentTarget.value)}
                />
              </TableBodyCell>
              <TableBodyCell class="space-y-1">
                {#each entity.controlledBy as userId (userId)}
                  <Button
                    size="xs"
                    color="alternative"
                    class="me-1"
                    disabled={busy}
                    aria-label={`Take control of ${entity.name || entity.id} from ${userName(userId)}`}
                    onclick={() =>
                      setControllers(
                        entity,
                        entity.controlledBy.filter((id) => id !== userId)
                      )}
                  >
                    {userName(userId)} ×
                  </Button>
                {/each}
                <Select
                  size="sm"
                  aria-label={`Give control of ${entity.name || entity.id}`}
                  items={users
                    .filter((user) => !entity.controlledBy.includes(user.id))
                    .map((user) => ({ value: user.id, name: user.name }))}
                  placeholder="Add player"
                  value=""
                  disabled={busy}
                  onchange={(event) => {
                    const select = event.currentTarget;
                    void setControllers(entity, [...entity.controlledBy, select.value]);
                    select.value = '';
                  }}
                />
              </TableBodyCell>
              <TableBodyCell class="space-x-1 text-right">
                {#if entity.hidden}
                  <Button size="xs" disabled={busy} onclick={() => setHidden(entity, false)}>
                    Reveal
                  </Button>
                {:else}
                  <Button
                    size="xs"
                    color="alternative"
                    disabled={busy}
                    onclick={() => setHidden(entity, true)}
                  >
                    Hide
                  </Button>
                {/if}
                <Button size="xs" color="red" disabled={busy} onclick={() => remove(entity)}>
                  Remove
                </Button>
              </TableBodyCell>
            </TableBodyRow>
          {:else}
            <TableBodyRow>
              <TableBodyCell colspan={6}>No entities in this scene</TableBodyCell>
            </TableBodyRow>
          {/each}
        </TableBody>
      </Table>

      <form
        class="mt-3 flex flex-wrap items-end gap-2"
        aria-label="Place character"
        onsubmit={placeCharacter}
      >
        <Label class="min-w-48 space-y-1">
          <span>Character</span>
          <Select
            size="sm"
            placeholder="Select a character"
            items={characterItems.filter((item) => item.value !== '')}
            bind:value={placeId}
          />
        </Label>
        <Label class="w-20 space-y-1">
          <span>Column</span>
          <Input type="number" size="sm" step="any" bind:value={placeX} />
        </Label>
        <Label class="w-20 space-y-1">
          <span>Row</span>
          <Input type="number" size="sm" step="any" bind:value={placeY} />
        </Label>
        <Button type="submit" size="sm" disabled={busy || !placeId}>Place</Button>
      </form>

      <form class="mt-3 flex flex-wrap items-end gap-2" aria-label="Spawn entity" onsubmit={spawn}>
        <Label class="space-y-1">
          <span>ID</span>
          <Input
            type="text"
            size="sm"
            required
            maxlength={64}
            placeholder="wolf-1"
            bind:value={spawnId}
          />
        </Label>
        <Label class="space-y-1">
          <span>Name</span>
          <Input type="text" size="sm" maxlength={64} placeholder="Wolf" bind:value={spawnName} />
        </Label>
        <Label class="space-y-1">
          <span>Kind</span>
          <Select size="sm" items={KINDS} bind:value={spawnKind} />
        </Label>
        <Label class="w-20 space-y-1">
          <span>X</span>
          <Input type="number" size="sm" step="any" bind:value={spawnX} />
        </Label>
        <Label class="w-20 space-y-1">
          <span>Y</span>
          <Input type="number" size="sm" step="any" bind:value={spawnY} />
        </Label>
        <Checkbox bind:checked={spawnHidden}>Hidden</Checkbox>
        <Button type="submit" size="sm" disabled={busy}>Spawn</Button>
      </form>
    </div>
  {/if}

  {#if scenes === undefined}
    <p class="text-muted p-4">Loading scenes...</p>
  {:else if scenes.length === 0}
    <p class="text-muted p-4">
      No scenes configured yet. Create one with New scene, or add scene files to the <code>
        scenes
      </code>
      folder of the server's config folder.
    </p>
  {:else}
    <Fluid>
      {#each scenes as scene (scene.id)}
        <SimpleCard title={scene.name || scene.id} text={scene.description}>
          <div class="mt-3 flex flex-wrap items-center gap-2">
            <PackBadge pack={scene.pack} />
            {#if active?.scene?.id === scene.id}
              <Badge color="green">Active</Badge>
            {:else}
              <Button size="sm" disabled={busy || !campaignId} onclick={() => activate(scene)}>
                Activate
              </Button>
              <Button
                size="sm"
                color="alternative"
                disabled={busy || !campaignId}
                onclick={() => askReset(scene)}
              >
                Reset
              </Button>
            {/if}
            <Button
              size="sm"
              color="alternative"
              href={`/views/game-master/scene?id=${encodeURIComponent(scene.id)}`}
            >
              {scene.pack ? 'View' : 'Edit'}
            </Button>
            {#if scene.variants.length > 0}
              <span class="text-muted text-sm">{scene.variants.length} variant(s)</span>
            {/if}
          </div>
        </SimpleCard>
      {/each}
    </Fluid>
  {/if}

  {#if deviceStatuses !== undefined}
    <div class="w-full max-w-3xl px-5 py-3">
      <Heading tag="h3" class="py-2 text-xl">Devices</Heading>
      <Table>
        <TableHead>
          <TableHeadCell>Device</TableHeadCell>
          <TableHeadCell>Targets</TableHeadCell>
          <TableHeadCell>Integration</TableHeadCell>
          <TableHeadCell>Status</TableHeadCell>
        </TableHead>
        <TableBody>
          {#each deviceStatuses as device (device.deviceId)}
            {@const state = STATES[device.state] ?? STATES[DeviceState.UNSPECIFIED]}
            <TableBodyRow data-testid={`device-${device.deviceId}`}>
              <TableBodyCell>
                {device.name || device.deviceId}
                <span class="text-muted block text-xs">{device.kind}</span>
              </TableBodyCell>
              <TableBodyCell>{device.targets.join(', ') || '—'}</TableBodyCell>
              <TableBodyCell>{device.integration}</TableBodyCell>
              <TableBodyCell>
                <Badge color={state.color}>{state.name}</Badge>
                {#if device.error}
                  <span class="block text-xs text-red-600 dark:text-red-400">{device.error}</span>
                {:else if device.lastApplyError}
                  <span class="block text-xs text-red-600 dark:text-red-400">
                    Last instruction: {device.lastApplyError}
                  </span>
                {/if}
              </TableBodyCell>
            </TableBodyRow>
          {:else}
            <TableBodyRow>
              <TableBodyCell colspan={4}>No devices in the room</TableBodyCell>
            </TableBodyRow>
          {/each}
        </TableBody>
      </Table>
    </div>
  {/if}
</div>

<Modal title="Reset scene" bind:open={resetOpen} size="sm">
  <p>
    Reset <strong>{resetScene?.name || resetScene?.id}</strong> to how it is configured, for this campaign?
    Spawned entities are gone, moved, hidden and removed entities go back to their start, live adjustments
    and cameras are cleared and the default variant is active. This can't be undone.
  </p>
  <div class="flex gap-2">
    <Button color="red" onclick={reset}>Reset</Button>
    <Button color="alternative" onclick={() => (resetOpen = false)}>Cancel</Button>
  </div>
</Modal>
