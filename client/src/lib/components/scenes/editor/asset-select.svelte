<!-- A choice of the files a scene can use. A value that isn't offered, such as one typed into the file, is kept. -->
<script lang="ts">
  import { Select } from 'flowbite-svelte';

  interface Props {
    value: string;
    /** The references to pick from */
    options: string[];
    size?: 'sm' | 'md';
  }
  let { value = $bindable(), options, size = 'sm' }: Props = $props();

  let items = $derived([
    { value: '', name: 'None' },
    ...(value && !options.includes(value) ? [value, ...options] : options).map((option) => ({
      value: option,
      name: option
    }))
  ]);
</script>

<Select {size} {items} bind:value placeholder="" />
