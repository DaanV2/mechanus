<script lang="ts">
  import { Badge } from 'flowbite-svelte';

  // Marks what comes from a content pack, nothing is shown for the GM's own
  let { pack }: { pack: string } = $props();
</script>

{#if pack}
  <Badge color="purple" data-testid="pack-badge">Pack: {pack}</Badge>
{/if}
