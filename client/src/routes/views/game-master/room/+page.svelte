<!-- The room editor: the devices of the room file and which targets they serve. -->
<script lang="ts">
  import { goto } from '$app/navigation';
  import ErrorMessage from '#lib/components/error-message.svelte';
  import type { MechanusError } from '#lib/components/errors.ts';
  import NavBar from '#lib/components/nav-bar.svelte';
  import Page from '#lib/components/page.svelte';
  import { userHandler } from '#lib/handlers/user.ts';
  import { createAuthoringClient } from '#lib/stores/clients.ts';
  import { create } from '@bufbuild/protobuf';
  import { ConnectError } from '@connectrpc/connect';
  import { Button, Checkbox, Heading, Input, Label, Select, Textarea } from 'flowbite-svelte';
  import { onMount } from 'svelte';
  import {
    DeviceConfigSchema,
    DeviceListSchema,
    type DeviceConfig,
    type RoomConfig
  } from '../../../../proto/scenes/v1/authoring_pb';

  const KINDS = ['screen', 'light', 'music', 'custom'].map((kind) => ({ value: kind, name: kind }));
  /** The integration a new device of a kind most likely uses */
  const INTEGRATIONS: Record<string, string> = {
    screen: 'screen',
    light: 'mqtt',
    music: 'mqtt',
    custom: 'mqtt'
  };

  let room = $state<RoomConfig | undefined>(undefined);
  let revision = $state('');
  let busy = $state(false);
  let saved = $state(false);
  let errorObj = $state<MechanusError>(null);

  let deviceId = $state('');
  let deviceKind = $state('screen');
  let targetName = $state('');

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
      const resp = await createAuthoringClient().saveRoomConfig({
        room: $state.snapshot(room) as RoomConfig,
        revision
      });
      room = resp.room;
      revision = resp.revision;
      saved = true;
    });
  }

  function addDevice() {
    const id = deviceId.trim();
    if (!room || !id || id in room.devices) return;

    room.devices[id] = create(DeviceConfigSchema, {
      id,
      name: id,
      kind: deviceKind,
      integration: INTEGRATIONS[deviceKind]
    });
    deviceId = '';
  }

  function removeDevice(id: string) {
    if (!room) return;

    delete room.devices[id];
    for (const list of Object.values(room.bindings)) {
      list.deviceIds = list.deviceIds.filter((bound) => bound !== id);
    }
  }

  function addTarget() {
    const name = targetName.trim();
    if (!room || !name || name in room.bindings) return;

    room.bindings[name] = create(DeviceListSchema, {});
    targetName = '';
  }

  function bind(target: string, id: string, on: boolean) {
    const list = room?.bindings[target];
    if (!list) return;

    list.deviceIds = on ? [...list.deviceIds, id] : list.deviceIds.filter((bound) => bound !== id);
  }

  const settingsText = (device: DeviceConfig) =>
    Object.entries(device.config)
      .map(([key, value]) => `${key}=${value}`)
      .join('\n');

  function setSettings(device: DeviceConfig, text: string) {
    device.config = Object.fromEntries(
      text
        .split('\n')
        .filter((line) => line.trim() !== '')
        .map((line) => {
          const [key, ...rest] = line.split('=');
          return [key.trim(), rest.join('=')];
        })
    );
  }

  function enter(action: () => void) {
    return (event: KeyboardEvent) => {
      if (event.key !== 'Enter') return;
      event.preventDefault();
      action();
    };
  }

  onMount(async () => {
    if (!(await userHandler.restore()).loggedin) {
      return goto('/users/login');
    }
    if (!userHandler.isGM) {
      return goto('/users/profile');
    }

    await run(async () => {
      const resp = await createAuthoringClient().getRoomConfig({});
      room = resp.room;
      revision = resp.revision;
    });
  });
</script>

<svelte:head>
  <title>Room editor</title>
</svelte:head>

<NavBar />

