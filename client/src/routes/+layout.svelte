<script lang="ts">
  import { onMount } from 'svelte';
  import '../app.css';

  let { children } = $props();

  // The pages are prerendered, so their controls show before the client has started. Until then input is lost,
  // and submitting a form reloads the page
  let started = $state(false);

  onMount(() => (started = true));
</script>

<fieldset disabled={!started} class="contents">
  <!-- A column filling the viewport, so a page's footer (`mt-auto`) sits at the bottom of short pages -->
  <div class="flex min-h-screen flex-col">
    {@render children()}
  </div>
</fieldset>
