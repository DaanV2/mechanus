<script lang="ts">
  import { MIN_CORNERS, type FogTool } from '#lib/2d/fog-editor.ts';
  import type { Fog } from '../../../proto/screens/v1/state_pb';

  /** The GM's fog controls, drawn over the battle map. */
  let {
    fog,
    tool,
    onenabled,
    ontool,
    onfinish,
    oncancel,
    onreset
  }: {
    fog: Fog;
    tool: FogTool | undefined;
    onenabled: (enabled: boolean) => void;
    ontool: (tool: FogTool | undefined) => void;
    onfinish: () => void;
    oncancel: () => void;
    onreset: () => void;
  } = $props();

  const hasRooms = $derived(fog.room.length > 0);

  function pick(reveal: boolean) {
    ontool(tool?.reveal === reveal ? undefined : { reveal, rooms: tool ? tool.rooms : hasRooms });
  }

  const button = 'rounded px-3 py-1 aria-pressed:bg-blue-600 bg-gray-700 hover:bg-gray-600';
</script>

<svelte:window
  onkeydown={(e) => {
    if (!tool) return;
    if (e.key === 'Enter') onfinish();
    if (e.key === 'Escape') oncancel();
  }}
/>

<div
  class="fixed top-2 left-2 flex flex-wrap items-center gap-2 rounded bg-gray-800/90 p-2 text-sm text-gray-100"
  role="toolbar"
  aria-label="Fog of war"
>
  <button class={button} aria-pressed={fog.enabled} onclick={() => onenabled(!fog.enabled)}>
    Fog {fog.enabled ? 'on' : 'off'}
  </button>
  {#if fog.enabled}
    <button class={button} aria-pressed={tool?.reveal === true} onclick={() => pick(true)}>
      Reveal
    </button>
    <button class={button} aria-pressed={tool?.reveal === false} onclick={() => pick(false)}>
      Hide
    </button>
    {#if tool}
      {#if hasRooms}
        <button
          class={button}
          aria-pressed={tool.rooms}
          onclick={() => ontool({ ...tool, rooms: true })}
        >
          Rooms
        </button>
        <button
          class={button}
          aria-pressed={!tool.rooms}
          onclick={() => ontool({ ...tool, rooms: false })}
        >
          Draw
        </button>
      {/if}
      {#if !tool.rooms}
        <span>Click {MIN_CORNERS} or more corners, then</span>
        <button class={button} onclick={onfinish}>Finish</button>
        <button class={button} onclick={oncancel}>Cancel</button>
      {:else}
        <span>Click a room</span>
      {/if}
    {/if}
    <button class={button} onclick={onreset}>Cover all</button>
  {/if}
</div>