<Page width="wide">
  <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
    <Heading tag="h2" class="w-auto">Room</Heading>
    <Button size="sm" color="alternative" href="/views/game-master">Back to scenes</Button>
  </div>

  <ErrorMessage title="Room" error={errorObj} />

  {#if room}
    <form class="space-y-6" onsubmit={save} aria-label="Room">
      <p class="text-muted text-sm">
        Saving rewrites the room file, comments in it are lost. Paired screens are managed on the
        devices page and are not listed here.
      </p>

      <fieldset class="space-y-6" disabled={busy}>
        <Label class="max-w-sm space-y-1">
          <span>Room name</span>
          <Input type="text" bind:value={room.name} />
        </Label>

        <section class="space-y-2" aria-label="Devices">
          <Heading tag="h3" class="text-xl">Devices</Heading>
          {#each Object.keys(room.devices).sort() as id (id)}
            {@const device = room.devices[id]}
            <div class="border-line space-y-2 rounded-lg border p-3" data-testid={`room-${id}`}>
              <div class="flex items-center justify-between gap-2">
                <span class="font-medium">{id}</span>
                <Button size="xs" color="red" outline onclick={() => removeDevice(id)}>
                  Remove device
                </Button>
              </div>
              <div class="flex flex-wrap items-end gap-2">
                <Label class="space-y-1">
                  <span>Device name</span>
                  <Input type="text" size="sm" bind:value={device.name} />
                </Label>
                <Label class="w-32 space-y-1">
                  <span>Kind</span>
                  <Select size="sm" items={KINDS} bind:value={device.kind} placeholder="" />
                </Label>
                <Label class="space-y-1">
                  <span>Integration</span>
                  <Input type="text" size="sm" required bind:value={device.integration} />
                </Label>
                {#if device.kind === 'screen'}
                  <Checkbox bind:checked={device.playerAccess}>Players can open it</Checkbox>
                {/if}
              </div>
              <Label class="space-y-1">
                <span>Settings, one key=value per line</span>
                <Textarea
                  rows={2}
                  class="w-full font-mono text-sm"
                  value={settingsText(device)}
                  onchange={(event: Event) =>
                    setSettings(device, (event.currentTarget as HTMLTextAreaElement).value)}
                />
              </Label>
            </div>
          {:else}
            <p class="text-muted text-sm">No devices yet.</p>
          {/each}
          <div class="flex flex-wrap items-center gap-2">
            <div class="w-48">
              <Input
                type="text"
                size="sm"
                aria-label="New device ID"
                placeholder="ceiling-light"
                bind:value={deviceId}
                onkeydown={enter(addDevice)}
              />
            </div>
            <Select
              size="sm"
              class="w-32"
              aria-label="New device kind"
              items={KINDS}
              bind:value={deviceKind}
              placeholder=""
            />
            <Button size="sm" color="alternative" onclick={addDevice}>Add device</Button>
          </div>
        </section>

        <section class="space-y-2" aria-label="Targets">
          <Heading tag="h3" class="text-xl">Targets</Heading>
          <p class="text-muted text-sm">
            Scenes instruct a target, the devices bound to it follow.
          </p>
          {#each Object.keys(room.bindings).sort() as target (target)}
            <div class="flex flex-wrap items-center gap-3" data-testid={`binding-${target}`}>
              <span class="w-32 font-medium">{target}</span>
              {#each Object.keys(room.devices).sort() as id (id)}
                <Checkbox
                  checked={room.bindings[target].deviceIds.includes(id)}
                  onchange={(event) =>
                    bind(target, id, (event.currentTarget as HTMLInputElement).checked)}
                >
                  {id}
                </Checkbox>
              {/each}
              <!-- A file can name devices it doesn't have, which can't be saved -->
              {#each room.bindings[target].deviceIds.filter((id) => !(id in (room?.devices ?? {}))) as id (id)}
                <Button size="xs" color="red" outline onclick={() => bind(target, id, false)}>
                  Unknown device {id} ×
                </Button>
              {/each}
              <Button
                size="xs"
                color="red"
                outline
                class="ms-auto"
                onclick={() => delete room?.bindings[target]}
              >
                Remove target
              </Button>
            </div>
          {/each}
          <div class="flex flex-wrap items-center gap-2">
            <div class="w-48">
              <Input
                type="text"
                size="sm"
                aria-label="New target name"
                placeholder="ambient"
                bind:value={targetName}
                onkeydown={enter(addTarget)}
              />
            </div>
            <Button size="sm" color="alternative" onclick={addTarget}>Add target</Button>
          </div>
        </section>
      </fieldset>

      <div class="flex items-center gap-3">
        <Button type="submit" disabled={busy}>Save</Button>
        {#if saved}
          <span class="text-sm text-green-700 dark:text-green-400" role="status">Saved</span>
        {/if}
      </div>
    </form>
  {:else if !errorObj}
    <p class="text-muted">Loading room...</p>
  {/if}
</Page>
