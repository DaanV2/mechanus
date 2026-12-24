<!-- The fields of the looks of a token. -->
<script lang="ts">
  import { assetSource } from '#lib/api/assets_v1.ts';
  import { create } from '@bufbuild/protobuf';
  import { Button, Input, Label, Select } from 'flowbite-svelte';
  import { TokenLookSchema } from '../../../proto/campaigns/v1/character_pb';
  import type { TokenImage, TokenLookDraft } from './token';

  interface Props {
    /** The looks being edited, the first one is used unless another is picked */
    looks: TokenLookDraft[];
    /** The images a look can use */
    images: TokenImage[];
  }

  let { looks = $bindable(), images }: Props = $props();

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
    looks.push(
      create(TokenLookSchema, {
        name: looks.length === 0 ? 'normal' : '',
        asset: images[0]?.asset ?? '',
        width: 1,
        height: 1
      })
    );
</script>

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

<Button size="xs" color="alternative" onclick={add}>Add look</Button>
