<script lang="ts">
  import { onMount } from 'svelte';

  let dark = $state(false);

  onMount(() => {
    dark = document.documentElement.classList.contains('dark');
  });

  function toggle() {
    dark = !dark;
    document.documentElement.classList.toggle('dark', dark);
    try {
      localStorage.setItem('theme', dark ? 'dark' : 'light');
    } catch {
      /* storage blocked, the choice just doesn't persist */
    }
  }
</script>

<button
  class="rounded p-1 text-stone-600 hover:bg-stone-100 dark:text-stone-400 dark:hover:bg-stone-800"
  aria-label={dark ? 'Switch to light theme' : 'Switch to dark theme'}
  onclick={toggle}
>
  {dark ? '☀' : '☾'}
</button>
