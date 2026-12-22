<script lang="ts">
  import type { MapTool } from '$lib/2d/screen-renderer';

  /** The tools to point things out on a battle map, drawn over it. */
  let {
    tool,
    share,
    ontool,
    onshare
  }: {
    tool: MapTool | undefined;
    share: boolean;
    ontool: (tool: MapTool | undefined) => void;
    onshare: (share: boolean) => void;
  } = $props();

  const toggle = (next: MapTool) => ontool(tool === next ? undefined : next);

  const button = 'rounded px-4 py-2 aria-pressed:bg-blue-600 bg-gray-700 hover:bg-gray-600';
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && tool && ontool(undefined)} />

<div
  class="fixed bottom-2 left-2 flex flex-wrap items-center gap-2 rounded bg-gray-800/90 p-2 text-sm text-gray-100"
  role="toolbar"
  aria-label="Map tools"
>
  <button class={button} aria-pressed={tool === 'ping'} onclick={() => toggle('ping')}>Ping</button>
  <button class={button} aria-pressed={tool === 'ruler'} onclick={() => toggle('ruler')}>
    Ruler
  </button>
  {#if tool === 'ruler'}
    <label class="flex items-center gap-2 px-1">
      <input type="checkbox" checked={share} onchange={(e) => onshare(e.currentTarget.checked)} />
      Show others
    </label>
  {/if}
</div>
