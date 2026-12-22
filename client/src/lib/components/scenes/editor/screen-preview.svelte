<!-- Draws what the screens of a target would show, with the renderer the screens use. -->
<script lang="ts">
  import { ScreenRenderer } from '#lib/2d/screen-renderer.ts';
  import { onMount } from 'svelte';
  import type { ScreenState } from '../../../../proto/screens/v1/state_pb';

  let { state: screen }: { state: ScreenState } = $props();

  let container: HTMLDivElement;

  onMount(() => {
    const renderer = new ScreenRenderer();
    let destroyed = false;
    // The renderer can only be destroyed once it has started
    const started = renderer.init(container).then(() => {
      if (!destroyed) renderer.setState(screen);
    });

    return () => {
      destroyed = true;
      void started.then(() => renderer.destroy());
    };
  });
</script>

<div class="aspect-video w-full overflow-hidden rounded-lg bg-black" bind:this={container}></div>
