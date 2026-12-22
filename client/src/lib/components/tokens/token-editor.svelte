<script lang="ts">
  import ActionButton from '#lib/components/buttons/action-button.svelte';
  import { assetSource } from '#lib/api/assets_v1.ts';
  import { Button, Input, Label, Select } from 'flowbite-svelte';
  import type { TokenImage, TokenLookDraft } from './token';

  interface Props {
    /** What the token is of, used in the labels */
    subject: string;
    /** The looks being edited, the first one is used unless another is picked */
    looks: TokenLookDraft[];
    /** The images a look can use */
    images: TokenImage[];
    busy?: boolean;
    onsave: () => void;
  }

  let { subject, looks = $bindable(), images, busy = false, onsave }: Props = $props();

  // An image the token has that isn't offered, such as one a GM picked for a player, stays selectable
  const options = (current: string) => {
    const offered = images.map((image) => ({ value: image.asset, name: image.name }));
    if (current && !images.some((image) => image.asset === current)) {
      offered.push({ value: current, name: current });
    }

    return offered;
  };
  const preview = (asset: string) => images.find((image) => image.asset === asset);

  const add = () =>
    looks.push({
      name: looks.length === 0 ? 'normal' : '',
      asset: images[0]?.asset ?? '',
      width: 1,
      height: 1
    });

  function save(event: SubmitEvent) {
    event.preventDefault();
    onsave();
  }
</script>

<form class="space-y-2" aria-label={`Token of ${subject}`} onsubmit={save}>
  {#each looks as look, i (i)}
    {@const image = preview(look.asset)}
    <fieldset class="flex min-w-0 flex-wrap items-end gap-2" aria-label={`Look ${i + 1}`}>
      {#if image}
        <img class="h-12 w-12 object-contain" src={assetSource(image)} alt={`Look ${look.name}`} />
      {/if}
      <Label class="text-ink dark:text-ink space-y-1">
        <span>Look name</span>
        <Input size="sm" required maxlength={64} bind:value={look.name} />
      </Label>
      <Label class="text-ink dark:text-ink min-w-40 grow space-y-1">
        <span>Image</span>
        <Select
          size="sm"
          required
          placeholder="Select an image"
          items={options(look.asset)}
          bind:value={look.asset}
        />
      </Label>
      <Label class="text-ink dark:text-ink w-20 space-y-1">
        <span>Width</span>
        <Input type="number" size="sm" step="any" min="0.25" max="20" bind:value={look.width} />
      </Label>
      <Label class="text-ink dark:text-ink w-20 space-y-1">
        <span>Height</span>
        <Input type="number" size="sm" step="any" min="0.25" max="20" bind:value={look.height} />
      </Label>
      <Button size="xs" color="alternative" onclick={() => looks.splice(i, 1)}>Remove look</Button>
    </fieldset>
  {/each}

  <div class="flex gap-2">
    <Button size="xs" color="alternative" onclick={add}>Add look</Button>
    <ActionButton intent="create" size="xs" type="submit" disabled={busy}>Save token</ActionButton>
  </div>
</form>
