<!-- Live control of the active scene's lights, music and custom presets. Every control sends only what it changes. -->
<script lang="ts">
  import { Badge, Button, Heading } from 'flowbite-svelte';
  import type { MessageInitShape } from '@bufbuild/protobuf';
  import {
    MusicAction,
    TargetKind,
    type ActiveScene,
    type AdjustRequestSchema
  } from '../../../proto/scenes/v1/scenes_pb';

  type Props = {
    active: ActiveScene;
    busy: boolean;
    onadjust: (request: MessageInitShape<typeof AdjustRequestSchema>) => void;
    onclear: (kind: TargetKind, target: string) => void;
  };
  let { active, busy, onadjust, onclear }: Props = $props();

  const value = (event: Event) => (event.currentTarget as HTMLInputElement).value;
  const percent = (fraction: number) => `${Math.round(fraction * 100)}%`;

  const light = (target: string, change: { on?: boolean; brightness?: number; color?: string }) =>
    onadjust({ adjustment: { case: 'light', value: { target, ...change } } });
  const music = (target: string, change: { action?: MusicAction; volume?: number }) =>
    onadjust({ adjustment: { case: 'music', value: { target, ...change } } });
</script>

{#snippet adjustedMarker(kind: TargetKind, target: string)}
  <span class="ms-auto flex items-center gap-2">
    <Badge color="yellow">Adjusted</Badge>
    <Button size="xs" color="alternative" disabled={busy} onclick={() => onclear(kind, target)}>
      Drop
    </Button>
  </span>
{/snippet}

{#if active.lights.length > 0}
  <Heading tag="h3" class="py-2 text-xl">Lights</Heading>
  <ul class="space-y-2">
    {#each active.lights as entry (entry.target)}
      <li class="flex flex-wrap items-center gap-3" data-testid={`light-${entry.target}`}>
        <span class="w-24 font-medium">{entry.target}</span>
        <Button
          size="xs"
          color={entry.on ? 'primary' : 'alternative'}
          aria-pressed={entry.on}
          disabled={busy}
          onclick={() => light(entry.target, { on: !entry.on })}
        >
          {entry.on ? 'On' : 'Off'}
        </Button>
        <label class="flex items-center gap-2 text-sm">
          Brightness
          <input
            type="range"
            min="0"
            max="1"
            step="0.05"
            value={entry.brightness}
            onchange={(e) => light(entry.target, { brightness: Number(value(e)) })}
          />
          <span class="w-10">{percent(entry.brightness)}</span>
        </label>
        <label class="flex items-center gap-2 text-sm">
          Colour
          <input
            type="color"
            value={entry.color || '#ffffff'}
            onchange={(e) => light(entry.target, { color: value(e) })}
          />
        </label>
        {#if entry.adjusted}
          {@render adjustedMarker(TargetKind.LIGHT, entry.target)}
        {/if}
      </li>
    {/each}
  </ul>
{/if}

{#if active.music.length > 0}
  <Heading tag="h3" class="py-2 text-xl">Music</Heading>
  <ul class="space-y-2">
    {#each active.music as entry (entry.target)}
      {@const playing = entry.action === MusicAction.PLAY}
      <li class="flex flex-wrap items-center gap-3" data-testid={`music-${entry.target}`}>
        <span class="w-24 font-medium">{entry.target}</span>
        <Button
          size="xs"
          color="alternative"
          disabled={busy}
          onclick={() =>
            music(entry.target, { action: playing ? MusicAction.PAUSE : MusicAction.PLAY })}
        >
          {playing ? 'Pause' : 'Play'}
        </Button>
        <label class="flex items-center gap-2 text-sm">
          Volume
          <input
            type="range"
            min="0"
            max="1"
            step="0.05"
            value={entry.volume}
            onchange={(e) => music(entry.target, { volume: Number(value(e)) })}
          />
          <span class="w-10">{percent(entry.volume)}</span>
        </label>
        {#if entry.adjusted}
          {@render adjustedMarker(TargetKind.MUSIC, entry.target)}
        {/if}
      </li>
    {/each}
  </ul>
{/if}

{#if active.custom.length > 0}
  <Heading tag="h3" class="py-2 text-xl">Presets</Heading>
  <ul class="space-y-2">
    {#each active.custom as entry (entry.target)}
      <li class="flex flex-wrap items-center gap-3" data-testid={`custom-${entry.target}`}>
        <span class="w-24 font-medium">{entry.target}</span>
        {#each entry.presets as preset (preset.id)}
          <Button
            size="xs"
            color={preset.active ? 'primary' : 'alternative'}
            aria-pressed={preset.active}
            disabled={busy}
            onclick={() => onadjust({ adjustment: { case: 'presetId', value: preset.id } })}
          >
            {preset.name || preset.id}
          </Button>
        {/each}
        {#if entry.adjusted}
          {@render adjustedMarker(TargetKind.CUSTOM, entry.target)}
        {/if}
      </li>
    {/each}
  </ul>
{/if}
